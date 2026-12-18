package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"verno-download-manager/internal/model"
)

const (
	DefaultPort = 19876
	bypassTTL   = 15 * time.Second
)

// DownloadService defines the download operations required by the HTTP bridge.
type DownloadService interface {
	ProbeURL(ctx context.Context, rawURL string, headers model.RequestHeaders) (model.ProbeResult, error)
	HandleIncoming(req model.IncomingDownload) (model.DownloadItem, error)
}

// Server is the local HTTP bridge server for browser extension and CLI integration.
type Server struct {
	addr       string
	svc        DownloadService
	httpServer *http.Server

	mu     sync.Mutex
	bypass map[string]time.Time
	now    func() time.Time
}

// NewServer creates a new bridge Server bound to 127.0.0.1:<port>.
// If port <= 0, DefaultPort (19876) is used.
func NewServer(port int, svc DownloadService) *Server {
	if port <= 0 {
		port = DefaultPort
	}

	s := &Server{
		addr:   fmt.Sprintf("127.0.0.1:%d", port),
		svc:    svc,
		bypass: make(map[string]time.Time),
		now:    time.Now,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/probe", s.handleProbe)
	mux.HandleFunc("/download", s.handleDownload)
	mux.HandleFunc("/bypass", s.handleBypass)

	s.httpServer = &http.Server{
		Addr:              s.addr,
		Handler:           withCORS(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	return s
}

// Handler returns the root HTTP handler with CORS middleware applied.
func (s *Server) Handler() http.Handler {
	return s.httpServer.Handler
}

// Start binds the TCP listener and begins serving HTTP requests in a background goroutine.
// It returns immediately with an error if the address cannot be bound.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	go func() {
		if err := s.httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// Server stopped unexpectedly; nothing else to propagate after Start returns.
			_ = err
		}
	}()

	return nil
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func isAllowedOrigin(origin string) bool {
	return strings.HasPrefix(origin, "chrome-extension://") ||
		strings.HasPrefix(origin, "moz-extension://") ||
		strings.HasPrefix(origin, "extension://")
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !isAllowedOrigin(origin) {
				writeError(w, http.StatusForbidden, "origin not allowed")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"app":    "verno",
	})
}

type probeRequest struct {
	URL       string `json:"url"`
	Referer   string `json:"referer"`
	Cookie    string `json:"cookie"`
	UserAgent string `json:"userAgent"`
}

func (s *Server) handleProbe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req probeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if !isValidHTTPURL(req.URL) {
		writeError(w, http.StatusBadRequest, "invalid http/https url")
		return
	}

	if s.svc == nil {
		writeError(w, http.StatusServiceUnavailable, "download service unavailable")
		return
	}

	res, err := s.svc.ProbeURL(r.Context(), req.URL, model.RequestHeaders{
		Referer:   req.Referer,
		Cookie:    req.Cookie,
		UserAgent: req.UserAgent,
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req model.IncomingDownload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if !isValidHTTPURL(req.URL) {
		writeError(w, http.StatusBadRequest, "invalid http/https url")
		return
	}

	if s.svc == nil {
		writeError(w, http.StatusServiceUnavailable, "download service unavailable")
		return
	}

	item, err := s.svc.HandleIncoming(req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if req.FromBrowser {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "pending_confirmation",
		})
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

type bypassRequest struct {
	URL string `json:"url"`
}

// AddBypass registers a temporary bypass for the given URL so the browser extension
// will not re-intercept it.
func (s *Server) AddBypass(rawURL string) {
	if rawURL == "" {
		return
	}
	now := s.now()
	s.mu.Lock()
	s.cleanExpiredLocked(now)
	s.bypass[rawURL] = now.Add(bypassTTL)
	s.mu.Unlock()
}

func (s *Server) handleBypass(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req bypassRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if req.URL == "" {
			writeError(w, http.StatusBadRequest, "url is required")
			return
		}

		s.AddBypass(req.URL)

		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	case http.MethodGet:
		rawURL := r.URL.Query().Get("url")
		if rawURL == "" {
			writeError(w, http.StatusBadRequest, "url query parameter is required")
			return
		}

		now := s.now()
		s.mu.Lock()
		s.cleanExpiredLocked(now)
		exp, ok := s.bypass[rawURL]
		active := ok && exp.After(now)
		s.mu.Unlock()

		writeJSON(w, http.StatusOK, map[string]bool{"bypass": active})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) cleanExpiredLocked(now time.Time) {
	for k, exp := range s.bypass {
		if !exp.After(now) {
			delete(s.bypass, k)
		}
	}
}

func isValidHTTPURL(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
