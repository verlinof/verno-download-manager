# YouTube & Media Download Integration (`yt-dlp` + `ffmpeg`) — Design

Date: 2026-12-23
Status: Draft (awaiting approval)

## Intent & Why
Users expect IDM-like YouTube video downloading directly from Verno Download Manager. Currently Verno only supports direct HTTP/HTTPS file downloads (`HEAD`/Range `GET` probing and multi-chunk downloads) and ignores `blob:`/`data:` streams in the browser extension. Adding `yt-dlp` + `ffmpeg` support lets Verno download YouTube (and other `yt-dlp`-supported media pages) with format/quality selection, plus an in-page **Download with Verno** button on YouTube.

## Goals
1. Detect media page URLs (starting with YouTube `watch`, `shorts`, `youtu.be`) and probe available formats/resolutions (e.g. 1080p, 720p, 480p, Audio MP3) via `yt-dlp`.
2. Automatically locate `yt-dlp` and `ffmpeg` on `PATH` (or `%APPDATA%\VernoDownloadManager\bin\`); if missing, download them automatically into `%APPDATA%\VernoDownloadManager\bin\` with progress/status feedback.
3. Download, parse live progress (percent, speed, downloaded/total bytes), support pause/cancel/resume, and mux video + audio via `ffmpeg` through the existing `downloader.Manager` and UI table.
4. Inject a **Download with Verno** button below the YouTube video player (near Like/Share actions) in the Chrome/Edge/Brave extension, while keeping the existing right-click **Download with Verno** context menu working.
5. Keep direct HTTP/HTTPS downloads unchanged.

## Non-Goals
- Full IDM-style `webRequest` sniffer for arbitrary HLS/DASH/m3u8 streams on every website.
- Playlist batch downloading (single video URL per download item for now).
- Bundling `yt-dlp` / `ffmpeg` binaries inside the Inno Setup installer.
- Automatic background self-updating of `yt-dlp` (manual/re-download only when missing or triggered later).

## Constraints
- Must work cleanly on Windows 10/11 (primary target), without spawning visible console windows (`HideWindow: true` on `exec.Cmd` for Windows).
- Must fit existing `store.JSONStore` atomic persistence and Wails event model (`download:progress`, `download:updated`, `bridge:new-download`).
- Extension must remain Manifest V3 and compatible with Chrome, Edge, and Brave.

## Approaches Considered
1. **`yt-dlp` + `ffmpeg` with auto-download (chosen):** Check `PATH` and app bin dir first; download official binaries into `%APPDATA%\VernoDownloadManager\bin\` if missing. Keeps installer small, avoids manual terminal setup for users, and stays resilient when YouTube changes.
2. **Require `yt-dlp` + `ffmpeg` on system `PATH`:** Simpler code, but poor UX for non-technical Windows users.
3. **Bundle `yt-dlp` + `ffmpeg` inside installer:** Works offline immediately, but inflates installer by ~100MB+ and binaries go stale quickly.

## Architecture & Changes

### 1. Data Model (`internal/model/download.go`)
- Add `MediaFormat` struct: `ID`, `Label`, `Ext`, `Resolution`, `Size`, `IsAudioOnly`.
- Extend `ProbeResult` with:
  - `IsMedia bool` (`json:"isMedia,omitempty"`)
  - `Formats []MediaFormat` (`json:"formats,omitempty"`)
  - `Extractor string` (`json:"extractor,omitempty"`)
- Extend `IncomingDownload` and `DownloadItem` with:
  - `IsMedia bool` (`json:"isMedia,omitempty"`)
  - `FormatID string` (`json:"formatId,omitempty"`) (e.g. `bestvideo[height<=1080]+bestaudio/best`, specific format id, or `audio_mp3`)
  - `FormatLabel string` (`json:"formatLabel,omitempty"`)

### 2. Tool Manager (`internal/downloader/tools.go`)
- Resolves `yt-dlp` and `ffmpeg` paths:
  1. Check `exec.LookPath`.
  2. Check `<os.UserConfigDir()>/VernoDownloadManager/bin/` (`.exe` on Windows).
- Provides `EnsureMediaTools(ctx, onStatus)`:
  - Downloads `yt-dlp.exe` from GitHub latest release (`yt-dlp/yt-dlp`) if missing.
  - Downloads `ffmpeg` Windows build archive (e.g., `BtbN/FFmpeg-Builds` or `gyan.dev` essentials zip) and extracts `ffmpeg.exe` into the bin dir if missing.
  - Uses a mutex so concurrent probes/downloads don't download tools twice.

### 3. Media Probe & Execution (`internal/downloader/media.go`)
- `IsMediaURL(rawURL string) bool`: recognizes YouTube (`youtube.com/watch`, `youtube.com/shorts`, `youtu.be`, `music.youtube.com`) and can be extended easily.
- `ProbeMedia(ctx, rawURL, headers)`:
  - Runs `yt-dlp -J --no-playlist <url>` (passing `--cookies-from-browser`/headers when present).
  - Builds a clean deduplicated preset list in `ProbeResult.Formats`: e.g. Best available, 2160p, 1440p, 1080p, 720p, 480p, 360p (only heights actually available), plus **Audio Only (MP3)**.
  - Uses the video title + `.mp4` (or `.mp3`) sanitized via `sys.SanitizeFilename` as `Filename`.
- `runMediaDownload(ctx, item, onProgress)`:
  - Invokes `yt-dlp --newline --no-playlist --progress --ffmpeg-location <dir> -f <selector> -o <outputTemplate> <url>` (plus `-x --audio-format mp3` for audio-only, `--merge-output-format mp4` for video).
  - Parses progress lines (percent, total size, speed) and throttles `onProgress` updates into `model.DownloadItem`.
  - Uses `exec.CommandContext` so pausing cancels the process cleanly (leaving `.part` file for `yt-dlp`'s built-in resume).
  - Sets Windows `SysProcAttr{HideWindow: true}` via platform-specific helper files (`proc_windows.go` / `proc_other.go`).

### 4. Manager & App Integration (`internal/downloader/manager.go`, `internal/app/app.go`)
- `Probe(ctx, rawURL, headers)`: routes to `ProbeMedia` when `IsMediaURL(rawURL)` is true (gracefully falling back or returning an informative error if tools are being downloaded/fail).
- `Manager.startLocked`: routes to `runMediaDownload` when `item.IsMedia` is true, otherwise existing `runDownload`.
- `App.HandleIncoming` / `App.ProbeURL`: keeps existing signatures so Wails bindings remain compatible.

### 5. Frontend (`frontend/src/components/NewDownloadModal.jsx`)
- When `probe.isMedia` is true and `probe.formats?.length > 0`:
  - Show a **Quality / Format** `<select>` dropdown (defaults to first/best format).
  - Update filename extension when switching between video (`.mp4`) and audio-only (`.mp3`).
  - Pass `isMedia`, `formatId`, and `formatLabel` into `app.AddDownload(...)`.
- Show a friendly status message in the probe bar if Verno is auto-downloading `yt-dlp`/`ffmpeg` for the first time.

### 6. Browser Extension (`extension/`)
- Add `extension/youtube.js` content script registered in `extension/manifest.json` for `https://www.youtube.com/*` and `https://m.youtube.com/*`.
- Observe SPA navigation (`yt-navigate-finish` + `MutationObserver`) to inject a **Download with Verno** button in the action bar below the video player (`#top-level-buttons-computed` / `#actions`), styled to blend with YouTube's rounded pill buttons (supporting both light and dark mode).
- Clicking the button sends a message to `extension/background.js`, which calls `sendToVerno(tabUrl, title, tabUrl, true)`.
- Existing right-click context menu **Download with Verno** stays unchanged and also works on YouTube links.

## Decisions Left to the Builder
- Exact Windows `ffmpeg` zip URL (preferring stable official GitHub release asset such as `BtbN/FFmpeg-Builds` win64 GPL essentials zip) and zip extraction implementation using Go stdlib `archive/zip`.
- Exact CSS spacing/hover polish for the YouTube pill button.
- Progress regex handling for slight `yt-dlp` output variations.
- Unit tests for `IsMediaURL`, format list deduplication/building, and `yt-dlp` progress line parsing.
