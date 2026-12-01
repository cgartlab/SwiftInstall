//go:build !windows

package execx

import "os/exec"

// 非 Windows 平台没有「控制台窗口」这个概念，子进程默认就在当前终端里。
func hideWindow(cmd *exec.Cmd) {}
