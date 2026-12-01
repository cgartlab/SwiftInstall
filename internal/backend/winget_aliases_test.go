package backend

import "testing"

// Office 在 winget list 里是 ARP 条目，按 ID 匹配不到；别名要能把它补回来。
func TestApplyInstalledAliasesOffice(t *testing.T) {
	set := map[string]bool{
		`arp\machine\x64\o365proplusretail - zh-cn`: true,
		"git.git": true,
	}
	applyInstalledAliases(set)
	if !set["microsoft.office"] {
		t.Fatalf("装了 365 应推出 Microsoft.Office 已装，得到 %v", set)
	}
}

// 没装就不能补：别名宁可漏报，也不能把没装的软件说成已装。
func TestApplyInstalledAliasesNoFalsePositive(t *testing.T) {
	set := map[string]bool{"git.git": true}
	applyInstalledAliases(set)
	if set["microsoft.office"] {
		t.Fatalf("没有 Office 的 ARP 条目却标成已装：%v", set)
	}
}

// 已经按 ID 命中时不该被别名影响。
func TestApplyInstalledAliasesKeepsExact(t *testing.T) {
	set := map[string]bool{"microsoft.office": true}
	applyInstalledAliases(set)
	if !set["microsoft.office"] {
		t.Fatal("精确命中的条目不该被删掉")
	}
}

func TestAliasMatches(t *testing.T) {
	set := map[string]bool{"arp\\machine\\x64\\o365proplusretail": true}
	if !aliasMatches(set, []string{"o365proplusretail"}) {
		t.Error("应匹配到 ARP 条目")
	}
	if aliasMatches(set, []string{"officemachine"}) {
		t.Error("不该匹配不存在的子串")
	}
}
