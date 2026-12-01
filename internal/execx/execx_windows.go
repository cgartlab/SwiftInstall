//go:build windows

package execx

import (
	"os/exec"
	"syscall"
)

// createNoWindow 是 CreateProcess 的 CREATE_NO_WINDOW 标志。
// 只设 HideWindow 不够：那个标志只影响窗口显示方式，而 CREATE_NO_WINDOW
// 让子进程根本不分配控制台，两者一起用才彻底不闪。
//
// 实测（GUI 子系统宿主 + cmd 子进程）：不加时为 1 个可见终端窗口，加上后为 0。
const createNoWindow = 0x08000000

func hideWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}
