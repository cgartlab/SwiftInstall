//go:build windows

package execx

import (
	"context"
	"testing"
	"time"
)

// winget / msiexec 卡住是常见现场（等 UAC 弹窗、等网络、被安全软件拦住），
// 而 cmd.Run 会一直等下去。界面里的安装是串行的：一次卡死会让之后所有装卸
// 排队，用户看到的就是「点了没反应」。
func TestCommandTimesOutOnItsOwn(t *testing.T) {
	oldTimeout, oldDelay := DefaultTimeout, WaitDelay
	DefaultTimeout, WaitDelay = 400*time.Millisecond, 400*time.Millisecond
	defer func() { DefaultTimeout, WaitDelay = oldTimeout, oldDelay }()

	start := time.Now()
	// ping 要跑完 30 次（约 29 秒），远超我们设的 400ms。
	err := Command(context.Background(), "cmd", "/c", "ping", "-n", "30", "127.0.0.1").Run()
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("超时后 Run() 返回 nil：子进程没有被终止")
	}
	if elapsed > 5*time.Second {
		t.Fatalf("Run() 等了 %v 才返回：兜底超时没有生效", elapsed)
	}
	t.Logf("Run() returned after %v: %v", elapsed, err)
}

// WaitDelay 只在 ctx 带 Done 通道时才生效，而 context.Background() 的 Done()
// 是 nil（exec 在装 Cancel 之前就检查这一点）。所以「补了 deadline」这件事
// 必须能在 cmd 上看出来。
func TestCommandAlwaysHasDeadline(t *testing.T) {
	cmd := Command(context.Background(), "cmd", "/c", "echo")
	if cmd.WaitDelay == 0 {
		t.Error("WaitDelay 未设置：孙子进程攥着管道时会永久阻塞")
	}
	if cmd.Cancel == nil {
		t.Error("ctx 没有 Done 通道：WaitDelay 与兜底超时都不会生效")
	}
}
