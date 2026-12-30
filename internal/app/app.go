package app

import (
	"context"
	"errors"
	"log"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"verno-download-manager/internal/bridge"
	"verno-download-manager/internal/downloader"
	"verno-download-manager/internal/model"
	"verno-download-manager/internal/store"
)

// App is the main Wails application controller bridging UI, downloader, store, and HTTP bridge.
type App struct {
	ctx          context.Context
	store        *store.JSONStore
	manager      *downloader.Manager
	bridge       *bridge.Server
	quitting     atomic.Bool
	windowHidden atomic.Bool
	compactMode  atomic.Bool
	showSeq      atomic.Int64
}

// New creates a new App instance.
func New() *App {
	return &App{}
}

type bridgeService struct {
	app *App
}

func (b *bridgeService) ProbeURL(ctx context.Context, rawURL string, headers model.RequestHeaders) (model.ProbeResult, error) {
	return downloader.Probe(ctx, rawURL, headers)
}

func (b *bridgeService) HandleIncoming(req model.IncomingDownload) (model.DownloadItem, error) {
	return b.app.HandleIncoming(req)
}

// Startup initializes store, download manager, and local HTTP bridge.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	statePath, err := store.DefaultStatePath()
	if err != nil {
		log.Printf("verno: failed to resolve default state path, using local state.json: %v", err)
		statePath = "state.json"
	}

	a.store = store.NewJSONStore(statePath)
	if err := a.store.Load(); err != nil {
		log.Printf("verno: failed to load state from %s: %v", statePath, err)
	}

	initNotifier(a)

	a.manager = downloader.NewManager(a.store, func(eventName string, payload any) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, eventName, payload)
		}
		if eventName == "download:updated" {
			if item, ok := payload.(model.DownloadItem); ok && item.Status == model.StatusCompleted {
				go notifyDownloadCompleted(a, item)
			}
		}
	})

	cfg := a.store.GetConfig()
	a.bridge = bridge.NewServer(cfg.BridgePort, &bridgeService{app: a})
	if err := a.bridge.Start(); err != nil {
		log.Printf("verno: failed to start bridge server on port %d: %v", cfg.BridgePort, err)
	}
}

// Shutdown gracefully stops the HTTP bridge and download manager.
func (a *App) Shutdown(ctx context.Context) {
	if a.bridge != nil {
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = a.bridge.Shutdown(shutCtx)
		cancel()
	}
	if a.manager != nil {
		a.manager.Shutdown()
	}
}

// IsQuitting reports whether the application is exiting rather than minimizing to tray.
func (a *App) IsQuitting() bool {
	return a.quitting.Load()
}

// MarkHidden records whether the main window is currently hidden in the system tray.
func (a *App) MarkHidden(hidden bool) {
	a.windowHidden.Store(hidden)
}

// HandleIncoming processes an incoming download request from the bridge or UI.
func (a *App) HandleIncoming(req model.IncomingDownload) (model.DownloadItem, error) {
	if req.FromBrowser {
		var probeRes model.ProbeResult
		if !downloader.IsMediaURL(req.URL) {
			probeCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()

			headers := model.RequestHeaders{
				Referer:   req.Referer,
				Cookie:    req.Cookie,
				UserAgent: req.UserAgent,
			}
			probeRes, _ = downloader.Probe(probeCtx, req.URL, headers)
		}

		useCompact := a.ctx != nil && (a.windowHidden.Load() || runtime.WindowIsMinimised(a.ctx))
		if useCompact {
			a.compactMode.Store(true)
			runtime.WindowSetMinSize(a.ctx, 500, 390)
			runtime.WindowSetSize(a.ctx, 540, 410)
			runtime.WindowCenter(a.ctx)
		}

		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "bridge:new-download", map[string]any{
				"request": req,
				"probe":   probeRes,
				"compact": useCompact,
			})
		}
		a.bringToFront()
		return model.DownloadItem{
			URL:      req.URL,
			Filename: req.Filename,
		}, nil
	}

	if a.manager == nil {
		return model.DownloadItem{}, errors.New("download manager not initialized")
	}
	return a.manager.Add(req)
}

// ListDownloads returns all persisted download items.
func (a *App) ListDownloads() []model.DownloadItem {
	if a.manager == nil {
		return []model.DownloadItem{}
	}
	return a.manager.List()
}

// ProbeURL inspects a remote URL for filename, total size, and range support.
func (a *App) ProbeURL(rawURL string, headers model.RequestHeaders) (model.ProbeResult, error) {
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	timeout := 15 * time.Second
	if downloader.IsMediaURL(rawURL) {
		timeout = 180 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	if downloader.IsMediaURL(rawURL) {
		return downloader.ProbeMediaWithStatus(ctx, rawURL, headers, func(msg string) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "media:tool-status", msg)
			}
		})
	}
	return downloader.Probe(ctx, rawURL, headers)
}

