//go:build windows

package app

import (
	"syscall"
	"unsafe"
)

const (
	swShow    = 5
	swRestore = 9
)

var (
	user32DLL                  = syscall.NewLazyDLL("user32.dll")
	kernel32DLL                = syscall.NewLazyDLL("kernel32.dll")
	procFindWindowW            = user32DLL.NewProc("FindWindowW")
	procIsIconic               = user32DLL.NewProc("IsIconic")
	procShowWindow             = user32DLL.NewProc("ShowWindow")
	procGetForegroundWindow    = user32DLL.NewProc("GetForegroundWindow")
	procGetWindowThreadProcess = user32DLL.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput      = user32DLL.NewProc("AttachThreadInput")
	procBringWindowToTop       = user32DLL.NewProc("BringWindowToTop")
	procSetForegroundWindow    = user32DLL.NewProc("SetForegroundWindow")
	procSetFocus               = user32DLL.NewProc("SetFocus")
	procGetCurrentThreadID     = kernel32DLL.NewProc("GetCurrentThreadId")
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

	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	} else {
		procShowWindow.Call(hwnd, swShow)
	}

	fgHwnd, _, _ := procGetForegroundWindow.Call()
	curThread, _, _ := procGetCurrentThreadID.Call()
	var fgThread uintptr
	if fgHwnd != 0 {
		fgThread, _, _ = procGetWindowThreadProcess.Call(fgHwnd, 0)
	}

	attached := false
	if fgThread != 0 && fgThread != curThread {
		if ret, _, _ := procAttachThreadInput.Call(curThread, fgThread, 1); ret != 0 {
			attached = true
		}
	}

	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)
	procSetFocus.Call(hwnd)

	if attached {
		procAttachThreadInput.Call(curThread, fgThread, 0)
	}
}
