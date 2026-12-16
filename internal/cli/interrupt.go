package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// interruptContext 返回一个会被 Ctrl+C / SIGTERM 取消的 context。
//
// 以前 install 与 uninstall 用的是 context.Background()：按 Ctrl+C 时进程
// 立刻退出，而 winget / msiexec 仍在后台装——机器状态未知，终端上也没有汇总。
// 接上信号之后：
//   - engine 的循环会看到 ctx 结束，已经装完的项照常进汇总；
//   - 正在跑的子进程按进程树杀掉（见 execx.killProcessTree），不留后台安装器。
//
// 只在这两个批量命令上接：其它命令要么很快，要么有自己的生命周期管理。
func interruptContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
