package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"verno-download-manager/internal/model"
)

type storeState struct {
	Config    model.AppConfig      `json:"config"`
	Downloads []model.DownloadItem `json:"downloads"`
}

// JSONStore persists application configuration and download state to a JSON file.
type JSONStore struct {
	mu        sync.RWMutex
	path      string
	config    model.AppConfig
	downloads []model.DownloadItem
}

// DefaultStatePath returns the default per-user state file path.
func DefaultStatePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "VernoDownloadManager", "state.json"), nil
}

// DefaultConfig returns sensible default application settings.
func DefaultConfig() model.AppConfig {
	saveDir := "Downloads"
	if homeDir, err := os.UserHomeDir(); err == nil && homeDir != "" {
		saveDir = filepath.Join(homeDir, "Downloads")
	}
	return model.AppConfig{
		DefaultSaveDir:     saveDir,
		MaxConcurrent:      3,
		ConnectionsPerFile: 8,
		BridgePort:         19876,
		MinimizeToTray:     true,
	}
}

// NewJSONStore creates a new JSONStore backed by the given file path.
func NewJSONStore(path string) *JSONStore {
	return &JSONStore{
		path:      path,
		config:    DefaultConfig(),
		downloads: []model.DownloadItem{},
	}
}

// Load reads state from disk. If the file does not exist, it initializes
// an empty download list and DefaultConfig(). Active downloads from a prior
// run are normalized to paused with speed reset to 0.
func (s *JSONStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.config = DefaultConfig()
			s.downloads = []model.DownloadItem{}
			return nil
		}
		return err
	}

	var state storeState
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}

	defaults := DefaultConfig()
	if state.Config.DefaultSaveDir == "" {
		state.Config.DefaultSaveDir = defaults.DefaultSaveDir
	}
	if state.Config.MaxConcurrent <= 0 {
		state.Config.MaxConcurrent = defaults.MaxConcurrent
	}
	if state.Config.ConnectionsPerFile <= 0 {
		state.Config.ConnectionsPerFile = defaults.ConnectionsPerFile
	}
	if state.Config.BridgePort <= 0 {
		state.Config.BridgePort = defaults.BridgePort
	}

	downloads := make([]model.DownloadItem, len(state.Downloads))
	for i, item := range state.Downloads {
		if item.Status == model.StatusDownloading {
			item.Status = model.StatusPaused
			item.Speed = 0
		}
		downloads[i] = cloneDownloadItem(item)
	}

	s.config = state.Config
	s.downloads = downloads
	return nil
}

// Save atomically writes the current state to disk using a temporary file and rename.
func (s *JSONStore) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked()
}

func (s *JSONStore) saveLocked() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	downloads := s.downloads
	if downloads == nil {
		downloads = []model.DownloadItem{}
	}

	payload, err := json.MarshalIndent(storeState{
		Config:    s.config,
		Downloads: downloads,
	}, "", "  ")
	if err != nil {
		return err
	}

	tmpPath := s.path + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	if _, err := f.Write(payload); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// ListDownloads returns all downloads sorted with the newest CreatedAt first.
func (s *JSONStore) ListDownloads() []model.DownloadItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]model.DownloadItem, len(s.downloads))
	for i, item := range s.downloads {
		out[i] = cloneDownloadItem(item)
	}

	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// GetDownload returns a download item by ID and whether it was found.
func (s *JSONStore) GetDownload(id string) (model.DownloadItem, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, item := range s.downloads {
		if item.ID == id {
			return cloneDownloadItem(item), true
		}
	}
	return model.DownloadItem{}, false
}

// UpsertDownload inserts or updates a download item and persists the state.
func (s *JSONStore) UpsertDownload(item model.DownloadItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cloned := cloneDownloadItem(item)
	for i := range s.downloads {
		if s.downloads[i].ID == cloned.ID {
			s.downloads[i] = cloned
			return s.saveLocked()
		}
	}

	s.downloads = append(s.downloads, cloned)
	return s.saveLocked()
}

// DeleteDownload removes a download item by ID and persists the state.
func (s *JSONStore) DeleteDownload(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.downloads {
		if s.downloads[i].ID == id {
			s.downloads = append(s.downloads[:i], s.downloads[i+1:]...)
			return s.saveLocked()
		}
	}
	return nil
}

// GetConfig returns the current application configuration.
func (s *JSONStore) GetConfig() model.AppConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config
}

// SaveConfig updates the application configuration and persists the state.
func (s *JSONStore) SaveConfig(cfg model.AppConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = cfg
	return s.saveLocked()
}

func cloneDownloadItem(item model.DownloadItem) model.DownloadItem {
	if item.Chunks != nil {
		chunks := make([]model.ChunkState, len(item.Chunks))
		copy(chunks, item.Chunks)
		item.Chunks = chunks
	}
	return item
}
