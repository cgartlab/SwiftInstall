package backend

import (
	"strings"
	"testing"
)

// brew 在 Windows 的 CI 里跑不了，但它的输出怎么变成名字是纯逻辑——
// 这层以前 0% 覆盖，而「装没装 / 要不要升级」判错会直接导致重复安装或漏更新。

func TestSplitBrewLines(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"空输出", "", nil},
		{"只有换行", "\n\n", nil},
		{"单个名字无换行", "git", []string{"git"}},
		{"一行一个", "git\ncurl\n", []string{"git", "curl"}},
		{"中间有空行", "git\n\ncurl\n", []string{"git", "curl"}},
		{"CRLF", "git\r\ncurl\r\n", []string{"git", "curl"}},
		{"前后空白", "  git  \n\tcurl\t\n", []string{"git", "curl"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := splitBrewLines(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("得到 %v，want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("第 %d 个 = %q，want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestParseBrewSearch(t *testing.T) {
	t.Run("两个分节", func(t *testing.T) {
		out := "==> Formulae\ngit    git-absorb    git-annex\n==> Casks\ngitx\n"
		hits := parseBrewSearch(out)
		if len(hits) != 4 {
			t.Fatalf("得到 %d 条，want 4：%v", len(hits), hits)
		}
		want := []struct{ name, kind string }{
			{"git", "formula"}, {"git-absorb", "formula"}, {"git-annex", "formula"}, {"gitx", "cask"},
		}
		for i, w := range want {
			if hits[i].Name != w.name || hits[i].Kind != w.kind {
				t.Errorf("第 %d 条 = {%q,%q}，want {%q,%q}", i, hits[i].Name, hits[i].Kind, w.name, w.kind)
			}
			if hits[i].Source != "brew" {
				t.Errorf("第 %d 条 Source = %q，want brew", i, hits[i].Source)
			}
		}
	})

	t.Run("分节前的名字 kind 为空", func(t *testing.T) {
		hits := parseBrewSearch("git\n==> Casks\niterm2\n")
		if len(hits) != 2 {
			t.Fatalf("得到 %d 条", len(hits))
		}
		if hits[0].Kind != "" {
			t.Errorf("分节前第一条 kind = %q，want 空", hits[0].Kind)
		}
		if hits[1].Kind != "cask" {
			t.Errorf("分节后 kind = %q，want cask", hits[1].Kind)
		}
	})

	t.Run("只有 Casks 时不会串味", func(t *testing.T) {
		hits := parseBrewSearch("==> Casks\niterm2\n")
		if len(hits) != 1 || hits[0].Kind != "cask" {
			t.Errorf("得到 %v", hits)
		}
	})

	t.Run("上限 60 条", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("==> Formulae\n")
		for i := 0; i < 100; i++ {
			b.WriteString("pkg")
			b.WriteString(string(rune('a' + i%26)))
			b.WriteString(" ")
		}
		hits := parseBrewSearch(b.String())
		if len(hits) != brewSearchCap {
			t.Errorf("得到 %d 条，want %d", len(hits), brewSearchCap)
		}
	})

	t.Run("空输出", func(t *testing.T) {
		if hits := parseBrewSearch(""); hits != nil {
			t.Errorf("空输出应返回 nil，得到 %v", hits)
		}
	})

	t.Run("CRLF", func(t *testing.T) {
		hits := parseBrewSearch("==> Formulae\r\ngit\r\n")
		if len(hits) != 1 || hits[0].Name != "git" {
			t.Errorf("CRLF 解析失败：%v", hits)
		}
	})
}

// 列表与过期列表都只是「一行一个名字」，确认它们确实走同一套拆行规则。
func TestParseBrewListAndOutdated(t *testing.T) {
	if got := parseBrewList("a\nb\n"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("parseBrewList = %v", got)
	}
	if got := parseBrewOutdated("x\r\ny\r\n"); len(got) != 2 || got[0] != "x" || got[1] != "y" {
		t.Errorf("parseBrewOutdated = %v", got)
	}
}
