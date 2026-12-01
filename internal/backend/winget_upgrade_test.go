package backend

import (
	"strings"
	"testing"
)

// 真实 `winget upgrade` 的中文表头输出（Windows 中文系统）。列位解析错了，
// 界面上就只剩软件名、没有「从什么版本到什么版本」。
func TestParseWingetUpgradeDetailed(t *testing.T) {
	out := strings.Join([]string{
		"名称                                                         ID                           版本          可用          源",
		"----------------------------------------------------------------------------------------------------------------------------",
		"7-Zip 26.03 (x64 edition)                                    7zip.7zip                    26.03.00.0    26.06         winget",
		"Git                                                          Git.Git                      2.55.0        2.56.1        winget",
		"DiskGenius V5.6.1                                            Eassos.DiskGenius            Unknown       6.3.0         winget",
		"",
	}, "\r\n")

	got := parseWingetUpgradeDetailed(out)
	if len(got) != 3 {
		t.Fatalf("解析出 %d 条，期望 3 条: %+v", len(got), got)
	}
	want := []OutdatedEntry{
		{ID: "7zip.7zip", Name: "7-Zip 26.03 (x64 edition)", Version: "26.03.00.0", Available: "26.06"},
		{ID: "Git.Git", Name: "Git", Version: "2.55.0", Available: "2.56.1"},
		{ID: "Eassos.DiskGenius", Name: "DiskGenius V5.6.1", Version: "Unknown", Available: "6.3.0"},
	}
	for i := range want {
		if got[i].ID != want[i].ID {
			t.Errorf("[%d] ID = %q，期望 %q", i, got[i].ID, want[i].ID)
		}
		if got[i].Version != want[i].Version {
			t.Errorf("[%d] %s 当前版本 = %q，期望 %q", i, got[i].ID, got[i].Version, want[i].Version)
		}
		if got[i].Available != want[i].Available {
			t.Errorf("[%d] %s 可用版本 = %q，期望 %q", i, got[i].ID, got[i].Available, want[i].Available)
		}
	}
}

// 没有可升级项时不能返回垃圾条目。
func TestParseWingetUpgradeDetailedEmpty(t *testing.T) {
	out := strings.Join([]string{
		"名称   ID  版本  可用  源",
		"--------------------------------",
		"",
	}, "\r\n")
	if got := parseWingetUpgradeDetailed(out); len(got) != 0 {
		t.Errorf("期望 0 条，得到 %+v", got)
	}
}
