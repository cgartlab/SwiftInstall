package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isolateConfig 把配置与数据目录指到临时目录。
//
// Windows 上 os.UserConfigDir() 读的是 %APPDATA%，只设 HOME / XDG_CONFIG_HOME 无效。
// 漏了这一条，测试就会写进用户真实的 sis 配置目录——实测跑一次 go test 会留下
// toollist-x.yaml 和 llm.json，并往真实日志里灌内容。
func isolateConfig(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	t.Setenv("APPDATA", filepath.Join(dir, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(dir, "AppData", "Local"))
	if base, err := os.UserConfigDir(); err == nil && !strings.HasPrefix(base, dir) {
		t.Fatalf("测试隔离失败：UserConfigDir() = %q，不在临时目录 %q 下", base, dir)
	}
}
