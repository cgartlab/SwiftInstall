package toollist

import "testing"

// 这条测试兜的是"承诺"而不是"格式"：
// 删掉整个 playbook 块时，verify 与 lint 都只看 Playbook != nil，会一起变绿。
// 所以必须显式断言"哪些平替组必须有迁移指导"。
func TestBuiltinPlaybookCoverage(t *testing.T) {
	names, err := EmbeddedNames()
	if err != nil {
		t.Fatal(err)
	}
	total, withPB := 0, 0
	for _, n := range names {
		c, err := LoadBuiltinNamed(n)
		if err != nil {
			t.Fatalf("加载 %s 失败: %v", n, err)
		}
		for i := range c.Equivalences {
			total++
			if c.Equivalences[i].Playbook != nil {
				withPB++
				continue
			}
			t.Errorf("%s equivalences[%d] %v → %s 缺少 playbook", c.ID, i, c.Equivalences[i].From, c.Equivalences[i].To.Name)
		}
	}
	if total == 0 {
		t.Fatal("没有找到任何平替组，测试本身失效")
	}
	if withPB != total {
		t.Fatalf("playbook 覆盖 %d/%d，应当全覆盖", withPB, total)
	}
}

// Windows 清单是本轮重点，额外锁死组数，防止"删到只剩几组"也算通过。
func TestWindowsPlaybookGroups(t *testing.T) {
	c, err := LoadBuiltinNamedFor("windows-essentials", PlatformWindows)
	if err != nil {
		t.Fatal(err)
	}
	const want = 8
	if len(c.Equivalences) != want {
		t.Fatalf("windows-essentials 平替组 %d，期望 %d（若确实增减请同步本测试与文档）", len(c.Equivalences), want)
	}
	for i := range c.Equivalences {
		if c.Equivalences[i].Playbook == nil {
			t.Errorf("第 %d 组 %v 缺 playbook", i, c.Equivalences[i].From)
		}
	}
}
