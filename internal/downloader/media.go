package downloader

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"verno-download-manager/internal/model"
	"verno-download-manager/internal/sys"
)

const (
	audioMP3FormatID = "audio_mp3"
	bestVideoFmtID   = "bestvideo[ext=mp4]+bestaudio[ext=m4a]/bestvideo+bestaudio/best"
)

// IsMediaURL reports whether rawURL points to a supported video/media page (e.g. YouTube).
func IsMediaURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	host = strings.TrimPrefix(host, "www.")
	host = strings.TrimPrefix(host, "m.")

	switch host {
	case "youtu.be":
		return strings.Trim(u.Path, "/") != ""
	case "youtube.com", "music.youtube.com":
		p := strings.ToLower(u.Path)
		return strings.HasPrefix(p, "/watch") ||
			strings.HasPrefix(p, "/shorts/") ||
			strings.HasPrefix(p, "/live/") ||
			strings.HasPrefix(p, "/embed/")
	default:
		return false
	}
}

type ytdlpInfo struct {
	Title     string        `json:"title"`
	Extractor string        `json:"extractor_key"`
	Formats   []ytdlpFormat `json:"formats"`
}

type ytdlpFormat struct {
	FormatID       string  `json:"format_id"`
	Ext            string  `json:"ext"`
	Height         int     `json:"height"`
	VCodec         string  `json:"vcodec"`
	ACodec         string  `json:"acodec"`
	Filesize       int64   `json:"filesize"`
	FilesizeApprox float64 `json:"filesize_approx"`
}

// ProbeMedia inspects a media page URL using yt-dlp and returns curated format presets.
func ProbeMedia(ctx context.Context, rawURL string, headers model.RequestHeaders) (model.ProbeResult, error) {
	return ProbeMediaWithStatus(ctx, rawURL, headers, nil)
}

// ProbeMediaWithStatus inspects a media page URL using yt-dlp, reporting setup status via onStatus.
func ProbeMediaWithStatus(ctx context.Context, rawURL string, headers model.RequestHeaders, onStatus func(string)) (model.ProbeResult, error) {
	ytdlpPath, err := EnsureYTDLP(ctx, onStatus)
	if err != nil {
		return model.ProbeResult{}, err
	}
	if onStatus != nil {
		onStatus("Checking video (yt-dlp)...")
	}

	args := []string{
		"-J",
		"--no-playlist",
		"--no-warnings",
	}
	if headers.UserAgent != "" {
		args = append(args, "--user-agent", headers.UserAgent)
	}
	if headers.Referer != "" {
		args = append(args, "--referer", headers.Referer)
	}
	args = append(args, rawURL)

	cmd := exec.CommandContext(ctx, ytdlpPath, args...)
	hideConsoleWindow(cmd)
	configureKillProcessTree(cmd)

	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return model.ProbeResult{}, fmt.Errorf("yt-dlp probe failed: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return model.ProbeResult{}, fmt.Errorf("yt-dlp probe failed: %w", err)
	}

	var info ytdlpInfo
	if err := json.Unmarshal(out, &info); err != nil {
		return model.ProbeResult{}, fmt.Errorf("parse yt-dlp metadata: %w", err)
	}

	formats := buildMediaFormats(info.Formats)
	baseName := strings.TrimSpace(info.Title)
	if baseName == "" {
		baseName = "video"
	}
	filename := sys.SanitizeFilename(baseName + ".mp4")

	var defaultSize int64
	if len(formats) > 0 {
		defaultSize = formats[0].Size
	}

	return model.ProbeResult{
		URL:          rawURL,
		FinalURL:     rawURL,
		Filename:     filename,
		TotalSize:    defaultSize,
		AcceptRanges: true,
		ContentType:  "video/mp4",
		IsMedia:      true,
		Extractor:    info.Extractor,
		Formats:      formats,
	}, nil
}

