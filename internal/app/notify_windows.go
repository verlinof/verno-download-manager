//go:build windows

package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"

	"git.sr.ht/~jackmordaunt/go-toast/v2"

	"verno-download-manager/internal/model"
)

const (
	toastAppID   = "Verno Download Manager"
	toastAppGUID = "{6E3E2A1B-9C4D-4F82-A5B7-2D9C8F1E4A01}"

	toastActionOpenFile   = "open-file:"
	toastActionOpenFolder = "open-folder:"
)

var (
	toastInitOnce sync.Once
	toastInitErr  error
)

func initNotifier(a *App) {
	toastInitOnce.Do(func() {
		exePath, _ := os.Executable()
		toastInitErr = toast.SetAppData(toast.AppData{
			AppID:         toastAppID,
			GUID:          toastAppGUID,
			ActivationExe: exePath,
		})
		if toastInitErr != nil {
			log.Printf("verno: failed to register toast app data: %v", toastInitErr)
		}

		toast.SetActivationCallback(func(args string, _ []toast.UserData) {
			a.handleNotificationActivation(args)
		})
	})
}

func (a *App) handleNotificationActivation(args string) {
	switch {
	case strings.HasPrefix(args, toastActionOpenFile):
		filePath := strings.TrimPrefix(args, toastActionOpenFile)
		if err := openFileWithDefaultApp(filePath, a.GetConfig().DefaultSaveDir); err != nil {
			log.Printf("verno: failed to open file %q from toast: %v", filePath, err)
		}
	case strings.HasPrefix(args, toastActionOpenFolder):
		filePath := strings.TrimPrefix(args, toastActionOpenFolder)
		if err := a.OpenFolder(filePath); err != nil {
			log.Printf("verno: failed to open folder for %q from toast: %v", filePath, err)
		}
	default:
		a.ShowWindow()
	}
}

func openFileWithDefaultApp(filePath, fallbackDir string) error {
	if filePath == "" {
		return openInFileManager("", fallbackDir)
	}
	if _, err := os.Stat(filePath); err != nil {
		return openInFileManager(filePath, fallbackDir)
	}
	return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", filePath).Start()
}

func notifyDownloadCompleted(a *App, item model.DownloadItem) {
	initNotifier(a)

	body := item.Filename
	if body == "" {
		body = "Your file has finished downloading."
	} else if item.TotalSize > 0 {
		body = fmt.Sprintf("%s (%s)", item.Filename, formatBytesShort(item.TotalSize))
	}

	n := toast.Notification{
		AppID:               toastAppID,
		Title:               "Download complete",
		Body:                body,
		ActivationType:      toast.Foreground,
		ActivationArguments: toastActionOpenFolder + item.FilePath,
		Audio:               toast.Default,
		Duration:            toast.Short,
		Actions: []toast.Action{
			{
				Type:      toast.Foreground,
				Content:   "Open file",
				Arguments: toastActionOpenFile + item.FilePath,
			},
			{
				Type:      toast.Foreground,
				Content:   "Open folder",
				Arguments: toastActionOpenFolder + item.FilePath,
			},
		},
	}

	if err := n.Push(); err != nil {
		log.Printf("verno: failed to show completion toast: %v", err)
	}
}
