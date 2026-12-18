//go:build !windows && !darwin

package app

func setRunOnStartup(enabled bool) error { return nil }
func isRunOnStartupEnabled() bool      { return false }
