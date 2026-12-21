package app

import "testing"

func TestFormatBytesShort(t *testing.T) {
	tests := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{-1, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024 * 5, "5.0 MB"},
		{1024 * 1024 * 1024 * 2, "2.0 GB"},
	}
	for _, tc := range tests {
		if got := formatBytesShort(tc.in); got != tc.want {
			t.Errorf("formatBytesShort(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
