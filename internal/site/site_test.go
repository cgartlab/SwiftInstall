package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

func sample() []*toollist.Catalog {
	return []*toollist.Catalog{
		{
			ID: "demo", Title: "演示清单", Audience: "测试用", Platform: "macos", Updated: "2026-11",
			Items: []toollist.Item{
				{Name: "Audacity", Role: "录音", Category: "音频", License: "oss", Why: "开源录音"},
				{Name: "VLC", Role: "播放", Category: "视频", License: "oss", Why: "什么都能播"},
			},
			Equivalences: []toollist.Equivalence{{
				From: []string{"Adobe Audition"}, To: toollist.To{Name: "Audacity", License: "oss"},
				Why: "免费够用",
				Playbook: &toollist.Playbook{
					Summary:      "迁移",
					DataFidelity: "需要导出 WAV 分轨",
					Steps:        []toollist.Step{{Title: "导出", Detail: "导出 WAV"}},
				},
			}},
		},
	}
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	files, err := Generate(sample(), Options{OutDir: dir, Now: time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("应生成 index + 1 页，got %v", files)
	}
	index, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), "演示清单") || !strings.Contains(string(index), "2 个软件") {
		t.Fatalf("索引页缺少标题或统计")
	}
	page, err := os.ReadFile(filepath.Join(dir, "demo.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Audacity", "开源", "Adobe Audition", "导出 WAV 分轨", "2026-11-21"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("清单页缺少 %q", want)
		}
	}
}

func TestGenerateEscapesContent(t *testing.T) {
	cats := sample()
	cats[0].Items[0].Name = `<script>alert(1)</script>`
	dir := t.TempDir()
	if _, err := Generate(cats, Options{OutDir: dir}); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "demo.html"))
	if strings.Contains(string(page), "<script>alert(1)</script>") {
		t.Fatal("清单内容必须被转义")
	}
	if !strings.Contains(string(page), "&lt;script&gt;") {
		t.Fatal("应当看到转义后的文本")
	}
}

// 清单 id 不能把文件写到输出目录之外。
func TestGenerateSanitizesID(t *testing.T) {
	cats := sample()
	cats[0].ID = "../evil"
	dir := t.TempDir()
	files, err := Generate(cats, Options{OutDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		rel, err := filepath.Rel(dir, f)
		if err != nil || strings.HasPrefix(rel, "..") {
			t.Fatalf("生成路径越界: %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "evil.html")); err == nil {
		t.Fatal("不应在上级目录生成文件")
	}
}
