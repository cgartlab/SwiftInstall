//go:build gui && windows

package desktop

import (
	logger "github.com/cgartlab/SwiftInstall/internal/log"
	"syscall"
	"unsafe"

	"github.com/cgartlab/SwiftInstall/internal/bootlog"
)

// 这里只声明自己需要的、别的文件没有的过程；
// kernel32、user32、procShowWindow 由 console_windows.go 提供。
// SW_SHOW：把隐藏的窗口重新显示出来（收进托盘后再点快捷方式要用）。
const swShow = 5

var (
	procCreateMutexW    = kernel32.NewProc("CreateMutexW")
	procEnumWindows     = user32.NewProc("EnumWindows")
	procIsWindowVisible = user32.NewProc("IsWindowVisible")
	procGetWindowTextW  = user32.NewProc("GetWindowTextW")
	procGetForeground   = user32.NewProc("GetForegroundWindow")
	procThreadFromWin   = user32.NewProc("GetWindowThreadProcessId")
	procAttachInput     = user32.NewProc("AttachThreadInput")
	procSetForeground   = user32.NewProc("SetForegroundWindow")
	procBringToTop      = user32.NewProc("BringWindowToTop")
	procFlashWindow     = user32.NewProc("FlashWindowEx")
)

const (
	errorAlreadyExists = 183
	swRestore          = 9
	swMinimize         = 6
)

// mutexHandle 一直持有到进程退出：句柄一关，命名互斥体就没了。
var mutexHandle syscall.Handle

// claimSingleInstance 尝试成为唯一实例。
//
// 返回 false 表示已经有一个在运行——此时把它的窗口叫到前台，然后本次直接退出。
// 这一条直接影响观感：没有它，用户在开始菜单连点两次，第二次会静默再开一个窗口，
// 而新窗口可能被挡在旧窗口后面，看起来就是"点了没反应"。
func claimSingleInstance(title string) bool {
	name, err := syscall.UTF16PtrFromString(`Local\SwiftInstall.SingleInstance`)
	if err != nil {
		return true
	}
	h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return true // 拿不到互斥体也照常启动：宁可多开一个，也不能打不开
	}
	mutexHandle = syscall.Handle(h)
	bootlog.Mark("singleton: mutex ok alreadyExists=%v", callErr == syscall.Errno(errorAlreadyExists))
	if callErr == syscall.Errno(errorAlreadyExists) {
		activateExistingWindow(title)
		return false
	}
	return true
}

// activateExistingWindow 找到已存在的同名窗口，恢复并置前。
func activateExistingWindow(title string) {
	var target uintptr
	var titleMatch uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		// 不要求「当前可见」：窗口可能被收进了托盘（SW_HIDE），
		// 那时候同样要把它叫出来，否则再点一次快捷方式看起来毫无反应。
		if target != 0 {
			return 0
		}
		buf := make([]uint16, 256)
		n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n == 0 || syscall.UTF16ToString(buf[:n]) != title {
			return 1
		}
		titleMatch = hwnd
		if vis, _, _ := procIsWindowVisible.Call(hwnd); vis != 0 {
			target = hwnd
			return 0 // 已经是可见的，优先用它
		}
		return 1 // 记住这个候选，继续找有没有可见的
	})
	procEnumWindows.Call(cb, 0)
	if target == 0 {
		target = titleMatch
	}
	if target == 0 {
		logger.Warn("检测到已有实例，但没找到它的窗口", "title", title)
		return
	}
	logger.Info("已有实例在运行，把它的窗口叫到前台", "window", target)
	// 被收进托盘时窗口是隐藏的：先 SW_SHOW 才谈得上激活。
	procShowWindow.Call(target, swShow)
	raiseWindow(target)
	// 兜底：有些环境（前台锁、远程会话）不允许别的进程抢焦点，
	// 这时至少让任务栏按钮闪一下，用户能知道窗口在哪。
	flashTaskbar(target)
}

// raiseWindow 把一个窗口拉到前台。
//
// 直接调 SetForegroundWindow 经常无效：Windows 只允许"当前拥有前台权的进程"
// 改变前台窗口，而我们是刚启动、还没拿到前台权的新进程。
// 标准解法是临时把输入队列挂到当前前台线程上（AttachThreadInput），
// 之后 SetForegroundWindow 就不会被系统打回。
func raiseWindow(hwnd uintptr) {
	// 先最小化再还原：这条路径走的是系统正常的激活流程，比硬拽 SetForegroundWindow
	// 可靠得多（直接拽会被前台锁打回）。
	procShowWindow.Call(hwnd, swMinimize)
	procShowWindow.Call(hwnd, swRestore)

	fg, _, _ := procGetForeground.Call()
	if fg != 0 {
		fgThread, _, _ := procThreadFromWin.Call(fg, 0)
		myThread := uint32(currentThreadID())
		if fgThread != 0 && uintptr(myThread) != fgThread {
			procAttachInput.Call(uintptr(myThread), fgThread, 1)
			procSetForeground.Call(hwnd)
			procBringToTop.Call(hwnd)
			procAttachInput.Call(uintptr(myThread), fgThread, 0)
			return
		}
	}
	procSetForeground.Call(hwnd)
	procBringToTop.Call(hwnd)
}

// flashTaskbar 让任务栏按钮闪烁，直到窗口被激活。
func flashTaskbar(hwnd uintptr) {
	type flashInfo struct {
		Size    uint32
		Hwnd    uintptr
		Flags   uint32
		Count   uint32
		Timeout uint32
	}
	fi := flashInfo{Size: uint32(unsafe.Sizeof(flashInfo{})), Hwnd: hwnd, Flags: 0x00000002 | 0x0000000C, Count: 3}
	procFlashWindow.Call(uintptr(unsafe.Pointer(&fi)))
}

func currentThreadID() uintptr {
	h, _, _ := kernel32.NewProc("GetCurrentThreadId").Call()
	return h
}
