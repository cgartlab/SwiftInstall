package pkgmeta

import "testing"

func TestLookupIsCaseInsensitive(t *testing.T) {
	// winget 报 calibre.calibre，清单写 Calibre.Calibre，两边都得查到同一条。
	low, okLow := Lookup("calibre.calibre")
	mixed, okMixed := Lookup("Calibre.Calibre")
	if !okLow || !okMixed {
		t.Fatalf("应能查到 calibre：low=%v mixed=%v", okLow, okMixed)
	}
	if low != mixed {
		t.Errorf("大小写不同的 ID 应命中同一条：%+v vs %+v", low, mixed)
	}
	if low.Name == "" || low.Purpose == "" {
		t.Errorf("calibre 条目缺少名字或用途：%+v", low)
	}
}

func TestLookupMiss(t *testing.T) {
	if _, ok := Lookup("不存在的包.真的不存在"); ok {
		t.Error("未知 ID 不应命中")
	}
	if _, ok := Lookup("   "); ok {
		t.Error("空 ID 不应命中")
	}
}

// 未知包也必须有一个像样的名字，不能把 Git.Git 这种 ID 直接甩给用户。
func TestDeriveName(t *testing.T) {
	cases := map[string]string{
		"Git.Git":                          "Git",
		"Microsoft.VisualStudioCode":       "Visual Studio Code",
		"Zhongyang219.TrafficMonitor.Full": "Traffic Monitor",
		"JanDeDobbeleer.OhMyPosh":          "Oh My Posh",
		"Nepnep.Neofetch-Win":              "Neofetch Win",
		"FinalWire.AIDA64.Extreme":         "AIDA64",
		"owner/repo":                       "repo",
		"Some.Publisher.Thing.Community":   "Thing",
	}
	for id, want := range cases {
		if got := DeriveName(id); got != want {
			t.Errorf("DeriveName(%q) = %q，期望 %q", id, got, want)
		}
	}
}

func TestDisplayPrefersSeedOverDerivation(t *testing.T) {
	// 内置表里的名字是校对过的（微信 / 网易云音乐），不能被推导规则覆盖。
	if got := Display("Tencent.WeChat.Universal"); got != "微信" {
		t.Errorf("Display(Tencent.WeChat.Universal) = %q，期望 微信", got)
	}
	// 未知包走推导。
	if got := Display("Some.Unknown-Widget"); got == "Some.Unknown-Widget" {
		t.Errorf("未知包应被推导成可读名字，得到原始 ID")
	}
}

func TestPurposeNonEmptyForKnownPackages(t *testing.T) {
	// 抽查几个高频包，用途必须是中文且讲人话（至少要包含汉字）。
	for _, id := range []string{"Git.Git", "Microsoft.VisualStudioCode", "voidtools.Everything", "7zip.7zip"} {
		p := Purpose(id)
		if p == "" {
			t.Errorf("%s 缺少用途说明", id)
			continue
		}
		if !hasHan(p) {
			t.Errorf("%s 的用途不是中文：%q", id, p)
		}
	}
}

func hasHan(s string) bool {
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}
