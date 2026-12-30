package downloader

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"verno-download-manager/internal/model"
)

type memStore struct {
	mu        sync.RWMutex
	downloads map[string]model.DownloadItem
	cfg       model.AppConfig
}

func newMemStore(cfg model.AppConfig) *memStore {
	return &memStore{
		downloads: make(map[string]model.DownloadItem),
		cfg:       cfg,
	}
}

func (s *memStore) ListDownloads() []model.DownloadItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.DownloadItem, 0, len(s.downloads))
	for _, it := range s.downloads {
		out = append(out, cloneDownloadItem(it))
	}
	return out
}

func (s *memStore) GetDownload(id string) (model.DownloadItem, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.downloads[id]
	if !ok {
		return model.DownloadItem{}, false
	}
	return cloneDownloadItem(it), true
}

func (s *memStore) UpsertDownload(item model.DownloadItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.downloads[item.ID] = cloneDownloadItem(item)
	return nil
}

func (s *memStore) DeleteDownload(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.downloads, id)
	return nil
}

func (s *memStore) GetConfig() model.AppConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func makePatternData(size int) []byte {
	data := make([]byte, size)
	for i := range data {
		data[i] = byte((i*31 + i/257) & 0xff)
	}
	return data
}

func waitForStatus(t *testing.T, mgr *Manager, id string, want model.Status, timeout time.Duration) model.DownloadItem {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		for _, it := range mgr.List() {
			if it.ID == id {
				if it.Status == want {
					return it
				}
				if it.Status == model.StatusError && want != model.StatusError {
					t.Fatalf("download %s entered error state: %s", id, it.Error)
				}
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for download %s to reach status %s", id, want)
	return model.DownloadItem{}
}

func TestMultiChunkDownloadWithRanges(t *testing.T) {
	const fileSize = 512 * 1024 // 512 KiB (> 256 KiB threshold)
	payload := makePatternData(fileSize)

	var rangeRequests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			rangeRequests.Add(1)
		}
		w.Header().Set("Content-Disposition", `attachment; filename="archive.bin"`)
		http.ServeContent(w, r, "archive.bin", time.Unix(1700000000, 0), bytes.NewReader(payload))
	}))
	defer srv.Close()

	dir := t.TempDir()
	store := newMemStore(model.AppConfig{
		DefaultSaveDir:     dir,
		MaxConcurrent:      2,
		ConnectionsPerFile: 4,
	})

	var eventCount atomic.Int32
	mgr := NewManager(store, func(eventName string, payload any) {
		eventCount.Add(1)
	})
	defer mgr.Shutdown()

	item, err := mgr.Add(model.IncomingDownload{
		URL:       srv.URL + "/download",
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	done := waitForStatus(t, mgr, item.ID, model.StatusCompleted, 10*time.Second)
	if len(done.Chunks) != 4 {
		t.Fatalf("expected 4 chunks, got %d", len(done.Chunks))
	}
	if rangeRequests.Load() < 4 {
		t.Fatalf("expected at least 4 range requests, got %d", rangeRequests.Load())
	}
	if eventCount.Load() == 0 {
		t.Fatalf("expected download events to be emitted")
	}

	got, err := os.ReadFile(done.FilePath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if sha256.Sum256(got) != sha256.Sum256(payload) {
		t.Fatalf("downloaded file content mismatch (got %d bytes, want %d bytes)", len(got), len(payload))
	}
}

func TestPauseAndResumeMultiChunk(t *testing.T) {
	const fileSize = 512 * 1024 // 512 KiB
	payload := makePatternData(fileSize)

	var (
		servedBytes atomic.Int64
		throttled   atomic.Bool
	)
	throttled.Store(true)

	midFlightReached := make(chan struct{})
	var signalOnce sync.Once

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Type", "application/octet-stream")

		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			w.WriteHeader(http.StatusOK)
			return
		}

		rangeHdr := r.Header.Get("Range")
		if rangeHdr == "" {
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(payload)
			return
		}

		spec := strings.TrimPrefix(rangeHdr, "bytes=")
		parts := strings.SplitN(spec, "-", 2)
		start, err1 := strconv.ParseInt(parts[0], 10, 64)
		end, err2 := strconv.ParseInt(parts[1], 10, 64)
		if err1 != nil || err2 != nil || start < 0 || end >= int64(len(payload)) || start > end {
			http.Error(w, "invalid range", http.StatusRequestedRangeNotSatisfiable)
			return
		}

		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(payload)))
		w.Header().Set("Content-Length", strconv.FormatInt(end-start+1, 10))
		w.WriteHeader(http.StatusPartialContent)

		flusher, _ := w.(http.Flusher)
		const step = 16 * 1024
		for pos := start; pos <= end; {
			select {
			case <-r.Context().Done():
				return
			default:
			}

			chunkEnd := pos + step - 1
			if chunkEnd > end {
				chunkEnd = end
			}
			n, err := w.Write(payload[pos : chunkEnd+1])
			if err != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
			pos += int64(n)
			total := servedBytes.Add(int64(n))
			if total >= 64*1024 {
				signalOnce.Do(func() { close(midFlightReached) })
			}
			if throttled.Load() {
				time.Sleep(15 * time.Millisecond)
			}
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	store := newMemStore(model.AppConfig{
		DefaultSaveDir:     dir,
		MaxConcurrent:      2,
		ConnectionsPerFile: 4,
	})
	mgr := NewManager(store, nil)
	defer mgr.Shutdown()

	item, err := mgr.Add(model.IncomingDownload{
		URL:       srv.URL + "/large.bin",
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	select {
	case <-midFlightReached:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for mid-flight download progress")
	}

	if err := mgr.Pause(item.ID); err != nil {
		t.Fatalf("Pause failed: %v", err)
	}

	paused, ok := store.GetDownload(item.ID)
	if !ok {
		t.Fatal("download missing after pause")
	}
	if paused.Status != model.StatusPaused {
		t.Fatalf("expected status paused, got %s", paused.Status)
	}
	if paused.Downloaded <= 0 || paused.Downloaded >= fileSize {
		t.Fatalf("expected partial progress on pause, got %d / %d", paused.Downloaded, fileSize)
	}

	// Unthrottle and resume to completion.
	throttled.Store(false)
	if err := mgr.StartOrResume(item.ID); err != nil {
		t.Fatalf("StartOrResume failed: %v", err)
	}

	done := waitForStatus(t, mgr, item.ID, model.StatusCompleted, 10*time.Second)
	got, err := os.ReadFile(done.FilePath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if sha256.Sum256(got) != sha256.Sum256(payload) {
		t.Fatalf("resumed file content mismatch (got %d bytes, want %d bytes)", len(got), len(payload))
	}
}

func TestFallbackSingleConnectionWithoutRanges(t *testing.T) {
	const fileSize = 300 * 1024 // 300 KiB
	payload := makePatternData(fileSize)

	var getCount atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		getCount.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dir := t.TempDir()
	store := newMemStore(model.AppConfig{
		DefaultSaveDir:     dir,
		MaxConcurrent:      2,
		ConnectionsPerFile: 8,
	})
	mgr := NewManager(store, nil)
	defer mgr.Shutdown()

	item, err := mgr.Add(model.IncomingDownload{
		URL:       srv.URL + "/stream.dat",
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if item.AcceptRanges {
		t.Fatalf("expected AcceptRanges=false")
	}

	done := waitForStatus(t, mgr, item.ID, model.StatusCompleted, 10*time.Second)
	if getCount.Load() != 1 {
		t.Fatalf("expected exactly 1 GET request for non-range server, got %d", getCount.Load())
	}
	if len(done.Chunks) != 0 {
		t.Fatalf("expected 0 chunks for single-stream download, got %d", len(done.Chunks))
	}

	got, err := os.ReadFile(done.FilePath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if sha256.Sum256(got) != sha256.Sum256(payload) {
		t.Fatalf("streamed file content mismatch (got %d bytes, want %d bytes)", len(got), len(payload))
	}
}

func TestMultiChunkDownloadRetriesTransientFailure(t *testing.T) {
	const fileSize = 512 * 1024
	payload := makePatternData(fileSize)

	var injected503 atomic.Bool
	var injectedDrop atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rangeHeader := r.Header.Get("Range")
		if r.Method == http.MethodGet && rangeHeader != "" {
			if injected503.CompareAndSwap(false, true) {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			if injectedDrop.CompareAndSwap(false, true) {
				spec := strings.TrimPrefix(rangeHeader, "bytes=")
				parts := strings.SplitN(spec, "-", 2)
				start, err1 := strconv.ParseInt(parts[0], 10, 64)
				end, err2 := strconv.ParseInt(parts[1], 10, 64)
				if err1 == nil && err2 == nil && end > start+4096 {
					partialEnd := start + 4096
					w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
					w.Header().Set("Content-Length", strconv.FormatInt(end-start+1, 10))
					w.WriteHeader(http.StatusPartialContent)
					_, _ = w.Write(payload[start : partialEnd+1])
					return
				}
			}
		}
		w.Header().Set("Content-Disposition", `attachment; filename="retry.bin"`)
		http.ServeContent(w, r, "retry.bin", time.Unix(1700000000, 0), bytes.NewReader(payload))
	}))
	defer srv.Close()

	dir := t.TempDir()
	store := newMemStore(model.AppConfig{
		DefaultSaveDir:     dir,
		MaxConcurrent:      1,
		ConnectionsPerFile: 4,
	})
	mgr := NewManager(store, nil)

	item, err := mgr.Add(model.IncomingDownload{
		URL:       srv.URL + "/retry.bin",
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	done := waitForStatus(t, mgr, item.ID, model.StatusCompleted, 10*time.Second)
	got, err := os.ReadFile(done.FilePath)
	if err != nil {
		t.Fatalf("read completed file: %v", err)
	}
	if sha256.Sum256(got) != sha256.Sum256(payload) {
		t.Fatalf("downloaded file checksum mismatch after retries")
	}
	if !injected503.Load() || !injectedDrop.Load() {
		t.Fatalf("expected both transient failures to be injected")
	}
}
