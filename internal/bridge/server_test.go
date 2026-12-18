package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"verno-download-manager/internal/model"
)

type mockDownloadService struct {
	probeFn    func(ctx context.Context, rawURL string, headers model.RequestHeaders) (model.ProbeResult, error)
	incomingFn func(req model.IncomingDownload) (model.DownloadItem, error)
}

func (m *mockDownloadService) ProbeURL(ctx context.Context, rawURL string, headers model.RequestHeaders) (model.ProbeResult, error) {
	if m.probeFn != nil {
		return m.probeFn(ctx, rawURL, headers)
	}
	return model.ProbeResult{}, nil
}

func (m *mockDownloadService) HandleIncoming(req model.IncomingDownload) (model.DownloadItem, error) {
	if m.incomingFn != nil {
		return m.incomingFn(req)
	}
	return model.DownloadItem{}, nil
}

func TestHealthEndpoint(t *testing.T) {
	srv := NewServer(0, &mockDownloadService{})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["status"] != "ok" || body["app"] != "verno" {
		t.Fatalf("unexpected health body: %+v", body)
	}
}

func TestCORSPreflight(t *testing.T) {
	srv := NewServer(0, &mockDownloadService{})
	req := httptest.NewRequest(http.MethodOptions, "/download", nil)
	req.Header.Set("Origin", "chrome-extension://test-id")
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "chrome-extension://test-id" {
		t.Fatalf("expected Access-Control-Allow-Origin chrome-extension://test-id, got %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "GET, POST, OPTIONS" {
		t.Fatalf("expected Access-Control-Allow-Methods 'GET, POST, OPTIONS', got %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type" {
		t.Fatalf("expected Access-Control-Allow-Headers 'Content-Type', got %q", got)
	}
}

func TestProbeEndpoint(t *testing.T) {
	var gotURL string
	var gotHeaders model.RequestHeaders

	svc := &mockDownloadService{
		probeFn: func(ctx context.Context, rawURL string, headers model.RequestHeaders) (model.ProbeResult, error) {
			gotURL = rawURL
			gotHeaders = headers
			return model.ProbeResult{
				URL:          rawURL,
				FinalURL:     rawURL,
				Filename:     "archive.zip",
				TotalSize:    1024,
				AcceptRanges: true,
				ContentType:  "application/zip",
			}, nil
		},
	}

	srv := NewServer(0, svc)

	payload := `{"url":"https://example.com/archive.zip","referer":"https://example.com","cookie":"sid=123","userAgent":"TestAgent/1.0"}`
	req := httptest.NewRequest(http.MethodPost, "/probe", bytes.NewBufferString(payload))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if gotURL != "https://example.com/archive.zip" {
		t.Fatalf("unexpected probed URL: %q", gotURL)
	}
	if gotHeaders.Referer != "https://example.com" || gotHeaders.Cookie != "sid=123" || gotHeaders.UserAgent != "TestAgent/1.0" {
		t.Fatalf("unexpected headers passed to ProbeURL: %+v", gotHeaders)
	}

	var res model.ProbeResult
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if res.Filename != "archive.zip" || res.TotalSize != 1024 || !res.AcceptRanges {
		t.Fatalf("unexpected probe result: %+v", res)
	}
}

func TestProbeEndpointInvalidURL(t *testing.T) {
	srv := NewServer(0, &mockDownloadService{})
	req := httptest.NewRequest(http.MethodPost, "/probe", bytes.NewBufferString(`{"url":"ftp://example.com/a.zip"}`))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestDownloadEndpoint(t *testing.T) {
	t.Run("valid direct download returns 201 and DownloadItem", func(t *testing.T) {
		svc := &mockDownloadService{
			incomingFn: func(req model.IncomingDownload) (model.DownloadItem, error) {
				return model.DownloadItem{
					ID:       "dl-1",
					URL:      req.URL,
					Filename: "file.bin",
					Status:   model.StatusQueued,
				}, nil
			},
		}
		srv := NewServer(0, svc)

		payload := `{"url":"https://example.com/file.bin","autoStart":true,"fromBrowser":false}`
		req := httptest.NewRequest(http.MethodPost, "/download", bytes.NewBufferString(payload))
		rec := httptest.NewRecorder()

		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
		}

		var item model.DownloadItem
		if err := json.NewDecoder(rec.Body).Decode(&item); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if item.ID != "dl-1" || item.URL != "https://example.com/file.bin" {
			t.Fatalf("unexpected download item: %+v", item)
		}
	})

	t.Run("fromBrowser download returns 200 pending_confirmation", func(t *testing.T) {
		called := false
		svc := &mockDownloadService{
			incomingFn: func(req model.IncomingDownload) (model.DownloadItem, error) {
				called = true
				return model.DownloadItem{ID: "dl-2"}, nil
			},
		}
		srv := NewServer(0, svc)

		payload := `{"url":"https://example.com/file.bin","fromBrowser":true}`
		req := httptest.NewRequest(http.MethodPost, "/download", bytes.NewBufferString(payload))
		rec := httptest.NewRecorder()

		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
		}
		if !called {
			t.Fatalf("expected HandleIncoming to be called")
		}

		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if body["status"] != "pending_confirmation" {
			t.Fatalf("expected pending_confirmation status, got %+v", body)
		}
	})

	t.Run("invalid URL returns 400", func(t *testing.T) {
		svc := &mockDownloadService{
			incomingFn: func(req model.IncomingDownload) (model.DownloadItem, error) {
				return model.DownloadItem{}, errors.New("should not be called")
			},
		}
		srv := NewServer(0, svc)

		invalidPayloads := []string{
			`{"url":""}`,
			`{"url":"not-a-url"}`,
			`{"url":"ftp://example.com/file.bin"}`,
			`{"url":"javascript:alert(1)"}`,
			`{"url":"https://"}`,
		}

		for _, payload := range invalidPayloads {
			req := httptest.NewRequest(http.MethodPost, "/download", bytes.NewBufferString(payload))
			rec := httptest.NewRecorder()

			srv.Handler().ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("payload %s: expected status 400, got %d", payload, rec.Code)
			}
		}
	})
}

func TestBypassEndpointAndTTL(t *testing.T) {
	currentTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	srv := NewServer(0, &mockDownloadService{})
	srv.now = func() time.Time { return currentTime }

	targetURL := "https://example.com/bypass.zip"
	postReq := httptest.NewRequest(http.MethodPost, "/bypass", bytes.NewBufferString(`{"url":"`+targetURL+`"}`))
	postRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(postRec, postReq)

	if postRec.Code != http.StatusOK {
		t.Fatalf("POST /bypass expected 200, got %d: %s", postRec.Code, postRec.Body.String())
	}

	checkBypass := func(expected bool) {
		t.Helper()
		getReq := httptest.NewRequest(http.MethodGet, "/bypass?url="+url.QueryEscape(targetURL), nil)
		getRec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(getRec, getReq)

		if getRec.Code != http.StatusOK {
			t.Fatalf("GET /bypass expected 200, got %d: %s", getRec.Code, getRec.Body.String())
		}
		var res map[string]bool
		if err := json.NewDecoder(getRec.Body).Decode(&res); err != nil {
			t.Fatalf("failed to decode GET /bypass response: %v", err)
		}
		if res["bypass"] != expected {
			t.Fatalf("expected bypass=%v at %v, got %v", expected, currentTime, res["bypass"])
		}
	}

	// Active before 15s TTL expires.
	currentTime = currentTime.Add(10 * time.Second)
	checkBypass(true)

	// Expired at/after 15s TTL and cleaned from map.
	currentTime = currentTime.Add(5 * time.Second)
	checkBypass(false)

	srv.mu.Lock()
	remaining := len(srv.bypass)
	srv.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("expected expired bypass entry to be cleaned, got %d entries", remaining)
	}
}

func TestCORSBlocksWebOriginsAllowsExtensions(t *testing.T) {
	srv := NewServer(0, &mockDownloadService{})

	// Arbitrary website origin must be rejected
	reqWeb := httptest.NewRequest(http.MethodPost, "/download", nil)
	reqWeb.Header.Set("Origin", "https://evil.example.com")
	recWeb := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recWeb, reqWeb)
	if recWeb.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for web origin, got %d", recWeb.Code)
	}

	// Browser extension origin must be allowed
	reqExt := httptest.NewRequest(http.MethodOptions, "/download", nil)
	reqExt.Header.Set("Origin", "chrome-extension://abcdefghijklmnop")
	recExt := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recExt, reqExt)
	if recExt.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for extension preflight, got %d", recExt.Code)
	}
	if got := recExt.Header().Get("Access-Control-Allow-Origin"); got != "chrome-extension://abcdefghijklmnop" {
		t.Fatalf("unexpected Access-Control-Allow-Origin: %q", got)
	}
}
