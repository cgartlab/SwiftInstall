//go:build windows

package execx

import (
	"os/exec"
	"strconv"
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

// killProcessTree 杀掉 cmd 及其全部子孙进程。
//
// Windows 没有进程组信号，`Process.Kill()` 只杀直接子进程。winget 装包时会
// 拉起 msiexec / 安装器 exe，只杀 winget 的话它们会继续跑——用户点了「取消」，
// 机器还在装。taskkill /T 是按进程树杀的标准做法。
//
// taskkill 自己也是控制台程序，必须走 hideWindow，否则取消的瞬间会闪一个黑框。
func killProcessTree(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	pid := cmd.Process.Pid
	tk := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid))
	hideWindow(tk)
	_ = tk.Run()
	// taskkill 之后进程通常已经没了，再 Kill 一次确保收尾；已经退出时
	// 返回的错误没有意义。
	_ = cmd.Process.Kill()
	return nil
}
