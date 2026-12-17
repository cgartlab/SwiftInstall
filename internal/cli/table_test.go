package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
)

// internal/cli 里不该再出现 text/tabwriter。
//
// 它按 rune 数补齐，而中文在终端里占两列，结果就是表头与数据行错列。实测过三处：
//
//	sis guide --list      表头箭头在第 18 列、数据行在第 17 列
//	sis toollist list     表头「标题」在第 24 列、数据行在第 46 列
//	sis audit             「建议补充」表里 Bitwarden 那行的次列比其余右移 3 列
//
// 统一改用 formatDisplayTable（table.go，按 runewidth 的显示宽度对齐）。
func TestNoTabwriterInCLI(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if strings.Contains(line, "text/tabwriter") || strings.Contains(line, "tabwriter.NewWriter") {
				t.Errorf("%s:%d 还在用 tabwriter（按 rune 补齐，中文会错列）：%s",
					name, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// padDisplay 必须按显示列补齐，不是按 rune 数。
//
// 以前三处直接写 `%-28s` / `%-30s`，中文名字每多一个汉字就少补一列。实测
// `sis list` 的 ID 列在按 rune 补齐时落在 6 个不同位置（35/37/38/39/40/41），
// 改用 padDisplay 后全部落在第 35 列。
func TestPadDisplayCountsCJKAsTwoColumns(t *testing.T) {
	cases := []struct {
		s    string
		want int // 补齐后的显示宽度
	}{
		{"iCloud", 28}, // ASCII：6 + 22 空格
		{"网易云音乐", 28},  // 5 汉字 = 10 列 + 18 空格
		{"剪映专业版", 28},  // 同上
		{"a网易b", 28},   // 混合
		{"这个名字已经超过二十八列了所以不补", 34}, // 超宽：原样返回
	}
	for _, c := range cases {
		got := padDisplay(c.s, 28)
		if w := runewidth.StringWidth(got); w != c.want {
			t.Errorf("padDisplay(%q, 28) 显示宽度 = %d, want %d", c.s, w, c.want)
		}
		if !strings.HasPrefix(got, c.s) {
			t.Errorf("padDisplay(%q) 改动了原内容：%q", c.s, got)
		}
	}
}
