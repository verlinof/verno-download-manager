package downloader

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"verno-download-manager/internal/model"
	"verno-download-manager/internal/sys"
)

const (
	defaultMaxConcurrent      = 3
	defaultConnectionsPerFile = 8
)

// Store defines the persistence and configuration interface required by Manager.
type Store interface {
	ListDownloads() []model.DownloadItem
	GetDownload(id string) (model.DownloadItem, bool)
	UpsertDownload(item model.DownloadItem) error
	DeleteDownload(id string) error
	GetConfig() model.AppConfig
}

type activeDownload struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// Manager coordinates download probing, queueing, execution, pause/resume, and shutdown.
type Manager struct {
	store   Store
	client  *http.Client
	onEvent func(eventName string, payload any)

	mu           sync.Mutex
	active       map[string]*activeDownload
	queue        []string
	shuttingDown bool
}

// NewManager creates a new download Manager.
func NewManager(store Store, onEvent func(eventName string, payload any)) *Manager {
	return &Manager{
		store:   store,
		client:  newDownloadHTTPClient(),
		onEvent: onEvent,
		active:  make(map[string]*activeDownload),
	}
}

func (m *Manager) emit(eventName string, payload any) {
	if m.onEvent != nil {
		m.onEvent(eventName, payload)
	}
}

