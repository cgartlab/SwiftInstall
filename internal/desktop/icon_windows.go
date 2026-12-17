//go:build gui && windows

package desktop

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

// 为什么需要这个文件：Wails v3 beta.24 在 Windows 上把 setIcon 实现成空函数
// （application_windows.go 里参数直接写成 `_`），所以 application.Options.Icon
// 只在「关于」对话框里起作用，窗口标题栏与任务栏拿到的是窗口类的默认图标——
// 用户看到的就是一个通用占位图，跟自己换过的程序图标对不上。
//
// 这里自己补：把内嵌的 app.ico 落到临时文件，LoadImage 出大/小两个 HICON，
// 再用 WM_SETICON 设到窗口上。窗口句柄从 WindowsOptions.WndProcInterceptor 里拿。
const (
	imageIcon      = 1
	lrLoadFromFile = 0x00000010
	lrDefaultSize  = 0x00000040
	iconSmall      = 0
	iconBig        = 1
)

var (
	procLoadImageW = windows.NewLazySystemDLL("user32.dll").NewProc("LoadImageW")
	// 记下已经设过图标的窗口句柄，拦截器每条消息都会进来，只做一次。
	iconApplied atomic.Uintptr
)

// loadIconFromFile 从 .ico 文件读出指定尺寸的 HICON。w/h 传 0 表示用系统默认尺寸。
func loadIconFromFile(path string, w, h int) uintptr {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0
	}
	flags := uintptr(lrLoadFromFile)
	if w == 0 && h == 0 {
		flags |= lrDefaultSize
	}
	hIcon, _, _ := procLoadImageW.Call(
		0,
		uintptr(unsafe.Pointer(p)),
		imageIcon,
		uintptr(w),
		uintptr(h),
		flags,
	)
	return hIcon
}

// iconFile 把内嵌图标写到临时文件并返回路径。
// LoadImage 的 LR_LOADFROMFILE 需要真实文件；用 CreateIconFromResourceEx
// 也能免文件，但那个接口对 PNG 压缩的图标资源比较挑，落盘更稳。
func iconFile() (string, error) {
	path := filepath.Join(os.TempDir(), "SwiftInstall-window.ico")
	if err := os.WriteFile(path, trayIcon, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// applyWindowIcon 给窗口设上程序图标。可以重复调用，只有第一次生效。
func applyWindowIcon(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	if !iconApplied.CompareAndSwap(0, hwnd) {
		return
	}
	path, err := iconFile()
	if err != nil {
		return
	}
	h := w32.HWND(hwnd)
	big := loadIconFromFile(path, 0, 0)
	if big != 0 {
		w32.SendMessage(h, w32.WM_SETICON, iconBig, big)
	}
	// 16×16 单独取一次，让任务栏/标题栏用真正的 16px 像素稿而不是缩放的 32px。
	// 取不到就退回大图标——宁可缩放，也不要留着 0（那样部分壳层会显示空白）。
	small := loadIconFromFile(path, 16, 16)
	if small == 0 {
		small = big
	}
	if small != 0 {
		w32.SendMessage(h, w32.WM_SETICON, iconSmall, small)
	}
}
