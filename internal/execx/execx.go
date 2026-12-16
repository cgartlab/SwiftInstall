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
	"time"
)

// DefaultTimeout 是调用方没给 deadline 时的兜底上限。
//
// 为什么必须有：winget / msiexec 卡住是常见现场（等 UAC 弹窗、等网络、被安全
// 软件拦住），而 cmd.Run 会一直等下去。界面里的安装是串行的（一把锁保护整个
// 批量），一个卡死的子进程会让之后所有装卸都排队——用户看到的就是「点了没
// 反应」，而且没有任何错误可看。30 分钟够装完任何一个真实存在的包，又远小于
// 「用户以为程序已经死了」的耐心。
//
// 是变量而非常量，只为让测试能把它调短。
var DefaultTimeout = 30 * time.Minute

// WaitDelay 是「进程自己已经结束、但还有别的进程攥着它的输出管道」时的等待上限。
//
// 这一条比超时更容易踩：Windows 上 winget 会拉起 msiexec 之类的孙子进程，孙子
// 继承了 stdout，父进程退出后管道仍然不关，于是 cmd.Wait 永远阻塞。
// 注意它只在 ctx 带 Done 通道时才生效（Go 的 exec 在启动 watcher 前会检查），
// 而 context.Background() 的 Done() 是 nil——所以「只加 WaitDelay」的修法在
// 命令行里是无效的，两件事必须一起做。
var WaitDelay = 15 * time.Second

// Command 等价于 exec.CommandContext，但不会弹出控制台窗口，并且一定有超时。
func Command(ctx context.Context, name string, args ...string) *exec.Cmd {
	if ctx == nil {
		ctx = context.Background()
	}
	var cancel context.CancelFunc
	if ctx.Done() == nil {
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = WaitDelay
	// 取消时要连子孙进程一起杀：winget 会拉起 msiexec 之类的安装器，只杀
	// winget 的话 msiexec 会留在后台继续装——用户点了「取消」，机器还在动。
	// killProcessTree 按平台实现（Windows 用 taskkill /T，类 Unix 用进程组）。
	cmd.Cancel = func() error {
		// 进程正常结束时 exec 不会再回调 Cancel，那时由上面那个定时器到点
		// 释放；超时或调用方取消时，这里既杀进程树也释放 ctx。
		if cancel != nil {
			defer cancel()
		}
		return killProcessTree(cmd)
	}
	hideWindow(cmd)
	return cmd
}

// CommandBackground 用于没有 context 的调用点（短命令、无需取消）。
func CommandBackground(name string, args ...string) *exec.Cmd {
	return Command(context.Background(), name, args...)
}
