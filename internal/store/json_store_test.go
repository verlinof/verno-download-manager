package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"verno-download-manager/internal/model"
)

func TestDefaultStatePath(t *testing.T) {
	path, err := DefaultStatePath()
	if err != nil {
		t.Fatalf("DefaultStatePath() returned unexpected error: %v", err)
	}
	suffix := filepath.Join("VernoDownloadManager", "state.json")
	if !strings.HasSuffix(path, suffix) {
		t.Fatalf("DefaultStatePath() = %q, want suffix %q", path, suffix)
	}
}

func TestLoadMissingFileInitializesDefaults(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "nested", "state.json")
	s := NewJSONStore(statePath)

	if err := s.Load(); err != nil {
		t.Fatalf("Load() on missing file returned error: %v", err)
	}

	if downloads := s.ListDownloads(); len(downloads) != 0 {
		t.Fatalf("ListDownloads() len = %d, want 0", len(downloads))
	}

	gotCfg := s.GetConfig()
	wantCfg := DefaultConfig()
	if gotCfg != wantCfg {
		t.Fatalf("GetConfig() = %+v, want %+v", gotCfg, wantCfg)
	}
}

func TestUpsertSaveLoadRoundtripAndSorting(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	s := NewJSONStore(statePath)

	t1 := time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC)
	t2 := t1.Add(10 * time.Minute)

	older := model.DownloadItem{
		ID:           "dl-older",
		URL:          "https://example.com/a.zip",
		Filename:     "a.zip",
		SaveDir:      "/tmp",
		FilePath:     "/tmp/a.zip",
		TotalSize:    1000,
		Downloaded:   1000,
		Status:       model.StatusCompleted,
		AcceptRanges: true,
		Connections:  4,
		Chunks: []model.ChunkState{
			{Index: 0, Start: 0, End: 999, Downloaded: 1000},
		},
		CreatedAt: t1,
		UpdatedAt: t1,
	}

	newer := model.DownloadItem{
		ID:           "dl-newer",
		URL:          "https://example.com/b.iso",
		Filename:     "b.iso",
		SaveDir:      "/tmp",
		FilePath:     "/tmp/b.iso",
		TotalSize:    2000,
		Downloaded:   500,
		Status:       model.StatusQueued,
		AcceptRanges: true,
		Connections:  8,
		CreatedAt:    t2,
		UpdatedAt:    t2,
	}

	if err := s.UpsertDownload(older); err != nil {
		t.Fatalf("UpsertDownload(older) error: %v", err)
	}
	if err := s.UpsertDownload(newer); err != nil {
		t.Fatalf("UpsertDownload(newer) error: %v", err)
	}

	// Update existing item.
	newer.Downloaded = 750
	newer.UpdatedAt = t2.Add(time.Minute)
	if err := s.UpsertDownload(newer); err != nil {
		t.Fatalf("UpsertDownload(update newer) error: %v", err)
	}

	if err := s.Save(); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Ensure no leftover .tmp file remains after atomic Save.
	if _, err := os.Stat(statePath + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("expected temporary file %s to be removed, stat err = %v", statePath+".tmp", err)
	}

	reloaded := NewJSONStore(statePath)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("reloaded.Load() error: %v", err)
	}

	list := reloaded.ListDownloads()
	if len(list) != 2 {
		t.Fatalf("ListDownloads() len = %d, want 2", len(list))
	}
	if list[0].ID != "dl-newer" || list[1].ID != "dl-older" {
		t.Fatalf("ListDownloads() order = [%s, %s], want [dl-newer, dl-older]", list[0].ID, list[1].ID)
	}

	gotNewer, ok := reloaded.GetDownload("dl-newer")
	if !ok {
		t.Fatalf("GetDownload(dl-newer) returned ok=false")
	}
	if gotNewer.Downloaded != 750 {
		t.Fatalf("gotNewer.Downloaded = %d, want 750", gotNewer.Downloaded)
	}

	gotOlder, ok := reloaded.GetDownload("dl-older")
	if !ok {
		t.Fatalf("GetDownload(dl-older) returned ok=false")
	}
	if len(gotOlder.Chunks) != 1 || gotOlder.Chunks[0].Downloaded != 1000 {
		t.Fatalf("gotOlder.Chunks = %+v, want 1 chunk with Downloaded=1000", gotOlder.Chunks)
	}

	if _, ok := reloaded.GetDownload("missing"); ok {
		t.Fatalf("GetDownload(missing) returned ok=true, want false")
	}
}