// AddDownload creates and optionally starts a new download.
func (a *App) AddDownload(req model.IncomingDownload) (model.DownloadItem, error) {
	if a.manager == nil {
		return model.DownloadItem{}, errors.New("download manager not initialized")
	}
	return a.manager.Add(req)
}

// StartOrResume starts or resumes a download by ID.
func (a *App) StartOrResume(id string) error {
	if a.manager == nil {
		return errors.New("download manager not initialized")
	}
	return a.manager.StartOrResume(id)
}

// Pause pauses an active or queued download by ID.
func (a *App) Pause(id string) error {
	if a.manager == nil {
		return errors.New("download manager not initialized")
	}
	return a.manager.Pause(id)
}

// PauseAll pauses all active and queued downloads.
func (a *App) PauseAll() error {
	if a.manager == nil {
		return nil
	}
	return a.manager.PauseAll()
}

// Delete removes a download and optionally deletes its file(s) from disk.
func (a *App) Delete(id string, deleteFile bool) error {
	if a.manager == nil {
		return errors.New("download manager not initialized")
	}
	return a.manager.Delete(id, deleteFile)
}

// GetConfig returns the current application configuration.
func (a *App) GetConfig() model.AppConfig {
	var cfg model.AppConfig
	if a.store == nil {
		cfg = store.DefaultConfig()
	} else {
		cfg = a.store.GetConfig()
	}
	cfg.RunOnStartup = isRunOnStartupEnabled()
	return cfg
}

// SaveConfig validates and persists the application configuration.
func (a *App) SaveConfig(cfg model.AppConfig) error {
	if a.store == nil {
		return errors.New("store not initialized")
	}
	defaults := store.DefaultConfig()
	if cfg.DefaultSaveDir == "" {
		cfg.DefaultSaveDir = defaults.DefaultSaveDir
	}
	if cfg.MaxConcurrent < 1 {
		cfg.MaxConcurrent = 1
	}
	if cfg.ConnectionsPerFile < 1 {
		cfg.ConnectionsPerFile = 1
	} else if cfg.ConnectionsPerFile > 16 {
		cfg.ConnectionsPerFile = 16
	}
	if cfg.BridgePort <= 0 {
		cfg.BridgePort = defaults.BridgePort
	}
	if err := setRunOnStartup(cfg.RunOnStartup); err != nil {
		return err
	}
	return a.store.SaveConfig(cfg)
}

// SelectSaveDir opens a native directory picker dialog.
func (a *App) SelectSaveDir() (string, error) {
	if a.ctx == nil {
		return "", errors.New("application context not ready")
	}
	defaultDir := ""
	if a.store != nil {
		defaultDir = a.store.GetConfig().DefaultSaveDir
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Select Download Folder",
		DefaultDirectory: defaultDir,
	})
}

// OpenFolder opens the OS file manager highlighting the downloaded file, or falls back to its directory.
func (a *App) OpenFolder(filePath string) error {
	return openInFileManager(filePath, a.GetConfig().DefaultSaveDir)
}

// UseBrowser registers a temporary bridge bypass and opens the URL in the default browser.
func (a *App) UseBrowser(rawURL string) error {
	if a.bridge != nil {
		a.bridge.AddBypass(rawURL)
	}
	if a.ctx != nil && rawURL != "" {
		runtime.BrowserOpenURL(a.ctx, rawURL)
	}
	return nil
}

// ShowWindow restores and brings the main application window to the front.
func (a *App) ShowWindow() {
	if a.ctx == nil {
		return
	}
	if a.compactMode.Swap(false) {
		runtime.WindowSetMinSize(a.ctx, 780, 500)
		runtime.WindowSetSize(a.ctx, 980, 640)
		runtime.WindowCenter(a.ctx)
		runtime.EventsEmit(a.ctx, "ui:exit-compact", nil)
	}
	a.bringToFront()
}

// FinishCompactDialog closes the compact download prompt and restores normal window sizing.
func (a *App) FinishCompactDialog(showMain bool) {
	if a.ctx == nil {
		return
	}
	if !a.compactMode.Swap(false) {
		return
	}
	if !showMain {
		runtime.WindowHide(a.ctx)
		a.windowHidden.Store(true)
	}
	runtime.WindowSetMinSize(a.ctx, 780, 500)
	runtime.WindowSetSize(a.ctx, 980, 640)
	if showMain {
		runtime.WindowCenter(a.ctx)
	}
}

func (a *App) bringToFront() {
	if a.ctx == nil {
		return
	}
	seq := a.showSeq.Add(1)
	a.windowHidden.Store(false)
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	forceForegroundWindow("Verno Download Manager")
	go func() {
		time.Sleep(250 * time.Millisecond)
		if a.ctx != nil && !a.quitting.Load() && a.showSeq.Load() == seq {
			runtime.WindowSetAlwaysOnTop(a.ctx, false)
		}
	}()
}

// QuitApp marks the app as quitting and terminates the Wails runtime.
func (a *App) QuitApp() {
	a.quitting.Store(true)
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}
