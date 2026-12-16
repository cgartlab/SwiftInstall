package backend

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 用真实 `winget upgrade` 的输出做夹具：解析器对表格列宽、中文名称、
// 结尾统计行都很敏感，构造出来的假输出测不出真实情况。
//
// testdata/winget-upgrade.txt 是 2026-12-17 在一台 Windows 机器上抓的
// 原始输出（39 行可升级）。换夹具时一起更新断言里的条数。
func TestParseWingetUpgradeRealOutput(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "winget-upgrade.txt"))
	if err != nil {
		t.Fatalf("读夹具失败: %v", err)
	}
	out := strings.TrimPrefix(string(b), "\ufeff")

	ids := parseWingetUpgrade(out)
	if len(ids) != 39 {
		t.Fatalf("解析出 %d 个 ID，want 39\n%v", len(ids), ids)
	}

	want := []string{"7zip.7zip", "Google.PlatformTools", "Tencent.WeChat.Universal", "NetEase.CloudMusic"}
	for _, w := range want {
		found := false
		for _, id := range ids {
			if id == w {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("缺少 %s（实际 %v）", w, ids)
		}
	}

	seen := map[string]bool{}
	for _, id := range ids {
		if strings.TrimSpace(id) != id || id == "" {
			t.Errorf("ID 有首尾空白或为空：%q", id)
		}
		if id == "39" || id == "源" || id == "ID" {
			t.Errorf("表头或统计行被当成了包 ID：%q", id)
		}
		low := strings.ToLower(id)
		if seen[low] {
			t.Errorf("重复 ID：%s", id)
		}
		seen[low] = true
	}
}

// 统计行没有 ID 单元格，不能被解析成包。
func TestParseWingetUpgradeSkipsSummary(t *testing.T) {
	out := "名称    ID    版本    可用    源\n" +
		"------  ----  ------  -----  ----\n" +
		"Git     Git.Git  2.40  2.42  winget\n" +
		"1 升级可用。\n"
	ids := parseWingetUpgrade(out)
	if len(ids) != 1 || ids[0] != "Git.Git" {
		t.Errorf("得到 %v，want [Git.Git]", ids)
	}
}

// 空输出不能 panic，也不能编出 ID。
func TestParseWingetUpgradeEmpty(t *testing.T) {
	for _, in := range []string{"", "\n", "   \n\n", "名称\n"} {
		if ids := parseWingetUpgrade(in); len(ids) != 0 {
			t.Errorf("输入 %q 得到 %v，want 空", in, ids)
		}
	}
}
