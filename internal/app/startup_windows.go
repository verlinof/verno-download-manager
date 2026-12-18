package app

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

const (
	windowsRunKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	startupValueName  = "VernoDownloadManager"
)

func setRunOnStartup(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, windowsRunKeyPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("open startup registry key: %w", err)
	}
	defer key.Close()

	if !enabled {
		if err := key.DeleteValue(startupValueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("remove startup entry: %w", err)
		}
		return nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}
	cmd := fmt.Sprintf(`"%s" --minimized`, exePath)
	if err := key.SetStringValue(startupValueName, cmd); err != nil {
		return fmt.Errorf("write startup entry: %w", err)
	}
	return nil
}

func isRunOnStartupEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, windowsRunKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()

	val, _, err := key.GetStringValue(startupValueName)
	return err == nil && val != ""
}
