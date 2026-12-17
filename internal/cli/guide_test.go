package cli

import (
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
)

// 表格必须按**显示宽度**对齐，不是按 rune 数。
//
// 中文在终端里占两列。以前用 text/tabwriter，它按 rune 补齐：表头「从」是
// 1 rune / 2 列，数据行「Adobe Photoshop」是 15 rune / 15 列，于是表头的箭头
// 比数据行右移一列。实测过：表头箭头在第 18 列、数据行在第 17 列。
func TestFormatDisplayTableAlignsByDisplayWidth(t *testing.T) {
	lines := formatDisplayTable([][]string{
		{"从", "→ 到", "许可", "含指导"},
		{"WinRAR", "→ 7-Zip", "开源", "✓"},
		{"Adobe Photoshop", "→ GIMP", "开源", "✓"},
	})
	if len(lines) != 3 {
		t.Fatalf("行数 = %d, want 3", len(lines))
	}

	// 每一列的内容在各行里必须从同一个显示列开始。
	colStart := func(line, marker string) int {
		i := strings.Index(line, marker)
		if i < 0 {
			t.Fatalf("行里找不到 %q：%q", marker, line)
		}
		return runewidth.StringWidth(line[:i])
	}
	cols := [][2]string{
		{"→", "→"},   // 第二列：每行都以箭头开头
		{"许可", "开源"}, // 第三列
		{"含指导", "✓"}, // 第四列
	}
	lines3 := [][2]string{
		{lines[0], lines[1]},
		{lines[0], lines[2]},
		{lines[1], lines[2]},
	}
	for _, pair := range lines3 {
		for _, c := range cols {
			// 两行里各自用哪个标记：表头用第一个，数据行用第二个。
			m1, m2 := c[0], c[1]
			if strings.Contains(pair[0], m2) && !strings.Contains(pair[0], m1) {
				m1 = m2
			}
			if strings.Contains(pair[1], m1) && !strings.Contains(pair[1], m2) {
				m2 = m1
			}
			got1, got2 := colStart(pair[0], m1), colStart(pair[1], m2)
			if got1 != got2 {
				t.Errorf("列 %q 没对齐：%q 在第 %d 列，%q 在第 %d 列\n  行1: %q\n  行2: %q",
					c[1], m1, got1, m2, got2, pair[0], pair[1])
			}
		}
	}
}
