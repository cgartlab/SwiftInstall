//go:build windows

package gui

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

// openBrowser 用 ShellExecute 交给系统打开默认浏览器。
//
// 以前是 `cmd /c start <url>`。cmd.exe 是控制台程序，从 GUI 进程启动时 Windows 会
// 给它分配控制台——用户看到一个终端弹出来又消失。
//
// 只加 CREATE_NO_WINDOW 不管用：Windows 11 把默认终端设为 Windows Terminal 时，
// 这个标志会被忽略（实测隐藏版与不隐藏版都会弹出一个终端窗口）。所以这里根本
// 不启动子进程，直接调用 ShellExecute，没有控制台可言。
func openBrowser(url string) error {
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	u, err := syscall.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	const swShowNormal = 1
	ret, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(u)),
		0, 0,
		swShowNormal,
	)
	// ShellExecute 的返回值 > 32 表示成功；<= 32 是错误码。
	if ret <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return fmt.Errorf("打开浏览器失败: %w", callErr)
		}
		return fmt.Errorf("打开浏览器失败（错误码 %d）", ret)
	}
	return nil
}
