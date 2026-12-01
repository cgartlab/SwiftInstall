// Package execx 启动子进程，且不弹窗。
//
// 为什么需要它：桌面版是 GUI 子系统程序，本身没有控制台。当它去运行 winget、
// brew、npm 这类**控制台程序**时，Windows 会给子进程新建一个控制台窗口——
// 用户就看到一个黑框弹出来、跑完又消失。批量装软件会反复触发，看起来像在背后
// 偷偷做事。整个产品的目标是无感，所以所有子进程都必须隐藏窗口。
//
// 统一在这里启动，而不是各处自己写 exec.Command：漏掉一处就漏掉一个黑框，
// 而这种问题在开发机上很容易被忽略（开发时从终端启动，窗口本来就有）。
package execx

import (
	"context"
	"os/exec"
)

// Command 等价于 exec.CommandContext，但不会弹出控制台窗口。
func Command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd)
	return cmd
}

// CommandBackground 用于没有 context 的调用点（短命令、无需取消）。
func CommandBackground(name string, args ...string) *exec.Cmd {
	return Command(context.Background(), name, args...)
}
