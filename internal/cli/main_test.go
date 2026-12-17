package cli

import (
	"os"
	"testing"
)

// TestMain 给整个包的测试换一套用户目录。
//
// 这个包里有多处测试会进程内执行 `newRootCmd().Execute()`（退出码契约、
// toollist、root 的 format 等），每次执行都会初始化诊断日志。日志目录取自
// %LOCALAPPDATA%\sis\logs（Windows）、$XDG_STATE_HOME 或 ~/.local/state
// （Linux）、~/Library/Logs（macOS）——只要有一个测试漏了隔离，就会往用户
// 真实的日志文件里写。
//
// 实测确实发生过：真实日志里出现过一条 `sis llm set --api-key sk-TESTLEAK…`，
// 时间戳旁边就是测试进程的参数。脱敏虽然把它抹成了 `sk-TEST…` 之外的形状，
// 但测试进程往用户文件里写这件事本身就不该发生。
//
// 逐个测试补 Setenv 容易漏（已经漏过），所以在 TestMain 里一次性兜住整个包。
// 单个测试仍可用 t.Setenv 覆盖成自己的临时目录。
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "sis-cli-test-home-")
	if err != nil {
		panic("创建测试用户目录失败: " + err.Error())
	}
	for _, key := range []string{
		"HOME",           // macOS: ~/Library/Logs、~/Library/Application Support
		"USERPROFILE",    // Windows: os.UserHomeDir()
		"APPDATA",        // Windows: %APPDATA%\sis（preset、gui.json、llm.json）
		"LOCALAPPDATA",   // Windows: %LOCALAPPDATA%\sis\logs（诊断日志）
		"XDG_STATE_HOME", // Linux: $XDG_STATE_HOME/sis/logs
		"XDG_CONFIG_HOME",
	} {
		_ = os.Setenv(key, home)
	}

	code := m.Run()

	// 日志文件句柄可能还没被刚退出的子进程释放，Windows 上删不掉不算失败。
	_ = os.RemoveAll(home)
	os.Exit(code)
}
