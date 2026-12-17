//go:build windows

package tui

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode = kernel32.NewProc("GetConsoleMode")
)

// StdinIsConsole 判断标准输入是不是真的接在一个控制台上。
//
// 不能用 os.ModeCharDevice：**Windows 上 `NUL` 也是字符设备**，那个判据会让
// `sis tui < NUL`（管道、重定向、CI 都是这个形状）通过检查，然后界面拿不到
// 任何按键，永久挂住——实测过，没有任何输出，也没有提示。
//
// GetConsoleMode 对 NUL 返回失败、对真实控制台返回成功，这才是「能收到按键」
// 的判据。
func StdinIsConsole() bool {
	var mode uint32
	r, _, _ := procGetConsoleMode.Call(os.Stdin.Fd(), uintptr(unsafe.Pointer(&mode)))
	return r != 0
}
