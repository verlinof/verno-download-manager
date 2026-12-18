# Verno Download Manager

A lightweight Windows desktop download manager built with **Go + Wails v2**, featuring multi-connection segmented downloads, pause/resume persistence, system tray integration, and a Chrome/Edge/Brave extension (_"Download with Verno"_ + auto-intercept).

---

## Prerequisites

- **Running the prebuilt `.exe`:**
  - Windows 10 / 11 (includes Microsoft Edge WebView2 Runtime).
  - A Chromium-based browser (Chrome, Edge, Brave, etc.) for browser integration.
- **Building from source:**
  - **Go 1.24+**
  - _(Optional)_ **pnpm / Node.js** only if you modify Tailwind classes in `frontend/` and want to regenerate `frontend/src/tailwind.css`.

---

## Setup & Running

### 1. Run the Desktop App

Launch `verno-download-manager.exe` directly, or run from source:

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

- **Manual download:** Click **New Download** in Verno and paste a URL.
- **Context menu:** Right-click any link, video, audio, or image in the browser → **Download with Verno**.
- **Auto-intercept (IDM-style):** When enabled in the extension popup, matching downloads automatically open the **New Download** dialog in Verno:
  - **Start Download:** Begin multi-thread downloading immediately.
  - **Download Later:** Add to the queue in `paused` state.
  - **Use Browser:** Cancel in Verno and let the browser download the URL normally.

---

## Building

```powershell
go build -tags desktop,production -ldflags "-H windowsgui" -o verno-download-manager.exe .
```

If you edit Tailwind classes in `frontend/index.html` or `frontend/src/app.js`, rebuild the CSS bundle first:

```powershell
pnpm dlx @tailwindcss/cli -i frontend/src/input.css -o frontend/src/tailwind.css --minify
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
├── main.go                 # Wails entry point & embedded frontend assets
├── extension/              # Chrome/Edge/Brave Manifest V3 extension
├── frontend/               # Embedded Tailwind CSS + Vanilla JS UI
└── internal/
    ├── app/                # Wails controller, tray icon, Windows foreground helper
    ├── bridge/             # Local HTTP bridge (127.0.0.1:19876)
    ├── downloader/         # Probe, multi-chunk engine, and queue manager
    ├── model/              # Shared data models
    ├── store/              # Atomic JSON persistence (%APPDATA%\VernoDownloadManager\state.json)
    └── sys/                # Windows filename sanitization & collision handling
```
