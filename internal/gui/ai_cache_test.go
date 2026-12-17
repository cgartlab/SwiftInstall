package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 软件名直接来自 URL 查询参数。以前只把 "/" 换成 "_" 就拼进路径，
// 而 Windows 上反斜杠和 ".." 都是合法路径字符：name=..\..\..\Desktop\notes
// 就能读写用户桌面上的任意 .txt。缓存命中根本不需要配置 LLM，所以这是
// 一条谁都能走的路径。
func TestAICachePathCannotEscapeCacheDir(t *testing.T) {
	isolateConfig(t)
	dir := aiCacheDir()

	for _, name := range []string{
		`..\..\..\Desktop\notes`,
		"../../../../etc/passwd",
		`C:\Windows\win.ini`,
		"a/b/c",
		"..",
		"",
	} {
		p := aiCachePath(name)
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			t.Fatalf("aiCachePath(%q) = %q 无法相对化: %v", name, p, err)
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
			t.Errorf("aiCachePath(%q) = %q，跑出了缓存目录 %q", name, p, dir)
		}
	}
}

// 同一个软件名必须稳定映射到同一个文件，否则缓存永远不命中。
func TestAICachePathIsStable(t *testing.T) {
	isolateConfig(t)
	a := aiCachePath("Git.Git")
	b := aiCachePath(" git.git ")
	if a != b {
		t.Errorf("同一个名字得到了两个路径：%q vs %q", a, b)
	}
	if aiCachePath("Git.Git") == aiCachePath("ObsProject.OBSStudio") {
		t.Error("不同的名字得到了同一个路径")
	}
}

// 端到端：穿越串读不到缓存目录外的文件。
func TestReadAICacheIgnoresOutsideFiles(t *testing.T) {
	isolateConfig(t)
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir: %v", err)
	}
	// 先建出缓存目录（它会把 <UserConfigDir>/sis/ai-cache 一起建好），
	// 否则下面往 <UserConfigDir> 写诱饵文件时父目录还不存在。
	_ = aiCacheDir()
	// 旧实现里 "../../outside" 会落到 <UserConfigDir>/outside.txt。
	outside := filepath.Join(base, "outside.txt")
	if err := os.WriteFile(outside, []byte("SECRET"), 0o600); err != nil {
		t.Fatalf("写入诱饵文件: %v", err)
	}

	if got, ok := readAICache("../../outside"); ok {
		t.Fatalf("读到了缓存目录外的文件：%q", got)
	}
	// 正常名字仍然要能读回自己写的内容。
	if err := writeAICache("Git.Git", "分布式版本控制"); err != nil {
		t.Fatalf("writeAICache: %v", err)
	}
	if got, ok := readAICache("Git.Git"); !ok || got != "分布式版本控制" {
		t.Fatalf("正常缓存的读写坏了：got=%q ok=%v", got, ok)
	}
}
