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
	src := readAssetForTest(t, "cmdk.js")
	// 命令文案改成走 i18n 后，渲染处变成 `esc(c.tk ? t(c.tk) : c.t)`：静态命令取
	// i18n 文案，动态那条（「逐条决策 · <清单标题>」）仍然把标题放在 c.t 里，
	// 一样要过 esc。断言整条表达式，而不是旧的 `esc(c.t)`。
	if !strings.Contains(src, "esc(c.tk ? t(c.tk) : c.t)") {
		t.Error("cmdk.js 的命令面板没有转义标题")
	}
	// 主界面以前内联过一份副本（行为与 cmdk.js 不一致），现在只有一份：
	// 顺带确认它确实加载了共享面板，否则面板会整个消失。
	if !strings.Contains(readAssetForTest(t, "index.html"), "/cmdk.js") {
		t.Error("index.html 没有加载 /cmdk.js：命令面板会消失")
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

// 体检页的每一行都可能显示后端错误原文（winget / brew 的 stderr）。
func TestHealthRowEscapesFields(t *testing.T) {
	src := readAssetForTest(t, "health.html")
	for _, want := range []string{"${esc(label)}", "${esc(det)}", "${esc(val||", "${esc(cls)}", "${esc(mark)}"} {
		if !strings.Contains(src, want) {
			t.Errorf("health.html 的 row() 没有转义 %s", want)
		}
	}
}

// 链接 URL 光转义字符不够：esc() 不管协议，导入清单里写
// href="javascript:..." 没有任何字符需要转义，点一下就执行。
// 所以凡是把外部 URL 拼进 href 的地方，都要先过 safeHref。
func TestExternalLinksAreSchemeChecked(t *testing.T) {
	for _, page := range []string{"audit.html", "toollists.html", "swap.html", "index.html"} {
		if !strings.Contains(readAssetForTest(t, page), "safe.js") {
			t.Errorf("%s 没有加载 safe.js", page)
		}
	}
	for _, name := range []string{"audit.html", "toollists.html", "swap.html"} {
		for _, line := range strings.Split(readAssetForTest(t, name), "\n") {
			if !strings.Contains(line, `href="${esc(`) {
				continue
			}
			if !strings.Contains(line, "safeHref") {
				t.Errorf("%s 里有一处 href 只用 esc() 转义、没做协议校验：%s", name, strings.TrimSpace(line))
			}
		}
	}
}
