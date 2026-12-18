//go:build !windows && !darwin

package app

import (
	"os"
	"os/exec"
	"path/filepath"
)

func openInFileManager(filePath, fallbackDir string) error {
	target := fallbackDir
	if filePath != "" {
		if info, err := os.Stat(filePath); err == nil {
			if info.IsDir() {
				target = filePath
			} else {
				target = filepath.Dir(filePath)
			}
		} else if _, err := os.Stat(filepath.Dir(filePath)); err == nil {
			target = filepath.Dir(filePath)
		}
	}
	return exec.Command("xdg-open", target).Start()
}