func buildMediaFormats(raw []ytdlpFormat) []model.MediaFormat {
	bestVideoSizeByHeight := make(map[int]int64)
	var bestAudioSize int64

	for _, f := range raw {
		sz := f.Filesize
		if sz <= 0 && f.FilesizeApprox > 0 {
			sz = int64(f.FilesizeApprox)
		}

		hasVideo := f.VCodec != "" && f.VCodec != "none"
		hasAudio := f.ACodec != "" && f.ACodec != "none"

		if hasAudio && !hasVideo {
			if sz > bestAudioSize {
				bestAudioSize = sz
			}
		}
		if hasVideo && f.Height > 0 {
			if sz > bestVideoSizeByHeight[f.Height] {
				bestVideoSizeByHeight[f.Height] = sz
			}
		}
	}

	standardHeights := []int{2160, 1440, 1080, 720, 480, 360, 240}
	heightSet := make(map[int]bool)
	for h := range bestVideoSizeByHeight {
		heightSet[h] = true
	}

	var heights []int
	for _, h := range standardHeights {
		if heightSet[h] {
			heights = append(heights, h)
		}
	}
	// If no standard heights matched, fall back to whatever heights exist.
	if len(heights) == 0 && len(heightSet) > 0 {
		for h := range heightSet {
			heights = append(heights, h)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(heights)))
	}

	formats := make([]model.MediaFormat, 0, len(heights)+2)
	for _, h := range heights {
		est := bestVideoSizeByHeight[h]
		if est > 0 && bestAudioSize > 0 {
			est += bestAudioSize
		}
		resLabel := fmt.Sprintf("%dp", h)
		switch h {
		case 2160:
			resLabel = "4K (2160p)"
		case 1440:
			resLabel = "2K (1440p)"
		case 1080:
			resLabel = "1080p HD"
		case 720:
			resLabel = "720p HD"
		}
		formats = append(formats, model.MediaFormat{
			ID:         fmt.Sprintf("bestvideo[height<=%d][ext=mp4]+bestaudio[ext=m4a]/bestvideo[height<=%d]+bestaudio/best[height<=%d]", h, h, h),
			Label:      fmt.Sprintf("MP4 — %s", resLabel),
			Ext:        "mp4",
			Resolution: fmt.Sprintf("%dp", h),
			Size:       est,
		})
	}

	if len(formats) == 0 {
		formats = append(formats, model.MediaFormat{
			ID:    bestVideoFmtID,
			Label: "MP4 — Best available",
			Ext:   "mp4",
		})
	}

	formats = append(formats, model.MediaFormat{
		ID:          audioMP3FormatID,
		Label:       "Audio Only — MP3",
		Ext:         "mp3",
		Size:        bestAudioSize,
		IsAudioOnly: true,
	})

	return formats
}

type ytdlpProgress struct {
	Percent float64
	Total   int64
	Speed   int64
	Done    bool
}

var (
	reProgressLine = regexp.MustCompile(`\[download\]\s+([\d.]+)%\s+of\s+~?\s*([\d.]+)([KMGTP]?i?B)(?:\s+at\s+([\d.]+)([KMGTP]?i?B)/s)?`)
	reAlreadyDone  = regexp.MustCompile(`\[download\]\s+.+\s+has already been downloaded`)
)

func parseYTDLPProgress(line string) (ytdlpProgress, bool) {
	if reAlreadyDone.MatchString(line) {
		return ytdlpProgress{Percent: 100, Done: true}, true
	}
	m := reProgressLine.FindStringSubmatch(line)
	if len(m) < 4 {
		return ytdlpProgress{}, false
	}
	pct, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return ytdlpProgress{}, false
	}
	totalVal, err := strconv.ParseFloat(m[2], 64)
	if err != nil {
		return ytdlpProgress{}, false
	}
	totalBytes := parseSizeBytes(totalVal, m[3])

	var speedBytes int64
	if len(m) >= 6 && m[4] != "" && m[5] != "" {
		if sv, err := strconv.ParseFloat(m[4], 64); err == nil {
			speedBytes = parseSizeBytes(sv, m[5])
		}
	}

	return ytdlpProgress{
		Percent: pct,
		Total:   totalBytes,
		Speed:   speedBytes,
		Done:    pct >= 100,
	}, true
}

