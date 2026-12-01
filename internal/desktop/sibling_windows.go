//go:build windows

package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// siblingName is the desktop-enabled build an installation puts next to the
// console binary.
const siblingName = "sis-desktop.exe"

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

// LaunchSibling runs the desktop build that sits next to this executable,
// forwarding the original command line.
//
// The console build cannot open a window itself, but an installation that ships
// both binaries should not send the user hunting: someone who installed SwiftInstall
// and types `sis app` wants a window, not an explanation about build tags.
//
// 这里必须用 ShellExecute，不能用 execx.CommandBackground：后者为了不弹控制台
// 设了 HideWindow + CREATE_NO_WINDOW，而那个标志对 **GUI 子系统程序**的作用是
// 让它的主窗口以 SW_HIDE 创建——进程起来了、窗口也有了，但永远不显示。
// 实测：`sis app` 拉起的窗口 IsWindowVisible=False，而直接启动同一程序是 True。
// ShellExecute 不启动子进程，既没有控制台要隐藏，子窗口也能正常显示。
//
// It reports false when there is no such file, so the caller can explain instead.
func LaunchSibling(args []string) (bool, error) {
	exe, err := os.Executable()
	if err != nil {
		return false, nil
	}
	cand := filepath.Join(filepath.Dir(exe), siblingName)
	if fi, statErr := os.Stat(cand); statErr != nil || fi.IsDir() {
		return false, nil
	}

	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return true, err
	}
	file, err := syscall.UTF16PtrFromString(cand)
	if err != nil {
		return true, err
	}
	argLine, err := syscall.UTF16PtrFromString(quoteArgs(args))
	if err != nil {
		return true, err
	}
	var dir uintptr
	wd := ""
	if w, err := os.Getwd(); err == nil {
		wd = w
		if p, err := syscall.UTF16PtrFromString(wd); err == nil {
			dir = uintptr(unsafe.Pointer(p))
		}
	}
	const swShowNormal = 1
	ret, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(argLine)),
		dir,
		swShowNormal,
	)
	// ShellExecute 的返回值 > 32 表示成功；<= 32 是错误码。
	if ret <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return true, fmt.Errorf("启动桌面版失败: %w", callErr)
		}
		return true, fmt.Errorf("启动桌面版失败（错误码 %d）", ret)
	}
	return true, nil
}

// quoteArgs 把参数拼成命令行；含空格或引号的参数加双引号并转义。
func quoteArgs(args []string) string {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\"") {
			parts = append(parts, `"`+strings.ReplaceAll(a, `"`, `\"`)+`"`)
			continue
		}
		parts = append(parts, a)
	}
	return strings.Join(parts, " ")
}
