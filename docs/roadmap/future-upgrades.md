# Verno Download Manager — Future Upgrades & Roadmap

Ideas and technical notes for future versions of **Verno Download Manager**, mapped to the existing codebase structure.

---

## 1. Downloader Engine Improvements (`internal/downloader/`)

### Dynamic Work-Stealing Chunks
- **Current state:** `buildChunks` in `internal/downloader/engine.go` splits a file statically at the start. If one connection stalls near the end, faster idle workers wait.
- **Upgrade:** When a chunk finishes, inspect active sibling chunks for the largest remaining byte range (`> 512 KB`), split its remaining `end` in half, cancel/adjust its range ceiling, and spawn a new worker for the stolen half.

### Bandwidth / Speed Limiter
- **Current state:** Downloads run at full link speed.
- **Upgrade:**
  - Add `MaxSpeedKBps int64` (0 = unlimited) to `model.AppConfig` (and optionally per-`DownloadItem`).
  - Wrap `io.Reader` in `downloadChunk` / `runStreamDownload` with a shared token-bucket rate limiter (e.g., `golang.org/x/time/rate`) across active chunks.
  - Expose global and per-transfer speed limits in `SettingsModal.jsx` and `DetailsModal.jsx`.

### Expired Signed URL Refresh
- **Current state:** Resuming a download hours later on a signed CDN URL (e.g., GitHub Release assets, Google Drive) can fail with `403 Forbidden`.
- **Upgrade:**
  - Store the originating page URL alongside `Headers.Referer`.
  - When a resume gets `401`/`403`, show a **"Refresh link"** action in `TransferTable.jsx` that opens the source page in the browser and listens for a matching filename/redirect from `extension/background.js` to swap `DownloadItem.URL` without resetting `Chunks`.

### Checksum Verification (SHA-256 / MD5)
- **Upgrade:** Optional checksum field in `NewDownloadModal.jsx`; compute hash asynchronously upon completion and show a verified/mismatch indicator in `DetailsModal.jsx`.

---

## 2. Video & Streaming Support (`yt-dlp` + `ffmpeg`)

- **Goal:** Support downloading videos/audio from YouTube, TikTok, and HLS (`.m3u8`) / DASH (`.mpd`) streams without writing custom media parsers.
- **Upgrade:**
  - Add an `internal/media/` wrapper around `yt-dlp` (JSON metadata probe `--dump-single-json` + progress parsing `--newline`) and `ffmpeg` for muxing.
  - Add a **"Download media with Verno"** context menu / popup action in `extension/background.js` when on video pages, opening a format/resolution picker (`1080p`, `720p`, `Audio MP3`) in `NewDownloadModal.jsx`.

---

## 3. Batch Downloads & Automation

### Batch URL & Pattern Importer
- **Upgrade:** Add a **"Batch download"** mode in `NewDownloadModal.jsx` (or a dedicated modal) accepting multi-line URLs or numeric/alpha ranges (e.g., `https://example.com/part-[01-20].zip`) and queueing them via `Manager.Add`.

### Scheduler & Post-Download Actions
- **Upgrade:**
  - Add `ScheduledAt *time.Time` to `model.DownloadItem` (or a global schedule window in `AppConfig`).
  - Add optional post-queue actions when all active downloads finish: **None**, **Sleep**, or **Shutdown** (Windows `rundll32.exe` / `shutdown.exe`, macOS `pmset`).

### Auto-Categorize Save Folders
- **Upgrade:** Map file extensions to subfolders under `DefaultSaveDir` (e.g., `Programs/`, `Compressed/`, `Video/`, `Documents/`) configurable in `SettingsModal.jsx`.

---

## 4. UX & Distribution Polish

### Native Completion Notifications
- **Upgrade:** Trigger a native Windows/macOS notification when a download completes, with quick actions to **Open file** or **Open folder**.

### In-App Auto-Updater
- **Upgrade:** Query GitHub Releases API (`GET /repos/verlinof/verno-download-manager/releases/latest`) from `internal/app/` on startup or via a **Check for updates** button in `SettingsModal.jsx`, comparing against the embedded app version.

### Chrome Web Store / Edge Add-ons Publishing
- **Goal:** Allow 1-click extension installation instead of requiring *Developer mode → Load unpacked*.
- **Upgrade:** Package `extension/` cleanly, publish to Chrome Web Store / Edge Add-ons, and link the store listing directly from `README.md` and the installer's finish page.
