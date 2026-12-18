package sys

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var invalidChars = strings.NewReplacer(
	"<", "_",
	">", "_",
	":", "_",
	"\"", "_",
	"/", "_",
	"\\", "_",
	"|", "_",
	"?", "_",
	"*", "_",
)

// SanitizeFilename cleans a filename for safe use on Windows filesystems.
func SanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	name = filepath.Base(name)
	name = invalidChars.Replace(name)
	name = strings.TrimRight(name, ". ")
	if name == "" || name == "." || name == ".." {
		return "download"
	}
	return name
}

// ResolveUniquePath returns a non-colliding file path in dir for filename,
// checking both the target file and any active ".part" file.
func ResolveUniquePath(dir, filename string) string {
	clean := SanitizeFilename(filename)
	ext := filepath.Ext(clean)
	base := strings.TrimSuffix(clean, ext)

	candidate := filepath.Join(dir, clean)
	if !pathOrPartExists(candidate) {
		return candidate
	}

	for i := 1; ; i++ {
		nextName := fmt.Sprintf("%s (%d)%s", base, i, ext)
		candidate = filepath.Join(dir, nextName)
		if !pathOrPartExists(candidate) {
			return candidate
		}
	}
}

func pathOrPartExists(path string) bool {
	if _, err := os.Stat(path); err == nil {
		return true
	}
	if _, err := os.Stat(path + ".part"); err == nil {
		return true
	}
	return false
}
