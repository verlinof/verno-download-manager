package downloader

import "testing"

func TestIsMediaURL(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", true},
		{"https://m.youtube.com/watch?v=abc123", true},
		{"https://youtube.com/shorts/xyz789", true},
		{"https://youtu.be/dQw4w9WgXcQ", true},
		{"https://music.youtube.com/watch?v=abc", true},
		{"https://www.youtube.com/", false},
		{"https://example.com/video.mp4", false},
		{"ftp://youtube.com/watch?v=123", false},
	}

	for _, tc := range tests {
		if got := IsMediaURL(tc.url); got != tc.want {
			t.Errorf("IsMediaURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestBuildMediaFormats(t *testing.T) {
	raw := []ytdlpFormat{
		{FormatID: "140", Ext: "m4a", VCodec: "none", ACodec: "mp4a.40.2", Filesize: 3_000_000},
		{FormatID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1", ACodec: "none", Filesize: 50_000_000},
		{FormatID: "136", Ext: "mp4", Height: 720, VCodec: "avc1", ACodec: "none", Filesize: 25_000_000},
		{FormatID: "22", Ext: "mp4", Height: 720, VCodec: "avc1", ACodec: "mp4a", Filesize: 20_000_000},
	}

	formats := buildMediaFormats(raw)
	if len(formats) != 3 {
		t.Fatalf("expected 3 formats (1080p, 720p, audio_mp3), got %d: %+v", len(formats), formats)
	}
	if formats[0].Resolution != "1080p" || formats[0].Size != 53_000_000 {
		t.Errorf("unexpected first format: %+v", formats[0])
	}
	if formats[1].Resolution != "720p" {
		t.Errorf("unexpected second format: %+v", formats[1])
	}
	if !formats[2].IsAudioOnly || formats[2].ID != audioMP3FormatID {
		t.Errorf("unexpected last format: %+v", formats[2])
	}
}

func TestParseYTDLPProgress(t *testing.T) {
	p, ok := parseYTDLPProgress("[download]  42.5% of   10.00MiB at    2.50MiB/s ETA 00:03")
	if !ok {
		t.Fatal("expected progress line to parse")
	}
	if p.Percent != 42.5 {
		t.Errorf("percent = %v, want 42.5", p.Percent)
	}
	if p.Total != 10*1024*1024 {
		t.Errorf("total = %d, want %d", p.Total, 10*1024*1024)
	}
	if p.Speed != int64(2.5*1024*1024) {
		t.Errorf("speed = %d, want %d", p.Speed, int64(2.5*1024*1024))
	}

	done, ok := parseYTDLPProgress("[download] video.mp4 has already been downloaded")
	if !ok || !done.Done || done.Percent != 100 {
		t.Errorf("unexpected already-downloaded parse: %+v, ok=%v", done, ok)
	}
}
