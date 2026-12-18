package app

import (
	"syscall"
	"unsafe"
)

var (
	user32DLL               = syscall.NewLazyDLL("user32.dll")
	procFindWindowW         = user32DLL.NewProc("FindWindowW")
	procSetForegroundWindow = user32DLL.NewProc("SetForegroundWindow")
	procBringWindowToTop    = user32DLL.NewProc("BringWindowToTop")
)

func forceForegroundWindow(title string) {
	titlePtr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return
	}
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)
}
