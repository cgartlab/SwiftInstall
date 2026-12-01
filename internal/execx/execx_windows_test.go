package execx

import (
	"context"
	"testing"
)

// 这条测试守的是"桌面端不再弹黑框"这个体验承诺。
// GUI 进程没有控制台，子进程若按默认方式启动，Windows 会新建一个控制台窗口——
// 用户看到黑框一闪而过。只设 HideWindow 不够，还要 CREATE_NO_WINDOW。
func TestCommandHidesWindow(t *testing.T) {
	cmd := Command(context.Background(), "cmd", "/c", "echo", "hi")
	if cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr 为空：子进程会弹出控制台窗口")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Error("HideWindow 未设置")
	}
	if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Errorf("缺少 CREATE_NO_WINDOW 标志，CreationFlags = %#x", cmd.SysProcAttr.CreationFlags)
	}
}

func TestCommandBackgroundHidesWindow(t *testing.T) {
	if cmd := CommandBackground("cmd", "/c", "echo"); cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow {
		t.Fatal("CommandBackground 也必须隐藏窗口")
	}
}
