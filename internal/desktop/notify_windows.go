//go:build windows

package desktop

import (
	"syscall"
	"unsafe"
)

// 单独持有一个 user32 句柄：这个文件既要能被 GUI 构建用（没有控制台），
// 也要能被普通构建用，不能依赖 console_windows.go 里的变量。
var (
	notifyUser32    = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW = notifyUser32.NewProc("MessageBoxW")
)

const (
	mbOK        = 0x00000000
	mbIconError = 0x00000010
)

// ReportFatal 在窗口启动失败时弹出系统对话框。
//
// 桌面版是 GUI 子系统程序，没有控制台：把错误打到 stderr 等于消失在虚空里，
// 用户看到的就是"点了没反应"。所以最后一步必须弹一个能看见的框。
func ReportFatal(msg string) {
	text, err := syscall.UTF16PtrFromString(msg)
	if err != nil {
		return
	}
	caption, _ := syscall.UTF16PtrFromString("SwiftInstall 启动失败")
	procMessageBoxW.Call(0,
		uintptr(unsafe.Pointer(text)),
		uintptr(unsafe.Pointer(caption)),
		mbOK|mbIconError)
}
