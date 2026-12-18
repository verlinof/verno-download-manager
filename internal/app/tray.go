package app

import (
	"encoding/binary"

	"github.com/energye/systray"
)

// StartTray initializes and runs the system tray icon and menu in the background.
func StartTray(a *App) {
	go systray.Run(func() {
		systray.SetIcon(buildTrayIcon())
		systray.SetTitle("Verno")
		systray.SetTooltip("Verno Download Manager")

		mShow := systray.AddMenuItem("Show Verno", "Show Verno Download Manager")
		mPauseAll := systray.AddMenuItem("Pause All", "Pause all active downloads")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit", "Quit Verno Download Manager")

		mShow.Click(func() {
			a.ShowWindow()
		})
		mPauseAll.Click(func() {
			_ = a.PauseAll()
		})
		mQuit.Click(func() {
			a.QuitApp()
		})
	}, func() {})
}

// buildTrayIcon generates a 16x16 32-bit RGBA .ico byte slice in memory.
func buildTrayIcon() []byte {
	const w, h = 16, 16
	const headerSize = 6 + 16 + 40
	const xorSize = w * h * 4
	const andSize = h * 4
	buf := make([]byte, headerSize+xorSize+andSize)

	// ICONDIR
	binary.LittleEndian.PutUint16(buf[0:2], 0)
	binary.LittleEndian.PutUint16(buf[2:4], 1)
	binary.LittleEndian.PutUint16(buf[4:6], 1)

	// ICONDIRENTRY
	buf[6] = w
	buf[7] = h
	binary.LittleEndian.PutUint16(buf[10:12], 1)
	binary.LittleEndian.PutUint16(buf[12:14], 32)
	binary.LittleEndian.PutUint32(buf[14:18], uint32(40+xorSize+andSize))
	binary.LittleEndian.PutUint32(buf[18:22], 22)

	// BITMAPINFOHEADER
	binary.LittleEndian.PutUint32(buf[22:26], 40)
	binary.LittleEndian.PutUint32(buf[26:30], w)
	binary.LittleEndian.PutUint32(buf[30:34], h*2)
	binary.LittleEndian.PutUint16(buf[34:36], 1)
	binary.LittleEndian.PutUint16(buf[36:38], 32)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := headerSize + (y*w+x)*4
			if (x == 0 || x == w-1) && (y == 0 || y == h-1) {
				continue
			}
			ty := h - 1 - y
			isArrow := (x >= 7 && x <= 8 && ty >= 3 && ty <= 10) ||
				(ty == 8 && x >= 4 && x <= 11) ||
				(ty == 9 && x >= 5 && x <= 10) ||
				(ty == 10 && x >= 6 && x <= 9) ||
				(ty == 11 && x >= 7 && x <= 8) ||
				(ty == 13 && x >= 4 && x <= 11)

			if isArrow {
				buf[off+0] = 255
				buf[off+1] = 255
				buf[off+2] = 255
				buf[off+3] = 255
			} else {
				// #22C55E (R=34, G=197, B=94)
				buf[off+0] = 94
				buf[off+1] = 197
				buf[off+2] = 34
				buf[off+3] = 255
			}
		}
	}

	return buf
}