func parseSizeBytes(val float64, unit string) int64 {
	u := strings.ToUpper(unit)
	mult := float64(1)
	switch u {
	case "KIB":
		mult = 1024
	case "MIB":
		mult = 1024 * 1024
	case "GIB":
		mult = 1024 * 1024 * 1024
	case "TIB":
		mult = 1024 * 1024 * 1024 * 1024
	case "KB":
		mult = 1000
	case "MB":
		mult = 1000 * 1000
	case "GB":
		mult = 1000 * 1000 * 1000
	case "TB":
		mult = 1000 * 1000 * 1000 * 1000
	}
	return int64(val * mult)
}

func runMediaDownload(ctx context.Context, item model.DownloadItem, onProgress func(model.DownloadItem)) model.DownloadItem {
	tools, err := EnsureMediaTools(ctx, nil)
	if err != nil && tools.YTDLPPath == "" {
		item.Status = model.StatusError
		item.Speed = 0
		item.Error = err.Error()
		item.UpdatedAt = time.Now()
		return item
	}

	if item.SaveDir != "" {
		_ = os.MkdirAll(item.SaveDir, 0o755)
	}

	isAudio := item.FormatID == audioMP3FormatID
	outputPath := item.FilePath
	if isAudio && strings.EqualFold(filepath.Ext(outputPath), ".mp4") {
		outputPath = strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".mp3"
		item.FilePath = outputPath
		item.Filename = filepath.Base(outputPath)
	}

	args := []string{
		"--newline",
		"--progress",
		"--no-playlist",
		"--no-warnings",
		"--continue",
	}
	if tools.FFmpegPath != "" {
		args = append(args, "--ffmpeg-location", filepath.Dir(tools.FFmpegPath))
	}
	if item.Headers.UserAgent != "" {
		args = append(args, "--user-agent", item.Headers.UserAgent)
	}
	if item.Headers.Referer != "" {
		args = append(args, "--referer", item.Headers.Referer)
	}

	if isAudio {
		args = append(args, "-f", "bestaudio/best", "-x", "--audio-format", "mp3")
		baseNoExt := strings.TrimSuffix(outputPath, filepath.Ext(outputPath))
		args = append(args, "-o", baseNoExt+".%(ext)s")
	} else {
		formatSel := item.FormatID
		if formatSel == "" {
			formatSel = bestVideoFmtID
		}
		args = append(args, "-f", formatSel, "--merge-output-format", "mp4")
		args = append(args, "-o", outputPath)
	}
	args = append(args, item.URL)

	cmd := exec.CommandContext(ctx, tools.YTDLPPath, args...)
	hideConsoleWindow(cmd)
	configureKillProcessTree(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		item.Status = model.StatusError
		item.Speed = 0
		item.Error = err.Error()
		item.UpdatedAt = time.Now()
		return item
	}
	cmd.Stderr = cmd.Stdout

	if err := cmd.Start(); err != nil {
		item.Status = model.StatusError
		item.Speed = 0
		item.Error = err.Error()
		item.UpdatedAt = time.Now()
		return item
	}

	var lastEmit time.Time
	var lastErrLine string

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if prog, ok := parseYTDLPProgress(line); ok {
			if prog.Total > 0 {
				item.TotalSize = prog.Total
				item.Downloaded = int64(float64(prog.Total) * (prog.Percent / 100.0))
			}
			item.Speed = prog.Speed
			item.UpdatedAt = time.Now()
			if time.Since(lastEmit) >= progressInterval || prog.Done {
				lastEmit = time.Now()
				if onProgress != nil {
					onProgress(cloneDownloadItem(item))
				}
			}
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "error:") {
			lastErrLine = line
		}
	}

	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		item.Status = model.StatusPaused
		item.Speed = 0
		item.UpdatedAt = time.Now()
		return item
	}

	if waitErr != nil {
		item.Status = model.StatusError
		item.Speed = 0
		if lastErrLine != "" {
			item.Error = lastErrLine
		} else {
			item.Error = waitErr.Error()
		}
		item.UpdatedAt = time.Now()
		return item
	}

	if st, err := os.Stat(item.FilePath); err == nil {
		item.TotalSize = st.Size()
		item.Downloaded = st.Size()
	} else if item.TotalSize > 0 {
		item.Downloaded = item.TotalSize
	}
	item.Status = model.StatusCompleted
	item.Speed = 0
	item.Error = ""
	item.UpdatedAt = time.Now()
	return item
}