// Add probes the URL (if needed), creates a DownloadItem, persists it, and starts it if AutoStart is true.
func (m *Manager) Add(req model.IncomingDownload) (model.DownloadItem, error) {
	headers := model.RequestHeaders{
		Referer:   req.Referer,
		Cookie:    req.Cookie,
		UserAgent: req.UserAgent,
	}

	isMedia := req.IsMedia || IsMediaURL(req.URL)
	var probe model.ProbeResult
	if isMedia && req.Filename != "" {
		probe = model.ProbeResult{
			URL:          req.URL,
			FinalURL:     req.URL,
			Filename:     sys.SanitizeFilename(req.Filename),
			AcceptRanges: true,
			IsMedia:      true,
		}
	} else {
		var err error
		probe, err = Probe(context.Background(), req.URL, headers)
		if err != nil {
			return model.DownloadItem{}, err
		}
		if probe.IsMedia {
			isMedia = true
		}
	}

	cfg := m.store.GetConfig()
	saveDir := req.SaveDir
	if saveDir == "" {
		saveDir = cfg.DefaultSaveDir
	}
	if saveDir == "" {
		saveDir = "."
	}
	if err := os.MkdirAll(saveDir, 0o755); err != nil {
		return model.DownloadItem{}, fmt.Errorf("create save dir: %w", err)
	}

	filename := probe.Filename
	if req.Filename != "" {
		filename = sys.SanitizeFilename(req.Filename)
	}
	filePath := sys.ResolveUniquePath(saveDir, filename)
	filename = filepath.Base(filePath)

	conns := cfg.ConnectionsPerFile
	if conns <= 0 {
		conns = defaultConnectionsPerFile
	}
	if conns > maxConnections {
		conns = maxConnections
	}
	if isMedia {
		conns = 1
	}

	now := time.Now()
	status := model.StatusPaused
	if req.AutoStart {
		status = model.StatusQueued
	}

	item := model.DownloadItem{
		ID:           newDownloadID(),
		URL:          req.URL,
		FinalURL:     probe.FinalURL,
		Filename:     filename,
		SaveDir:      saveDir,
		FilePath:     filePath,
		TotalSize:    probe.TotalSize,
		Status:       status,
		AcceptRanges: probe.AcceptRanges,
		Connections:  conns,
		IsMedia:      isMedia,
		FormatID:     req.FormatID,
		FormatLabel:  req.FormatLabel,
		Headers:      headers,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := m.store.UpsertDownload(item); err != nil {
		return model.DownloadItem{}, err
	}
	m.emit("download:updated", cloneDownloadItem(item))

	if req.AutoStart {
		if err := m.StartOrResume(item.ID); err != nil {
			return item, err
		}
		if updated, ok := m.store.GetDownload(item.ID); ok {
			return updated, nil
		}
	}

	return item, nil
}

// StartOrResume starts or resumes a download, or queues it if MaxConcurrent is reached.
func (m *Manager) StartOrResume(id string) error {
	item, ok := m.store.GetDownload(id)
	if !ok {
		return fmt.Errorf("download %q not found", id)
	}
	if item.Status == model.StatusCompleted {
		return nil
	}

	cfg := m.store.GetConfig()
	maxConc := cfg.MaxConcurrent
	if maxConc <= 0 {
		maxConc = defaultMaxConcurrent
	}

	m.mu.Lock()
	if m.shuttingDown {
		m.mu.Unlock()
		return errors.New("manager is shutting down")
	}
	if _, running := m.active[id]; running {
		m.mu.Unlock()
		return nil
	}
	if len(m.active) >= maxConc {
		m.enqueueLocked(id)
		m.mu.Unlock()

		item.Status = model.StatusQueued
		item.Error = ""
		item.UpdatedAt = time.Now()
		_ = m.store.UpsertDownload(item)
		m.emit("download:updated", cloneDownloadItem(item))
		return nil
	}

	m.removeFromQueueLocked(id)
	m.startLocked(item)
	m.mu.Unlock()
	return nil
}

func (m *Manager) startLocked(item model.DownloadItem) {
	ctx, cancel := context.WithCancel(context.Background())
	act := &activeDownload{
		cancel: cancel,
		done:   make(chan struct{}),
	}
	m.active[item.ID] = act

	item.Status = model.StatusDownloading
	item.Error = ""
	item.Speed = 0
	item.UpdatedAt = time.Now()
	_ = m.store.UpsertDownload(item)
	m.emit("download:updated", cloneDownloadItem(item))

	go func(initial model.DownloadItem) {
		defer close(act.done)
		defer cancel()

		var finalItem model.DownloadItem
		if initial.IsMedia {
			finalItem = runMediaDownload(ctx, initial, func(snap model.DownloadItem) {
				_ = m.store.UpsertDownload(snap)
				m.emit("download:progress", cloneDownloadItem(snap))
			})
		} else {
			finalItem = runDownload(ctx, m.client, initial, func(snap model.DownloadItem) {
				_ = m.store.UpsertDownload(snap)
				m.emit("download:progress", cloneDownloadItem(snap))
			})
		}

		_ = m.store.UpsertDownload(finalItem)
		m.emit("download:updated", cloneDownloadItem(finalItem))

		m.mu.Lock()
		delete(m.active, initial.ID)
		m.mu.Unlock()

		m.scheduleNext()
	}(item)
}

func (m *Manager) scheduleNext() {
	cfg := m.store.GetConfig()
	maxConc := cfg.MaxConcurrent
	if maxConc <= 0 {
		maxConc = defaultMaxConcurrent
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shuttingDown {
		return
	}

	for len(m.active) < maxConc && len(m.queue) > 0 {
		nextID := m.queue[0]
		m.queue = m.queue[1:]
		if _, running := m.active[nextID]; running {
			continue
		}
		item, ok := m.store.GetDownload(nextID)
		if !ok || item.Status == model.StatusCompleted || item.Status == model.StatusPaused {
			continue
		}
		m.startLocked(item)
	}
}

func (m *Manager) enqueueLocked(id string) {
	for _, qid := range m.queue {
		if qid == id {
			return
		}
	}
	m.queue = append(m.queue, id)
}

func (m *Manager) removeFromQueueLocked(id string) {
	for i, qid := range m.queue {
		if qid == id {
			m.queue = append(m.queue[:i], m.queue[i+1:]...)
			return
		}
	}
}

// Pause cancels an active or queued download and waits for its state to flush cleanly.
func (m *Manager) Pause(id string) error {
	m.mu.Lock()
	m.removeFromQueueLocked(id)
	act, running := m.active[id]
	if running {
		act.cancel()
	}
	m.mu.Unlock()

	if running {
		<-act.done
		return nil
	}

	item, ok := m.store.GetDownload(id)
	if !ok {
		return fmt.Errorf("download %q not found", id)
	}
	if item.Status == model.StatusQueued || item.Status == model.StatusDownloading {
		item.Status = model.StatusPaused
		item.Speed = 0
		item.UpdatedAt = time.Now()
		if err := m.store.UpsertDownload(item); err != nil {
			return err
		}
		m.emit("download:updated", cloneDownloadItem(item))
	}
	return nil
}

// PauseAll pauses all active and queued downloads.
func (m *Manager) PauseAll() error {
	m.mu.Lock()
	queuedIDs := make([]string, len(m.queue))
	copy(queuedIDs, m.queue)
	m.queue = nil

	activeList := make([]*activeDownload, 0, len(m.active))
	for _, act := range m.active {
		act.cancel()
		activeList = append(activeList, act)
	}
	m.mu.Unlock()

	for _, id := range queuedIDs {
		if item, ok := m.store.GetDownload(id); ok && item.Status == model.StatusQueued {
			item.Status = model.StatusPaused
			item.Speed = 0
			item.UpdatedAt = time.Now()
			_ = m.store.UpsertDownload(item)
			m.emit("download:updated", cloneDownloadItem(item))
		}
	}

	for _, act := range activeList {
		<-act.done
	}
	return nil
}

// Delete stops any active download, removes it from the store, and optionally deletes files from disk.
func (m *Manager) Delete(id string, deleteFile bool) error {
	m.mu.Lock()
	m.removeFromQueueLocked(id)
	act, running := m.active[id]
	if running {
		act.cancel()
	}
	m.mu.Unlock()

	if running {
		<-act.done
	}

	item, ok := m.store.GetDownload(id)
	if err := m.store.DeleteDownload(id); err != nil {
		return err
	}

	if ok && deleteFile {
		if item.FilePath != "" {
			if err := os.Remove(item.FilePath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if err := os.Remove(item.FilePath + ".part"); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			_ = os.Remove(item.FilePath + ".ytdl")
		}
	}

	return nil
}

// List returns all downloads from the store.
func (m *Manager) List() []model.DownloadItem {
	return m.store.ListDownloads()
}

// Shutdown pauses all active downloads cleanly and flushes state.
func (m *Manager) Shutdown() {
	m.mu.Lock()
	m.shuttingDown = true
	m.mu.Unlock()

	_ = m.PauseAll()
}

func newDownloadID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("dl-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
