//go:build !windows && !darwin

package app

import "verno-download-manager/internal/model"

func initNotifier(_ *App) {}

func notifyDownloadCompleted(_ *App, _ model.DownloadItem) {}
