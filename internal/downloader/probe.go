package downloader

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"verno-download-manager/internal/model"
	"verno-download-manager/internal/sys"
)

const defaultProbeTimeout = 30 * time.Second

// Probe inspects a remote URL using HEAD (falling back to a 1-byte Range GET)
// to discover final redirect URL, filename, total size, and range support.
func Probe(ctx context.Context, rawURL string, headers model.RequestHeaders) (model.ProbeResult, error) {
	if strings.TrimSpace(rawURL) == "" {
		return model.ProbeResult{}, fmt.Errorf("empty URL")
	}

	if IsMediaURL(rawURL) {
		return ProbeMedia(ctx, rawURL, headers)
	}

	client := &http.Client{
		Timeout: defaultProbeTimeout,
	}

	resp, err := doProbeRequest(ctx, client, http.MethodHead, rawURL, headers, false)
	if err != nil || shouldFallbackToRangeGet(resp) {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		resp, err = doProbeRequest(ctx, client, http.MethodGet, rawURL, headers, true)
		if err != nil {
			return model.ProbeResult{}, err
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return model.ProbeResult{}, fmt.Errorf("probe failed with HTTP %d %s", resp.StatusCode, resp.Status)
	}

	finalURL := rawURL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}

	acceptRanges := strings.EqualFold(resp.Header.Get("Accept-Ranges"), "bytes")
	totalSize := int64(0)

	if cr := resp.Header.Get("Content-Range"); cr != "" {
		if resp.StatusCode == http.StatusPartialContent {
			acceptRanges = true
		}
		if parsed, ok := parseContentRangeTotal(cr); ok {
			totalSize = parsed
		}
	}

	if totalSize <= 0 && resp.StatusCode != http.StatusPartialContent && resp.ContentLength > 0 {
		totalSize = resp.ContentLength
	}

	filename := extractFilename(resp.Header.Get("Content-Disposition"), finalURL)

	return model.ProbeResult{
		URL:          rawURL,
		FinalURL:     finalURL,
		Filename:     filename,
		TotalSize:    totalSize,
		AcceptRanges: acceptRanges,
		ContentType:  resp.Header.Get("Content-Type"),
	}, nil
}

func doProbeRequest(
	ctx context.Context,
	client *http.Client,
	method string,
	rawURL string,
	headers model.RequestHeaders,
	withRange bool,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return nil, err
	}
	applyRequestHeaders(req, headers)
	if withRange {
		req.Header.Set("Range", "bytes=0-0")
	}
	return client.Do(req)
}

func shouldFallbackToRangeGet(resp *http.Response) bool {
	if resp == nil {
		return true
	}
	switch resp.StatusCode {
	case http.StatusMethodNotAllowed, http.StatusForbidden, http.StatusNotImplemented:
		return true
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return true
	}
	if resp.ContentLength <= 0 {
		return true
	}
	return false
}

func applyRequestHeaders(req *http.Request, h model.RequestHeaders) {
	if h.Referer != "" {
		req.Header.Set("Referer", h.Referer)
	}
	if h.Cookie != "" {
		req.Header.Set("Cookie", h.Cookie)
	}
	if h.UserAgent != "" {
		req.Header.Set("User-Agent", h.UserAgent)
	}
}

func parseContentRangeTotal(header string) (int64, bool) {
	// Format: "bytes 0-0/12345" or "bytes 0-0/*"
	idx := strings.LastIndex(header, "/")
	if idx < 0 || idx == len(header)-1 {
		return 0, false
	}
	totalPart := strings.TrimSpace(header[idx+1:])
	if totalPart == "*" {
		return 0, false
	}
	total, err := strconv.ParseInt(totalPart, 10, 64)
	if err != nil || total < 0 {
		return 0, false
	}
	return total, true
}

func extractFilename(contentDisposition, rawURL string) string {
	if contentDisposition != "" {
		if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
			if name := strings.TrimSpace(params["filename"]); name != "" {
				return sys.SanitizeFilename(name)
			}
		}
		// Fallback for malformed Content-Disposition headers without a media type.
		if _, params, err := mime.ParseMediaType("attachment; " + contentDisposition); err == nil {
			if name := strings.TrimSpace(params["filename"]); name != "" {
				return sys.SanitizeFilename(name)
			}
		}
	}

	if parsed, err := url.Parse(rawURL); err == nil {
		base := path.Base(parsed.Path)
		if base != "" && base != "/" && base != "." {
			if unescaped, err := url.PathUnescape(base); err == nil {
				base = unescaped
			}
			return sys.SanitizeFilename(base)
		}
	}

	return sys.SanitizeFilename("")
}

// drainAndClose discards any remaining body bytes up to a small limit and closes the body.
func drainAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.CopyN(io.Discard, body, 4096)
	_ = body.Close()
}
