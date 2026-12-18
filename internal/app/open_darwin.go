//go:build darwin

package app

import (
	"os"
	"os/exec"
	"path/filepath"
)

func openInFileManager(filePath, fallbackDir string) error {
	if filePath == "" {
		return exec.Command("open", fallbackDir).Start()
	}
	if info, err := os.Stat(filePath); err == nil {
		if info.IsDir() {
			return exec.Command("open", filePath).Start()
		}
		return exec.Command("open", "-R", filePath).Start()
	}
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); err == nil {
		return exec.Command("open", dir).Start()
	}
	return exec.Command("open", fallbackDir).Start()
}