func TestLoadNormalizesDownloadingToPaused(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	s := NewJSONStore(statePath)

	now := time.Now().UTC()
	active := model.DownloadItem{
		ID:         "dl-active",
		URL:        "https://example.com/active.bin",
		Filename:   "active.bin",
		Status:     model.StatusDownloading,
		Speed:      123456,
		Downloaded: 4096,
		TotalSize:  8192,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	completed := model.DownloadItem{
		ID:         "dl-done",
		URL:        "https://example.com/done.bin",
		Filename:   "done.bin",
		Status:     model.StatusCompleted,
		Speed:      0,
		Downloaded: 8192,
		TotalSize:  8192,
		CreatedAt:  now.Add(-time.Minute),
		UpdatedAt:  now,
	}

	if err := s.UpsertDownload(active); err != nil {
		t.Fatalf("UpsertDownload(active) error: %v", err)
	}
	if err := s.UpsertDownload(completed); err != nil {
		t.Fatalf("UpsertDownload(completed) error: %v", err)
	}

	reloaded := NewJSONStore(statePath)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	gotActive, ok := reloaded.GetDownload("dl-active")
	if !ok {
		t.Fatalf("GetDownload(dl-active) returned ok=false")
	}
	if gotActive.Status != model.StatusPaused {
		t.Fatalf("gotActive.Status = %q, want %q", gotActive.Status, model.StatusPaused)
	}
	if gotActive.Speed != 0 {
		t.Fatalf("gotActive.Speed = %d, want 0", gotActive.Speed)
	}

	gotDone, ok := reloaded.GetDownload("dl-done")
	if !ok {
		t.Fatalf("GetDownload(dl-done) returned ok=false")
	}
	if gotDone.Status != model.StatusCompleted {
		t.Fatalf("gotDone.Status = %q, want %q", gotDone.Status, model.StatusCompleted)
	}
}

func TestDeleteDownload(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	s := NewJSONStore(statePath)

	now := time.Now().UTC()
	for _, id := range []string{"dl-1", "dl-2"} {
		if err := s.UpsertDownload(model.DownloadItem{
			ID:        id,
			URL:       "https://example.com/" + id,
			Filename:  id,
			Status:    model.StatusQueued,
			CreatedAt: now,
			UpdatedAt: now,
		}); err != nil {
			t.Fatalf("UpsertDownload(%s) error: %v", id, err)
		}
	}

	if err := s.DeleteDownload("dl-1"); err != nil {
		t.Fatalf("DeleteDownload(dl-1) error: %v", err)
	}
	if err := s.DeleteDownload("does-not-exist"); err != nil {
		t.Fatalf("DeleteDownload(does-not-exist) error: %v", err)
	}

	if _, ok := s.GetDownload("dl-1"); ok {
		t.Fatalf("expected dl-1 to be deleted")
	}

	reloaded := NewJSONStore(statePath)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("reloaded.Load() error: %v", err)
	}

	list := reloaded.ListDownloads()
	if len(list) != 1 || list[0].ID != "dl-2" {
		t.Fatalf("reloaded ListDownloads() = %+v, want only dl-2", list)
	}
}

func TestConfigPersistence(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	s := NewJSONStore(statePath)

	custom := model.AppConfig{
		DefaultSaveDir:     filepath.Join(t.TempDir(), "CustomDownloads"),
		MaxConcurrent:      5,
		ConnectionsPerFile: 16,
		BridgePort:         21234,
		MinimizeToTray:     false,
	}

	if err := s.SaveConfig(custom); err != nil {
		t.Fatalf("SaveConfig() error: %v", err)
	}

	reloaded := NewJSONStore(statePath)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("reloaded.Load() error: %v", err)
	}

	got := reloaded.GetConfig()
	if got != custom {
		t.Fatalf("reloaded.GetConfig() = %+v, want %+v", got, custom)
	}
}
