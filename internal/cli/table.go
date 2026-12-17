package cli

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

// formatDisplayTable 按**显示宽度**把若干行对齐成文本。
//
// 不能用 text/tabwriter：它按 rune 数补齐，而中文在终端里占两列。
//
//	表头「从」= 1 rune / 2 列，数据行「Adobe Photoshop」= 15 rune / 15 列
//	→ 表头的箭头被补到第 18 列，数据行在第 17 列
//	表头「软件清单 id」与数据行「windows-essentials」差得更远（24 列 vs 46 列）
//
// 实测过这两处。这里改用 runewidth.StringWidth 量宽度（仓库里 terminal.go
// 也用它），再手动补空格。
func formatDisplayTable(table [][]string) []string {
	if len(table) == 0 {
		return nil
	}
	const gap = 2
	widths := make([]int, len(table[0]))
	for _, row := range table {
		for i, cell := range row {
			if i < len(widths) {
				if w := runewidth.StringWidth(cell); w > widths[i] {
					widths[i] = w
				}
			}
		}
	}
	lines := make([]string, 0, len(table))
	for _, row := range table {
		var b strings.Builder
		for i, cell := range row {
			b.WriteString(cell)
			if i < len(row)-1 && i < len(widths) {
				b.WriteString(strings.Repeat(" ", widths[i]-runewidth.StringWidth(cell)+gap))
			}
		}
		lines = append(lines, b.String())
	}
	return lines
}
