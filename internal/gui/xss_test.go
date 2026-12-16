package gui

import (
	"strings"
	"testing"
)

// 导入的清单（/api/toollist/import-url、sis://import）可以带任意 title 与
// license，而这些值会进 innerHTML。攻击上下文就是应用自身源——能读 LLM Key、
// 能调 /api/run 装包。
//
// `LIC[x] || y` 这种写法里，LIC 那张表是常量（安全），|| 右边才是清单里的字。
// share.html 一直是对的，其余四处曾经漏了 esc()。
func TestLicenseFallbackIsEscaped(t *testing.T) {
	bad := []string{
		`${LIC[r.license]||r.license}`,
		`${LIC[a.license]||a.license}`,
		`${LIC[it.license]||it.license}`,
		`${LIC[eq.to.license]||eq.to.license}`,
	}
	for _, name := range []string{"audit.html", "toollists.html", "share.html", "store.html", "swap.html"} {
		src := readAssetForTest(t, name)
		for _, b := range bad {
			if strings.Contains(src, b) {
				t.Errorf("%s 里还有未转义的 %s", name, b)
			}
		}
	}
}

// 命令面板的「逐条决策 · <清单标题>」来自导入清单，拼进 innerHTML 前必须转义。
func TestCommandPaletteEscapesImportedTitles(t *testing.T) {
	for _, name := range []string{"cmdk.js", "index.html"} {
		src := readAssetForTest(t, name)
		if !strings.Contains(src, "esc(c.t)") {
			t.Errorf("%s 的命令面板没有转义标题", name)
		}
	}
}

// /api/info 回显的版本号、更新时间、包 ID 都是外部数据。
func TestDetailPanelEscapesServerValues(t *testing.T) {
	src := readAssetForTest(t, "app.js")
	for _, want := range []string{"esc(r.version)", "esc(r.updated)", "esc(r.id || p.id)", "esc(u.date)"} {
		if !strings.Contains(src, want) {
			t.Errorf("app.js 详情面板缺 %s", want)
		}
	}
}
