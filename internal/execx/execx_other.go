//go:build !windows

package execx

import (
	"os/exec"
	"syscall"
)

// 非 Windows 平台没有「控制台窗口」这个概念，子进程默认就在当前终端里。
//
// 顺手把子进程放进独立进程组：这样取消时能整组杀掉（见 killProcessTree）。
// 不设的话 kill(-pid) 会落到我们自己的进程组上，等于把自己也杀了。
func hideWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
}

// killProcessTree 杀掉整个进程组：brew 会拉子进程，npm 会拉 node 脚本，
// 只杀直接子进程会留下后台还在装的孤儿。
func killProcessTree(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	pid := cmd.Process.Pid
	if err := syscall.Kill(-pid, syscall.SIGKILL); err == nil {
		return nil
	}
	return cmd.Process.Kill()
}
