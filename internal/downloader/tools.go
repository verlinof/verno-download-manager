package downloader

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	ytdlpWinURL  = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe"
	ytdlpUnixURL = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp"
	ffmpegWinURL = "https://github.com/BtbN/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-gpl.zip"
)

// MediaTools holds resolved executable paths for yt-dlp and ffmpeg.
type MediaTools struct {
	YTDLPPath  string
	FFmpegPath string
}

var toolsMu sync.Mutex

// MediaBinDir returns Verno's managed binary directory inside the user config dir.
func MediaBinDir() (string, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfgDir, "VernoDownloadManager", "bin"), nil
}

func exeName(base string) string {
	if runtime.GOOS == "windows" {
		return base + ".exe"
	}
	return base
}

// ResolveMediaTools locates yt-dlp and ffmpeg on PATH or in Verno's managed bin directory.
func ResolveMediaTools() MediaTools {
	var tools MediaTools

	if p, err := exec.LookPath("yt-dlp"); err == nil {
		tools.YTDLPPath = p
	}
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		tools.FFmpegPath = p
	}

	if binDir, err := MediaBinDir(); err == nil {
		if tools.YTDLPPath == "" {
			candidate := filepath.Join(binDir, exeName("yt-dlp"))
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				tools.YTDLPPath = candidate
			}
		}
		if tools.FFmpegPath == "" {
			candidate := filepath.Join(binDir, exeName("ffmpeg"))
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				tools.FFmpegPath = candidate
			}
		}
	}

	return tools
}

// EnsureYTDLP ensures yt-dlp is available locally without blocking on ffmpeg download.
func EnsureYTDLP(ctx context.Context, onStatus func(string)) (string, error) {
	toolsMu.Lock()
	defer toolsMu.Unlock()

	tools := ResolveMediaTools()
	if tools.YTDLPPath != "" {
		return tools.YTDLPPath, nil
	}

	binDir, err := MediaBinDir()
	if err != nil {
		return "", fmt.Errorf("resolve tool dir: %w", err)
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", fmt.Errorf("create tool dir: %w", err)
	}

	if onStatus != nil {
		onStatus("First-time setup: downloading yt-dlp...")
	}
	src := ytdlpUnixURL
	if runtime.GOOS == "windows" {
		src = ytdlpWinURL
	}
	dst := filepath.Join(binDir, exeName("yt-dlp"))
	if err := downloadFileAtomic(ctx, src, dst, 0o755); err != nil {
		return "", fmt.Errorf("download yt-dlp: %w", err)
	}
	return dst, nil
}

// EnsureMediaTools ensures yt-dlp (and ffmpeg on Windows) are available locally,
// downloading them automatically into Verno's managed bin dir if missing.
func EnsureMediaTools(ctx context.Context, onStatus func(string)) (MediaTools, error) {
	toolsMu.Lock()
	defer toolsMu.Unlock()

	tools := ResolveMediaTools()
	if tools.YTDLPPath != "" && (tools.FFmpegPath != "" || runtime.GOOS != "windows") {
		return tools, nil
	}

	binDir, err := MediaBinDir()
	if err != nil {
		return tools, fmt.Errorf("resolve tool dir: %w", err)
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return tools, fmt.Errorf("create tool dir: %w", err)
	}

	if tools.YTDLPPath == "" {
		if onStatus != nil {
			onStatus("First-time setup: downloading yt-dlp...")
		}
		src := ytdlpUnixURL
		if runtime.GOOS == "windows" {
			src = ytdlpWinURL
		}
		dst := filepath.Join(binDir, exeName("yt-dlp"))
		if err := downloadFileAtomic(ctx, src, dst, 0o755); err != nil {
			return tools, fmt.Errorf("download yt-dlp: %w", err)
		}
		tools.YTDLPPath = dst
	}

	if tools.FFmpegPath == "" && runtime.GOOS == "windows" {
		if onStatus != nil {
			onStatus("First-time setup: downloading ffmpeg...")
		}
		if err := downloadAndExtractFFmpegWin(ctx, binDir); err != nil {
			// Non-fatal fallback: yt-dlp can still download progressive MP4 streams without ffmpeg,
			// though high-res merging and MP3 conversion require ffmpeg.
			return tools, fmt.Errorf("download ffmpeg: %w", err)
		}
		tools.FFmpegPath = filepath.Join(binDir, "ffmpeg.exe")
	}

	return tools, nil
}

func downloadFileAtomic(ctx context.Context, rawURL, dst string, mode os.FileMode) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d %s", resp.StatusCode, resp.Status)
	}

	tmp := dst + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dst)
}

func downloadAndExtractFFmpegWin(ctx context.Context, binDir string) error {
	zipPath := filepath.Join(binDir, "ffmpeg-download.zip.tmp")
	defer os.Remove(zipPath)

	if err := downloadFileAtomic(ctx, ffmpegWinURL, zipPath, 0o644); err != nil {
		return err
	}

	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	found := false
	for _, f := range zr.File {
		base := strings.ToLower(filepath.Base(f.Name))
		if base != "ffmpeg.exe" && base != "ffprobe.exe" {
			continue
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if err := extractZipEntry(f, filepath.Join(binDir, base)); err != nil {
			return err
		}
		if base == "ffmpeg.exe" {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("ffmpeg.exe not found in archive")
	}
	return nil
}

func extractZipEntry(zf *zip.File, dst string) error {
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, rc)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dst)
}
