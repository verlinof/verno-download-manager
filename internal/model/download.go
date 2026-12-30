package model

import "time"

type Status string

const (
	StatusQueued      Status = "queued"
	StatusDownloading Status = "downloading"
	StatusPaused      Status = "paused"
	StatusCompleted   Status = "completed"
	StatusError       Status = "error"
)

type ChunkState struct {
	Index      int   `json:"index"`
	Start      int64 `json:"start"`
	End        int64 `json:"end"`
	Downloaded int64 `json:"downloaded"`
}

type RequestHeaders struct {
	Referer   string `json:"referer,omitempty"`
	Cookie    string `json:"cookie,omitempty"`
	UserAgent string `json:"userAgent,omitempty"`
}

type MediaFormat struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Ext         string `json:"ext"`
	Resolution  string `json:"resolution,omitempty"`
	Size        int64  `json:"size,omitempty"`
	IsAudioOnly bool   `json:"isAudioOnly,omitempty"`
}

type ProbeResult struct {
	URL          string        `json:"url"`
	FinalURL     string        `json:"finalUrl"`
	Filename     string        `json:"filename"`
	TotalSize    int64         `json:"totalSize"`
	AcceptRanges bool          `json:"acceptRanges"`
	ContentType  string        `json:"contentType"`
	IsMedia      bool          `json:"isMedia,omitempty"`
	Extractor    string        `json:"extractor,omitempty"`
	Formats      []MediaFormat `json:"formats,omitempty"`
}

type DownloadItem struct {
	ID           string         `json:"id"`
	URL          string         `json:"url"`
	FinalURL     string         `json:"finalUrl,omitempty"`
	Filename     string         `json:"filename"`
	SaveDir      string         `json:"saveDir"`
	FilePath     string         `json:"filePath"`
	TotalSize    int64          `json:"totalSize"`
	Downloaded   int64          `json:"downloaded"`
	Speed        int64          `json:"speed"`
	Status       Status         `json:"status"`
	Error        string         `json:"error,omitempty"`
	AcceptRanges bool           `json:"acceptRanges"`
	Connections  int            `json:"connections"`
	IsMedia      bool           `json:"isMedia,omitempty"`
	FormatID     string         `json:"formatId,omitempty"`
	FormatLabel  string         `json:"formatLabel,omitempty"`
	Headers      RequestHeaders `json:"headers,omitempty"`
	Chunks       []ChunkState   `json:"chunks,omitempty"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
}

type AppConfig struct {
	DefaultSaveDir     string `json:"defaultSaveDir"`
	MaxConcurrent      int    `json:"maxConcurrent"`
	ConnectionsPerFile int    `json:"connectionsPerFile"`
	BridgePort         int    `json:"bridgePort"`
	MinimizeToTray     bool   `json:"minimizeToTray"`
	RunOnStartup       bool   `json:"runOnStartup"`
}

type IncomingDownload struct {
	URL         string `json:"url"`
	Filename    string `json:"filename,omitempty"`
	SaveDir     string `json:"saveDir,omitempty"`
	Referer     string `json:"referer,omitempty"`
	Cookie      string `json:"cookie,omitempty"`
	UserAgent   string `json:"userAgent,omitempty"`
	AutoStart   bool   `json:"autoStart"`
	FromBrowser bool   `json:"fromBrowser"`
	IsMedia     bool   `json:"isMedia,omitempty"`
	FormatID    string `json:"formatId,omitempty"`
	FormatLabel string `json:"formatLabel,omitempty"`
}
