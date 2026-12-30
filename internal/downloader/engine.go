package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"verno-download-manager/internal/model"
)

const (
	minMultiChunkSize = 256 * 1024
	maxConnections    = 16
	progressInterval  = 250 * time.Millisecond
	copyBufferSize    = 32 * 1024
	maxChunkRetries   = 5
	chunkRetryBase    = 400 * time.Millisecond
	chunkRetryMax     = 8 * time.Second
)

type httpStatusError struct {
	statusCode int
	chunkIndex int
}

func (e httpStatusError) Error() string {
	return fmt.Sprintf("unexpected HTTP status %d for chunk %d", e.statusCode, e.chunkIndex)
}

type diskWriteError struct {
	err error
}

func (e diskWriteError) Error() string { return e.err.Error() }
func (e diskWriteError) Unwrap() error { return e.err }

func isRetryableChunkError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var diskErr diskWriteError
	if errors.As(err, &diskErr) {
		return false
	}
	var statusErr httpStatusError
	if errors.As(err, &statusErr) {
		switch statusErr.statusCode {
		case http.StatusTooManyRequests,
			http.StatusInternalServerError,
			http.StatusBadGateway,
			http.StatusServiceUnavailable,
			http.StatusGatewayTimeout:
			return true
		default:
			return false
		}
	}
	return true
}

func chunkRetryDelay(attempt int) time.Duration {
	delay := chunkRetryBase << attempt
	if delay > chunkRetryMax {
		delay = chunkRetryMax
	}
	return delay
}

func newDownloadHTTPClient() *http.Client {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConnsPerHost:   maxConnections + 2,
	}
	return &http.Client{Transport: transport}
}

func buildChunks(totalSize int64, connections int) []model.ChunkState {
	if connections <= 0 {
		connections = 1
	}
	if connections > maxConnections {
		connections = maxConnections
	}
	if totalSize < minMultiChunkSize {
		connections = 1
	}

	chunks := make([]model.ChunkState, connections)
	chunkSize := totalSize / int64(connections)
	for i := 0; i < connections; i++ {
		start := int64(i) * chunkSize
		end := start + chunkSize - 1
		if i == connections-1 {
			end = totalSize - 1
		}
		chunks[i] = model.ChunkState{
			Index: i,
			Start: start,
			End:   end,
		}
	}
	return chunks
}

func cloneDownloadItem(item model.DownloadItem) model.DownloadItem {
	if len(item.Chunks) > 0 {
		chunks := make([]model.ChunkState, len(item.Chunks))
		copy(chunks, item.Chunks)
		item.Chunks = chunks
	}
	return item
}

// runDownload executes a single download (multi-chunk if supported, otherwise single-stream)
// until completion, cancellation (pause), or error.
func runDownload(
	ctx context.Context,
	client *http.Client,
	item model.DownloadItem,
	onProgress func(model.DownloadItem),
) model.DownloadItem {
	item = cloneDownloadItem(item)
	item.Status = model.StatusDownloading
	item.Error = ""
	item.Speed = 0
	item.UpdatedAt = time.Now()

	if err := os.MkdirAll(filepath.Dir(item.FilePath), 0o755); err != nil {
		item.Status = model.StatusError
		item.Error = err.Error()
		item.UpdatedAt = time.Now()
		return item
	}

	if item.AcceptRanges && item.TotalSize > 0 {
		return runRangeDownload(ctx, client, item, onProgress)
	}
	return runStreamDownload(ctx, client, item, onProgress)
}

