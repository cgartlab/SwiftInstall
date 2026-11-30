//go:build gui && windows

package desktop

import (
	"syscall"
	"unsafe"
)

var (
	kernel32              = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleWindow  = kernel32.NewProc("GetConsoleWindow")
	procGetConsoleProcess = kernel32.NewProc("GetConsoleProcessList")
	user32                = syscall.NewLazyDLL("user32.dll")
	procShowWindow        = user32.NewProc("ShowWindow")
)

const swHide = 0

// hideOwnConsole hides the console window when this process is the only one
// attached to it — the case of a double-click, where Windows gave us a console
// nobody asked for.
//
// Launched from a terminal, the console also belongs to the shell (and often to
// the whole pipeline), so it is left alone: hiding it would take away the
// terminal the user is typing in, and `sis app` must never do that.
func hideOwnConsole() {
	hwnd, _, _ := procGetConsoleWindow.Call()
	if hwnd == 0 {
		return
	}
	var pids [4]uint32
	n, _, _ := procGetConsoleProcess.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	if n != 1 {
		return
	}
	procShowWindow.Call(hwnd, swHide) //nolint:errcheck // best effort
}
