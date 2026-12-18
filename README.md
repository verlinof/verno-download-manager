<div align="center">
  <img src="assets/icon.png" alt="Verno Download Manager" width="96" />
  <h1>Verno Download Manager</h1>
  <p>A lightweight Windows desktop download manager built with <strong>Go + Wails v2</strong>, featuring multi-connection downloads, pause/resume persistence, system tray integration, and browser support for Chrome, Edge, and Brave.</p>
</div>

---

## Features

- **Multi-connection downloads:** Splits range-capable files into parallel chunks (configurable up to 16 connections) with automatic fallback to single-stream for servers without `Range` support.
- **Pause, resume & queue persistence:** Saves chunk byte offsets atomically to `%APPDATA%\VernoDownloadManager\state.json`.
- **IDM-style confirmation dialog:** Intercepts matching browser downloads or context-menu links, probes file size and resume support, lets you choose the save folder, or lets you click **Use browser** to fall back to the browser.
- **System tray & Windows startup:** Minimizes to the system tray on close and optionally starts minimized on Windows boot.
- **Private browser integration:** Communicates directly with the browser extension on your machine—no Docker, external database, or separate server setup required.

---

## Prerequisites

- **Running the prebuilt `.exe`:**
  - Windows 10 / 11 (includes Microsoft Edge WebView2 Runtime).
  - A Chromium-based browser (Chrome, Edge, Brave, etc.) for browser integration.
- **Building from source:**
  - **Go 1.24+**
  - **Node.js + pnpm** (for building the React + Tailwind frontend in `frontend/`)

---

## Setup & Running

### 1. Run the Desktop App
Launch `verno-download-manager.exe` directly (or pass `--minimized` to start in the system tray), or run from source:

```powershell
go run -tags desktop,dev .
```

- Closing the main window (`X`) minimizes the app to the **System Tray** so it can keep receiving links from your browser.
- Right-click the tray icon and choose **Quit** to exit completely.

### 2. Install the Browser Extension (Chrome / Edge / Brave)
1. Open `chrome://extensions`, `edge://extensions`, or `brave://extensions`.
2. Enable **Developer mode**.
3. Click **Load unpacked** and select the `extension/` directory.
4. Click the Verno extension icon in your browser toolbar to verify the status shows **Connected** while the desktop app is running.

---

## Usage

- **Manual download:** Click **Add download** in Verno and paste a URL.
- **Context menu:** Right-click any link, video, audio, or image in the browser → **Download with Verno**.
- **Auto-intercept (IDM-style):** When enabled in the extension popup, matching downloads automatically open the **New download** dialog in Verno:
  - **Start download:** Begin multi-thread downloading immediately.
  - **Download later:** Add to the queue in `paused` state.
  - **Use browser:** Cancel in Verno and let the browser download the URL normally.

---

## Building

Build the React frontend first, then compile the Windows executable:

```powershell
cd frontend
pnpm install
pnpm build
cd ..
go build -tags desktop,production -ldflags "-H windowsgui" -o verno-download-manager.exe .
```

To build the Windows installer (`VernoDownloadManagerSetup.exe`) with [Inno Setup](https://jrsoftware.org/isinfo.php):

```powershell
iscc installer/verno.iss
```

---

## Testing

```powershell
go test ./...
```

---

## Project Structure

```text
verno-download-manager/
├── main.go                     # Wails entry point, embedded assets & tray icon
├── rsrc_windows_amd64.syso     # Windows resource file (embeds app/titlebar icon)
├── assets/                     # Source PNG and multi-size ICO app icons
├── extension/                  # Chrome/Edge/Brave Manifest V3 extension + icons
├── frontend/                   # Vite + React + Tailwind CSS UI
├── installer/                  # Inno Setup script (verno.iss)
└── internal/
    ├── app/                    # Wails controller, tray menu, Windows startup & focus helpers
    ├── bridge/                 # Browser-extension integration handler
    ├── downloader/             # Probe, multi-chunk engine, and queue manager
    ├── model/                  # Shared data models
    ├── store/                  # Atomic JSON persistence (%APPDATA%\VernoDownloadManager\state.json)
    └── sys/                    # Windows filename sanitization & collision handling
```