func runRangeDownload(
	ctx context.Context,
	client *http.Client,
	item model.DownloadItem,
	onProgress func(model.DownloadItem),
) model.DownloadItem {
	if len(item.Chunks) == 0 {
		item.Chunks = buildChunks(item.TotalSize, item.Connections)
	}

	partPath := item.FilePath + ".part"
	f, err := os.OpenFile(partPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		item.Status = model.StatusError
		item.Error = err.Error()
		item.UpdatedAt = time.Now()
		return item
	}

	allZero := true
	var initialDownloaded int64
	chunkCounters := make([]int64, len(item.Chunks))
	for i, c := range item.Chunks {
		chunkCounters[i] = c.Downloaded
		initialDownloaded += c.Downloaded
		if c.Downloaded > 0 {
			allZero = false
		}
	}
	if allZero {
		if err := f.Truncate(item.TotalSize); err != nil {
			_ = f.Close()
			item.Status = model.StatusError
			item.Error = err.Error()
			item.UpdatedAt = time.Now()
			return item
		}
	}

	var totalDownloaded int64
	atomic.StoreInt64(&totalDownloaded, initialDownloaded)

	chunkCtx, cancelChunks := context.WithCancel(ctx)
	defer cancelChunks()

	var (
		errOnce  sync.Once
		firstErr error
	)
	setErr := func(e error) {
		if e == nil {
			return
		}
		errOnce.Do(func() {
			firstErr = e
			cancelChunks()
		})
	}

	stopProgress := startProgressTicker(chunkCtx, item, chunkCounters, &totalDownloaded, onProgress)

	targetURL := item.FinalURL
	if targetURL == "" {
		targetURL = item.URL
	}

	var wg sync.WaitGroup
	for i := range item.Chunks {
		c := item.Chunks[i]
		chunkLen := c.End - c.Start + 1
		if c.Downloaded >= chunkLen {
			continue
		}

		wg.Add(1)
		go func(idx int, chunk model.ChunkState) {
			defer wg.Done()
			err := downloadChunk(chunkCtx, client, targetURL, item.Headers, f, chunk, &chunkCounters[idx], &totalDownloaded)
			if err != nil && !errors.Is(err, context.Canceled) && ctx.Err() == nil {
				setErr(err)
			}
		}(i, c)
	}

	wg.Wait()
	stopProgress()

	// Sync atomic counters back into item.Chunks.
	var sumDownloaded int64
	for i := range item.Chunks {
		dl := atomic.LoadInt64(&chunkCounters[i])
		item.Chunks[i].Downloaded = dl
		sumDownloaded += dl
	}
	item.Downloaded = sumDownloaded
	item.Speed = 0
	item.UpdatedAt = time.Now()

	if closeErr := f.Close(); closeErr != nil && firstErr == nil && ctx.Err() == nil {
		firstErr = closeErr
	}

	if ctx.Err() != nil {
		item.Status = model.StatusPaused
		return item
	}

	if firstErr != nil {
		item.Status = model.StatusError
		item.Error = firstErr.Error()
		return item
	}

	// Verify all chunks are complete.
	for _, c := range item.Chunks {
		expected := c.End - c.Start + 1
		if c.Downloaded != expected {
			item.Status = model.StatusError
			item.Error = fmt.Sprintf("chunk %d incomplete: got %d, want %d", c.Index, c.Downloaded, expected)
			return item
		}
	}

	if err := os.Rename(partPath, item.FilePath); err != nil {
		item.Status = model.StatusError
		item.Error = err.Error()
		return item
	}

	item.Status = model.StatusCompleted
	item.Error = ""
	return item
}

