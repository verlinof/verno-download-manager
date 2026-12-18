package sys

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSanitizeFilename(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`hello:world?.zip`, `hello_world_.zip`},
		{`   `, `download`},
		{`...`, `download`},
		{`report<2026>.pdf `, `report_2026_.pdf`},
	}

	for _, tc := range cases {
		if got := SanitizeFilename(tc.in); got != tc.want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestResolveUniquePath(t *testing.T) {
	dir := t.TempDir()

	first := ResolveUniquePath(dir, "archive.zip")
	if filepath.Base(first) != "archive.zip" {
		t.Fatalf("got %q, want archive.zip", filepath.Base(first))
	}

	if err := os.WriteFile(first, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}

	second := ResolveUniquePath(dir, "archive.zip")
	if filepath.Base(second) != "archive (1).zip" {
		t.Fatalf("got %q, want archive (1).zip", filepath.Base(second))
	}

	if err := os.WriteFile(second+".part", []byte("partial"), 0o644); err != nil {
		t.Fatal(err)
	}

	third := ResolveUniquePath(dir, "archive.zip")
	if filepath.Base(third) != "archive (2).zip" {
		t.Fatalf("got %q, want archive (2).zip", filepath.Base(third))
	}
}
