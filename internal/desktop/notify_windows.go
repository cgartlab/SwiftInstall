//go:build windows

package desktop

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

// 单独持有一个 user32 句柄：这个文件既要能被 GUI 构建用（没有控制台），
// 也要能被普通构建用，不能依赖 console_windows.go 里的变量。
var (
	notifyUser32    = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW = notifyUser32.NewProc("MessageBoxW")
	procShellOpen   = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
)

const (
	mbOK        = 0x00000000
	mbIconError = 0x00000010
	mbYesNo     = 0x00000004
	mbIconWarn  = 0x00000030
	idYes       = 6
)

// ReportFatal 在窗口启动失败时弹出系统对话框。
//
// 桌面版是 GUI 子系统程序，没有控制台：把错误打到 stderr 等于消失在虚空里，
// 用户看到的就是"点了没反应"。所以最后一步必须弹一个能看见的框。
func ReportFatal(msg string) {
	messageBox("SwiftInstall 启动失败", msg, mbOK|mbIconError)
}

// askOpenURL 弹一个是/否对话框，选「是」就打开链接。
//
// 用于「缺少前置组件」这类用户能自己解决的情况：光说一句"启动失败"没有用，
// 要告诉他缺什么、去哪里装。
func askOpenURL(title, msg, url string) {
	if messageBox(title, msg, mbYesNo|mbIconWarn) != idYes {
		return
	}
	op, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(url)
	procShellOpen.Call(0,
		uintptr(unsafe.Pointer(op)),
		uintptr(unsafe.Pointer(target)),
		0, 0, 1)
}

func messageBox(title, msg string, flags uintptr) int {
	text, err := syscall.UTF16PtrFromString(msg)
	if err != nil {
		return 0
	}
	caption, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return 0
	}
	r, _, _ := procMessageBoxW.Call(0,
		uintptr(unsafe.Pointer(text)),
		uintptr(unsafe.Pointer(caption)),
		flags)
	return int(r)
}

// 微软官方的 WebView2 运行时下载页。
const webView2URL = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"

// webView2Installed 检查 WebView2 运行时是否安装。
//
// 桌面版窗口用系统自带的 WebView2 渲染界面（不打包浏览器，所以体积只有 15 MB）。
// 但极少数精简版 Windows / 未更新的系统上没有这个运行时，此时 Wails 会直接
// 失败——用户看到的只有"点了没反应"，完全不知道缺什么。
func webView2Installed() bool {
	// 每台机器唯一客户端的 GUID；64 位与 32 位注册位置各查一次。
	const guid = `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	paths := []struct {
		key  registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\` + guid},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\EdgeUpdate\Clients\` + guid},
		{registry.CURRENT_USER, `Software\Microsoft\EdgeUpdate\Clients\` + guid},
	}
	for _, p := range paths {
		k, err := registry.OpenKey(p.key, p.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := k.GetStringValue("pv")
		_ = k.Close()
		if err == nil && v != "" && v != "0.0.0.0" {
			return true
		}
	}
	// 打开 Edge / WebView2 目录也算装过（部分版本不写 pv）。
	for _, dir := range []string{
		`C:\Program Files (x86)\Microsoft\EdgeWebView\Application`,
		`C:\Program Files\Microsoft\EdgeWebView\Application`,
	} {
		if entries, err := osReadDir(dir); err == nil && len(entries) > 0 {
			return true
		}
	}
	return false
}