func downloadChunk(
	ctx context.Context,
	client *http.Client,
	targetURL string,
	headers model.RequestHeaders,
	f *os.File,
	chunk model.ChunkState,
	chunkCounter *int64,
	totalCounter *int64,
) error {
	retries := 0
	for {
		before := atomic.LoadInt64(chunkCounter)
		err := downloadChunkOnce(ctx, client, targetURL, headers, f, chunk, chunkCounter, totalCounter)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil || !isRetryableChunkError(err) {
			return err
		}

		// Reset retry budget if this attempt downloaded additional bytes before dropping.
		if atomic.LoadInt64(chunkCounter) > before {
			retries = 0
		}
		if retries >= maxChunkRetries {
			return err
		}

		delay := chunkRetryDelay(retries)
		retries++
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func downloadChunkOnce(
	ctx context.Context,
	client *http.Client,
	targetURL string,
	headers model.RequestHeaders,
	f *os.File,
	chunk model.ChunkState,
	chunkCounter *int64,
	totalCounter *int64,
) error {
	startOffset := chunk.Start + atomic.LoadInt64(chunkCounter)
	if startOffset > chunk.End {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return err
	}
	applyRequestHeaders(req, headers)
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", startOffset, chunk.End))

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent && !(resp.StatusCode == http.StatusOK && startOffset == 0) {
		return httpStatusError{statusCode: resp.StatusCode, chunkIndex: chunk.Index}
	}

	buf := make([]byte, copyBufferSize)
	writePos := startOffset
	remaining := chunk.End - startOffset + 1

	for remaining > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		toRead := len(buf)
		if int64(toRead) > remaining {
			toRead = int(remaining)
		}

		n, readErr := resp.Body.Read(buf[:toRead])
		if n > 0 {
			if _, writeErr := f.WriteAt(buf[:n], writePos); writeErr != nil {
				return diskWriteError{err: writeErr}
			}
			writePos += int64(n)
			remaining -= int64(n)
			atomic.AddInt64(chunkCounter, int64(n))
			atomic.AddInt64(totalCounter, int64(n))
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return readErr
		}
	}

	if remaining > 0 {
		return fmt.Errorf("unexpected EOF in chunk %d: %d bytes remaining", chunk.Index, remaining)
	}
	return nil
}

func runStreamDownload(
	ctx context.Context,
	client *http.Client,
	item model.DownloadItem,
	onProgress func(model.DownloadItem),
) model.DownloadItem {
	item.Chunks = nil
	item.Downloaded = 0

	partPath := item.FilePath + ".part"
	f, err := os.OpenFile(partPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	if err != nil {
		item.Status = model.StatusError
		item.Error = err.Error()
		item.UpdatedAt = time.Now()
		return item
	}

	targetURL := item.FinalURL
	if targetURL == "" {
		targetURL = item.URL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		_ = f.Close()
		item.Status = model.StatusError
		item.Error = err.Error()
		item.UpdatedAt = time.Now()
		return item
	}
	applyRequestHeaders(req, item.Headers)

	resp, err := client.Do(req)
	if err != nil {
		_ = f.Close()
		if ctx.Err() != nil {
			item.Status = model.StatusPaused
		} else {
			item.Status = model.StatusError
			item.Error = err.Error()
		}
		item.UpdatedAt = time.Now()
		return item
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_ = f.Close()
		item.Status = model.StatusError
		item.Error = fmt.Sprintf("unexpected HTTP status %d", resp.StatusCode)
		item.UpdatedAt = time.Now()
		return item
	}

	if item.TotalSize <= 0 && resp.ContentLength > 0 {
		item.TotalSize = resp.ContentLength
	}

	var totalDownloaded int64
	stopProgress := startProgressTicker(ctx, item, nil, &totalDownloaded, onProgress)

	buf := make([]byte, copyBufferSize)
	var writeErr error
	var readErr error
	var writePos int64

	for {
		if ctx.Err() != nil {
			break
		}
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := f.WriteAt(buf[:n], writePos); wErr != nil {
				writeErr = wErr
				break
			}
			writePos += int64(n)
			atomic.AddInt64(&totalDownloaded, int64(n))
		}
		if rErr != nil {
			if !errors.Is(rErr, io.EOF) {
				readErr = rErr
			}
			break
		}
	}

	stopProgress()

	dl := atomic.LoadInt64(&totalDownloaded)
	item.Downloaded = dl
	item.Speed = 0
	item.UpdatedAt = time.Now()

	closeErr := f.Close()

	if ctx.Err() != nil {
		item.Status = model.StatusPaused
		return item
	}
	if writeErr != nil {
		item.Status = model.StatusError
		item.Error = writeErr.Error()
		return item
	}
	if readErr != nil {
		item.Status = model.StatusError
		item.Error = readErr.Error()
		return item
	}
	if closeErr != nil {
		item.Status = model.StatusError
		item.Error = closeErr.Error()
		return item
	}

	if item.TotalSize <= 0 {
		item.TotalSize = dl
	}

	if err := os.Rename(partPath, item.FilePath); err != nil {
		item.Status = model.StatusError
		item.Error = err.Error()
		return item
	}

	item.Status = model.StatusCompleted
	item.Error = ""
	return item
}

func startProgressTicker(
	ctx context.Context,
	base model.DownloadItem,
	chunkCounters []int64,
	totalDownloaded *int64,
	onProgress func(model.DownloadItem),
) func() {
	if onProgress == nil {
		return func() {}
	}

	done := make(chan struct{})
	stopCh := make(chan struct{})
	var once sync.Once

	go func() {
		defer close(done)
		ticker := time.NewTicker(progressInterval)
		defer ticker.Stop()

		lastBytes := atomic.LoadInt64(totalDownloaded)
		lastTime := time.Now()

		for {
			select {
			case <-stopCh:
				return
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				currBytes := atomic.LoadInt64(totalDownloaded)
				elapsed := now.Sub(lastTime).Seconds()
				var speed int64
				if elapsed > 0 && currBytes >= lastBytes {
					speed = int64(float64(currBytes-lastBytes) / elapsed)
				}
				lastBytes = currBytes
				lastTime = now

				snap := cloneDownloadItem(base)
				snap.Status = model.StatusDownloading
				snap.Downloaded = currBytes
				snap.Speed = speed
				snap.UpdatedAt = now
				for i := range chunkCounters {
					if i < len(snap.Chunks) {
						snap.Chunks[i].Downloaded = atomic.LoadInt64(&chunkCounters[i])
					}
				}
				onProgress(snap)
			}
		}
	}()

	return func() {
		once.Do(func() {
			close(stopCh)
			<-done
		})
	}
}
