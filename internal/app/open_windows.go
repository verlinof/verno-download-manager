//go:build windows

package app

import (
	"os"
	"os/exec"
	"path/filepath"
)

func openInFileManager(filePath, fallbackDir string) error {
	if filePath == "" {
		return exec.Command("explorer.exe", fallbackDir).Start()
	}
	if info, err := os.Stat(filePath); err == nil {
		if info.IsDir() {
			return exec.Command("explorer.exe", filePath).Start()
		}
		return exec.Command("explorer.exe", "/select,", filePath).Start()
	}
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); err == nil {
		return exec.Command("explorer.exe", dir).Start()
	}
	return exec.Command("explorer.exe", fallbackDir).Start()
}
