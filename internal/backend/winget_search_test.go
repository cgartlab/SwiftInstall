package backend

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 真实 `winget search git` 的输出做夹具：454 条结果，混合 winget 与 msstore
// 两个源，还有「名称里带空格」（xploview wireless）与长名称挤列的行。
//
// testdata/winget-search.txt 是 2026-12-17 在一台 Windows 机器上抓的原始输出。
func TestParseWingetSearchRealOutput(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "winget-search.txt"))
	if err != nil {
		t.Fatalf("读夹具失败: %v", err)
	}
	hits := parseWingetSearch(strings.TrimPrefix(string(b), "\ufeff"))

	if len(hits) != 454 {
		t.Fatalf("解析出 %d 条，want 454", len(hits))
	}

	byName := map[string]SearchHit{}
	for _, h := range hits {
		byName[h.Name] = h
	}

	// Name 放可安装的 ID，Desc 放人类可读的显示名。
	if h, ok := byName["Git.Git"]; !ok {
		t.Error("缺少 Git.Git")
	} else if h.Desc != "Git" {
		t.Errorf("Git.Git 的显示名 = %q，want Git", h.Desc)
	}
	if _, ok := byName["XPDFF77QZ71XD0"]; !ok {
		t.Error("缺少 msstore 的 XPDFF77QZ71XD0")
	}

	// 名称里带空格时，ID 与显示名要分开（不能把名字截断或把 ID 吞进名字）。
	if h, ok := byName["xploview.xploview.wireless"]; !ok {
		t.Error("缺少 xploview.xploview.wireless")
	} else if h.Desc != "xploview wireless" {
		t.Errorf("显示名 = %q，want \"xploview wireless\"", h.Desc)
	}

	seen := map[string]bool{}
	for _, h := range hits {
		if h.Source != "winget" {
			t.Errorf("%s 的 Source = %q，want winget", h.Name, h.Source)
		}
		if strings.TrimSpace(h.Name) != h.Name || h.Name == "" {
			t.Errorf("ID 有首尾空白或为空：%q", h.Name)
		}
		if h.Name == "名称" || h.Name == "ID" {
			t.Errorf("表头被当成了包：%q", h.Name)
		}
		low := strings.ToLower(h.Name)
		if seen[low] {
			t.Errorf("重复结果：%s", h.Name)
		}
		seen[low] = true
	}
}

func TestParseWingetSearchDegenerate(t *testing.T) {
	for _, in := range []string{"", "\n", "名称  ID  版本\n", "--- --- ---\n"} {
		if hits := parseWingetSearch(in); len(hits) != 0 {
			t.Errorf("输入 %q 得到 %v，want 空", in, hits)
		}
	}
}
