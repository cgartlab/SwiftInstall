package cli

import (
	"os"
	"strings"
	"testing"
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
