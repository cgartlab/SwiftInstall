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

// winget 的列宽按显示宽度算，真实输出里有两类畸形行。以前按列位置取，
// 前者得到空版本号、后者把「版本+可用+源」当成一个版本号塞进 version。
// 界面「更新」列表因此显示不出「当前 → 可用」。
func TestParseWingetUpgradeDetailedColumnOverflow(t *testing.T) {
	const out = "名称  ID  版本  可用  源\n" +
		"----  --  ----  ----  --\n" +
		// 名称 + ID + 当前版本 挤进一格
		"Microsoft Visual C++ v14 Redistributable (x64) - 14.51.36247 Microsoft.VCRedist.2015+.x64 14.51.36247.0   14.52.37029.0   winget\n" +
		// 版本 + 可用 + 源 挤进一格
		"Outlook for Windows                                          Microsoft.Outlook            1.2026.1103.200 1.2026.1201.200 winget\n" +
		// 正常行
		"7-Zip 26.03 (x64 edition)    7zip.7zip    26.03.00.0    26.06    winget\n" +
		"39 升级可用。\n"

	got := parseWingetUpgradeDetailed(out)
	if len(got) != 3 {
		t.Fatalf("解析出 %d 条，want 3：%+v", len(got), got)
	}
	want := []struct{ id, name, version, available string }{
		{"Microsoft.VCRedist.2015+.x64", "Microsoft Visual C++ v14 Redistributable (x64) - 14.51.36247", "14.51.36247.0", "14.52.37029.0"},
		{"Microsoft.Outlook", "Outlook for Windows", "1.2026.1103.200", "1.2026.1201.200"},
		{"7zip.7zip", "7-Zip 26.03 (x64 edition)", "26.03.00.0", "26.06"},
	}
	for i, w := range want {
		if got[i].ID != w.id || got[i].Name != w.name || got[i].Version != w.version || got[i].Available != w.available {
			t.Errorf("第 %d 条 = {id:%q name:%q ver:%q avail:%q}\n      want {id:%q name:%q ver:%q avail:%q}",
				i, got[i].ID, got[i].Name, got[i].Version, got[i].Available, w.id, w.name, w.version, w.available)
		}
	}
}

// 两份解析器必须给出同一个答案：以前 ID-only 那份修好了、带版本那份没修。
func TestParseWingetUpgradeMatchesDetailed(t *testing.T) {
	const out = "Microsoft Visual C++ v14 Redistributable (x64) - 14.51.36247 Microsoft.VCRedist.2015+.x64 14.51.36247.0   14.52.37029.0   winget\n" +
		"7-Zip 26.03 (x64 edition)    7zip.7zip    26.03.00.0    26.06    winget\n"
	ids := parseWingetUpgrade(out)
	entries := parseWingetUpgradeDetailed(out)
	if len(ids) != len(entries) {
		t.Fatalf("两个解析器条数不一致：ids=%d entries=%d", len(ids), len(entries))
	}
	for i := range ids {
		if ids[i] != entries[i].ID {
			t.Errorf("第 %d 条 ID 不一致：%q vs %q", i, ids[i], entries[i].ID)
		}
	}
}
