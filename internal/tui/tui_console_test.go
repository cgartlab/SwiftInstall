package tui

import (
	"os"
	"strings"
	"testing"
)

// 非终端下 `sis tui` 必须立刻拒绝，不能挂住。
//
// 实测：`sis tui < NUL`（管道、重定向、CI 都是这个形状）以前会**永久挂住**
// ——没有输出、没有提示、Ctrl+C 之外没有出路。安装/卸载早就有「非交互必须
// 显式 --yes」的守卫，TUI 这一条漏了。
//
// 这里只做静态断言，不做运行时测试：`go test` 的 stdin 在某些环境下就是
// 控制台，真去跑 TUI 会把测试挂死。
func TestTUIRefusesWithoutTerminal(t *testing.T) {
	main, err := os.ReadFile("tui.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(main), "StdinIsConsole()") {
		t.Error("tui.Run 没有检查终端：非终端下会挂住")
	}

	// Windows 上 os.ModeCharDevice 判不出 NUL——必须问 GetConsoleMode。
	win, err := os.ReadFile("console_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(win), "GetConsoleMode") {
		t.Error("Windows 上必须用 GetConsoleMode：os.ModeCharDevice 对 NUL 返回真，" +
			"`sis tui < NUL` 会通过检查然后挂住")
	}
	// 只查代码，不查注释——文件里会提到 os.ModeCharDevice 恰恰是为了解释
	// 「为什么不能用它」。
	for _, line := range strings.Split(string(win), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		if strings.Contains(line, "os.ModeCharDevice") {
			t.Error("Windows 上不该用 os.ModeCharDevice 判断终端：它对 NUL 返回真")
		}
	}
}
