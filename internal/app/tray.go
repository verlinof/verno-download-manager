package app

import (
	"runtime"

	"github.com/energye/systray"
)

// StartTray initializes and runs the system tray icon and menu on a locked OS thread.
func StartTray(a *App, iconBytes []byte) {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		systray.Run(func() {
			if len(iconBytes) > 0 {
				systray.SetIcon(iconBytes)
			}
			systray.SetTitle("Verno")
			systray.SetTooltip("Verno Download Manager")

			mShow := systray.AddMenuItem("Show Verno", "Show Verno Download Manager")
			mPauseAll := systray.AddMenuItem("Pause All", "Pause all active downloads")
			systray.AddSeparator()
			mQuit := systray.AddMenuItem("Quit", "Quit Verno Download Manager")

			mShow.Click(func() {
				go a.ShowWindow()
			})
			mPauseAll.Click(func() {
				go func() {
					_ = a.PauseAll()
				}()
			})
			mQuit.Click(func() {
				go a.QuitApp()
			})

			systray.SetOnClick(func(menu systray.IMenu) {
				go a.ShowWindow()
			})
			systray.SetOnDClick(func(menu systray.IMenu) {
				go a.ShowWindow()
			})
		}, func() {})
	}()
}
