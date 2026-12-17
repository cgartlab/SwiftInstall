package execx

import (
	"context"
	"testing"
)

// 这条不依赖任何平台的命令，只检查「兜底超时与 WaitDelay 真的挂上了」这个契约。
// 具体行为（真的会超时、真的会放弃读管道）在 *_windows_test.go 里用真实子进程验证。
//
// 之所以要单独存在：ubuntu 的 CI 跑不到 Windows 专属用例，而这个契约一旦被
// 改回去（比如有人把 WaitDelay 删掉），后果是 winget 卡死后整台机器的装卸全部
// 排队——一个只能在生产现场才发现的故障。
func TestCommandContract(t *testing.T) {
	cmd := Command(context.Background(), "sis-no-such-binary")
	if cmd.WaitDelay == 0 {
		t.Error("WaitDelay 未设置：孙子进程攥着管道时会永久阻塞")
	}
	if cmd.Cancel == nil {
		t.Error("ctx 没有 Done 通道：WaitDelay 与兜底超时都不会生效")
	}
}

// 调用方自己带了 deadline 时不要覆盖它的取消语义。
func TestCommandKeepsCallerContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := Command(ctx, "sis-no-such-binary")
	if cmd.WaitDelay == 0 {
		t.Error("WaitDelay 未设置")
	}
	if cmd.Cancel == nil {
		t.Error("Cancel 未设置")
	}
}
