package main

import (
	"context"
	"embed"
	"log"
	"os"
	stdruntime "runtime"
	"slices"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"verno-download-manager/internal/app"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed assets/icon.ico
var trayIconICO []byte

//go:embed assets/icon.png
var trayIconPNG []byte

func main() {
	application := app.New()
	trayIcon := trayIconPNG
	if stdruntime.GOOS == "windows" {
		trayIcon = trayIconICO
	}
	app.StartTray(application, trayIcon)
	startMinimized := slices.Contains(os.Args[1:], "--minimized")
	if startMinimized {
		application.MarkHidden(true)
	}

	err := wails.Run(&options.App{
		Title:            "Verno Download Manager",
		Width:            980,
		Height:           640,
		MinWidth:         780,
		MinHeight:        500,
		StartHidden:      startMinimized,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 255},
		OnStartup:        application.Startup,
		OnShutdown: func(ctx context.Context) {
			application.Shutdown(ctx)
			systray.Quit()
		},
		OnBeforeClose: func(ctx context.Context) bool {
			if !application.IsQuitting() && application.GetConfig().MinimizeToTray {
				application.MarkHidden(true)
				runtime.WindowHide(ctx)
				return true
			}
			return false
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "verno-download-manager-lock",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				application.ShowWindow()
			},
		},
		Bind: []interface{}{
			application,
		},
	})
	if err != nil {
		systray.Quit()
		log.Fatal(err)
	}
}
