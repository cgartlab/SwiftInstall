package gui

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

var paletteDecl = regexp.MustCompile(`--([a-z0-9-]+)\s*:\s*(#[0-9A-Fa-f]{6})`)

// canonicalPalette 收集 styles.css 里每个 token 出现过的所有取值（亮色 + 暗色）。
func canonicalPalette(t *testing.T) map[string]map[string]bool {
	t.Helper()
	out := map[string]map[string]bool{}
	for _, m := range paletteDecl.FindAllStringSubmatch(readAssetForTest(t, "styles.css"), -1) {
		name, val := strings.ToLower(m[1]), strings.ToUpper(m[2])
		if out[name] == nil {
			out[name] = map[string]bool{}
		}
		out[name][val] = true
	}
	return out
}

func sortedValues(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

// 五个子页面各自带一份内联调色板，styles.css 里是共享的那份。历史上它们漂过：
// 改对比度时主样式表改了、子页面没跟上，同一种文字在两个页面是两种颜色。
//
// 这条测试不要求合并（合并是另一件事），只钉住「值必须来自同一套」——
// 一旦有人只改一边，这里会红。
func TestPagePalettesMatchStylesCSS(t *testing.T) {
	canonical := canonicalPalette(t)
	// 子页面用 --card，主样式表用 --panel，是同一个东西的两个名字。
	alias := map[string]string{"card": "panel"}
	required := []string{"paper", "ink", "muted", "faint", "line"}

	for _, page := range []string{"audit.html", "health.html", "share.html", "swap.html", "toollists.html"} {
		src := readAssetForTest(t, page)
		seen := map[string]bool{}
		for _, m := range paletteDecl.FindAllStringSubmatch(src, -1) {
			name, val := strings.ToLower(m[1]), strings.ToUpper(m[2])
			if canon, ok := alias[name]; ok {
				name = canon
			}
			allowed, tracked := canonical[name]
			if !tracked {
				continue // 页面自己的局部变量，不参与比较
			}
			seen[name] = true
			if !allowed[val] {
				t.Errorf("%s: --%s = %s，不在 styles.css 的取值里 %v",
					page, name, val, sortedValues(allowed))
			}
		}
		// 引了 /styles.css 的页面只覆盖一部分 token，其余从主样式表继承——
		// 这种页面只检查「声明了的值有没有漂」。没引主样式表的页面必须自带全套，
		// 否则 var(--x) 会解析成空，颜色直接失效。
		if strings.Contains(src, "/styles.css") {
			continue
		}
		for _, must := range required {
			if !seen[must] {
				t.Errorf("%s 没有声明 --%s，也没引 /styles.css：这个 token 会解析成空", page, must)
			}
		}
	}
}
