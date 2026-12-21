//go:build darwin

package app

import (
	"fmt"
	"log"
	"os/exec"
	"strings"

	"verno-download-manager/internal/model"
)

func initNotifier(_ *App) {}

func notifyDownloadCompleted(_ *App, item model.DownloadItem) {
	body := item.Filename
	if body == "" {
		body = "Your file has finished downloading."
	} else if item.TotalSize > 0 {
		body = fmt.Sprintf("%s (%s)", item.Filename, formatBytesShort(item.TotalSize))
	}

	escaped := strings.ReplaceAll(body, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	script := fmt.Sprintf(`display notification "%s" with title "Download complete" subtitle "Verno Download Manager"`, escaped)
	if err := exec.Command("osascript", "-e", script).Start(); err != nil {
		log.Printf("verno: failed to show macOS notification: %v", err)
	}
}
