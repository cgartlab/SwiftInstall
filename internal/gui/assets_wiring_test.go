package gui

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 全大写标识符的「定义」与「使用」。见 TestAssetConstantsAreDefined。
var (
	constDeclRe = regexp.MustCompile(`(?m)^\s*(?:const|let|var)\s+([A-Z][A-Z0-9_]{3,})\s*=`)
	// keys.js 这类用 `window.SIS_KEYS = {...}` 挂在全局上，也算「定义」。
	windowDeclRe = regexp.MustCompile(`(?m)^\s*(?:window\.)?([A-Z][A-Z0-9_]{3,})\s*=`)
	constUseRe   = regexp.MustCompile(`\b([A-Z][A-Z0-9_]{3,})\b`)
	scriptBlock  = regexp.MustCompile(`(?s)<script[^>]*>(.*?)</script>`)
	blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	lineComment  = regexp.MustCompile(`(?m)//[^\n]*`)
	// 字符串字面量。剥掉它们，`method: "POST"` 这类就不会被当成标识符。
	strLiteral = regexp.MustCompile("`(?:[^`\\\\]|\\\\.)*`|\"(?:[^\"\\\\\\n]|\\\\.)*\"|'(?:[^'\\\\\\n]|\\\\.)*'")
	// 纯十六进制（颜色值）不是标识符。
	hexColor = regexp.MustCompile(`^[0-9A-F]+$`)
)

// jsCodeOf 取一个资源文件里的「真正会执行的 JS」：HTML 只留 <script> 块，
// 然后剥掉注释与字符串字面量。剩下的才拿去扫标识符。
func jsCodeOf(name, src string) string {
	if strings.HasSuffix(name, ".html") {
		var b strings.Builder
		for _, m := range scriptBlock.FindAllStringSubmatch(src, -1) {
			b.WriteString(m[1])
			b.WriteString("\n")
		}
		src = b.String()
	}
	src = blockComment.ReplaceAllString(src, " ")
	src = lineComment.ReplaceAllString(src, " ")
	src = strLiteral.ReplaceAllString(src, `""`)
	return src
}

// The window's confirmation dialog lives in three files that must agree: the
// markup in index.html, the styles in styles.css, and the handlers in app.js. A
// typo in any of them fails silently in the browser — the button simply does
// nothing — so the wiring is asserted here instead.

func readAsset(t *testing.T, name string) string {
	t.Helper()
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatalf("assets: %v", err)
	}
	b, err := fs.ReadFile(sub, name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

func TestConfirmDialogMarkupIsComplete(t *testing.T) {
	html := readAsset(t, "index.html")
	for _, id := range []string{
		`id="confirm"`, `id="cfTitle"`, `id="cfSub"`, `id="cfBody"`, `id="cfOk"`, `id="cfCancel"`,
	} {
		if !strings.Contains(html, id) {
			t.Errorf("index.html is missing %s — the dialog cannot open", id)
		}
	}
	// The dialog must start hidden, or it covers the app on every page load.
	if !strings.Contains(html, `id="confirm" class="overlay" hidden`) {
		t.Errorf("confirm dialog must be hidden by default")
	}
	// The progress panel's retry button must exist and start hidden: it is only
	// meaningful after a run that had failures.
	if !strings.Contains(html, `id="retryFailed" class="btn" hidden`) {
		t.Errorf("progress panel is missing a hidden retry button")
	}
}

func TestConfirmDialogHandlersAreWired(t *testing.T) {
	js := readAsset(t, "app.js")
	for _, want := range []string{
		"function askConfirm",
		"function settleConfirm",
		`$("cfOk")`,
		`$("cfCancel")`,
		"/api/plan",
		// Post-run check and retry: both are driven by fields of the done event.
		"function renderVerify",
		"d.failedIds",
		`$("retryFailed")`,
		// Focus handling: a dialog that lets Tab wander into the page behind it is
		// a modal for the eye only.
		"confirmFocusables",
		"cfReturnFocus",
		`e.key === "Tab"`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("app.js is missing %q — the confirmation would not work", want)
		}
	}
	// The install and uninstall buttons must go through the dialog, not straight
	// into a run: that was the original defect.
	if strings.Contains(js, `$("install").addEventListener("click", () => run("install"))`) {
		t.Errorf("install still runs without confirmation")
	}
	if !strings.Contains(js, "await askConfirm") {
		t.Errorf("no awaited confirmation before running")
	}
}

func TestConfirmDialogStylesExist(t *testing.T) {
	css := readAsset(t, "styles.css")
	for _, want := range []string{".panel.confirm", ".cf-body", ".cf-foot"} {
		if !strings.Contains(css, want) {
			t.Errorf("styles.css is missing %s", want)
		}
	}
}

// TestNoHardcodedPlatformWording guards a defect that shipped once: the audit page
// told Windows users they were on a Mac.
func TestNoHardcodedPlatformWording(t *testing.T) {
	for _, name := range []string{"index.html", "audit.html", "share.html", "swap.html", "toollists.html"} {
		body := readAsset(t, name)
		for _, bad := range []string{"你的 Mac", "这台 Mac", "Mac 工具"} {
			if strings.Contains(body, bad) {
				t.Errorf("%s still says %q", name, bad)
			}
		}
	}
}

// 滚动条是自绘的，且只在滚动时出现。三件事必须同时成立，缺一个就退回系统默认样式：
//  1. scroll.js 被每个页面引用（它负责加 .scrolling 类）；
//  2. styles.css 里 thumb 默认透明；
//  3. 只有 .scrolling 时才给 thumb 上色。
//
// 静态检查证明不了渲染效果，但能挡住"某人删掉一行"这种回归。
func TestAutoHideScrollbarWiring(t *testing.T) {
	pages, err := filepath.Glob("assets/*.html")
	if err != nil || len(pages) == 0 {
		t.Fatalf("找不到页面: %v", err)
	}
	for _, page := range pages {
		b, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "/scroll.js") {
			t.Errorf("%s 没有引用 scroll.js，滚动条不会自动隐藏", page)
		}
	}

	js, err := os.ReadFile("assets/scroll.js")
	if err != nil {
		t.Fatalf("缺 scroll.js: %v", err)
	}
	if !strings.Contains(string(js), "scrolling") {
		t.Error("scroll.js 没有维护 .scrolling 类")
	}

	css, err := os.ReadFile("assets/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	c := string(css)
	if !strings.Contains(c, "::-webkit-scrollbar-thumb") {
		t.Error("styles.css 没有自定义滚动条")
	}
	if !strings.Contains(c, ".scrolling::-webkit-scrollbar-thumb") {
		t.Error("styles.css 缺少滚动时才显形的规则")
	}
	// 指针悬停就让滚动条常驻，与"只在滚动时出现"不符——这条防止有人又加回去。
	if strings.Contains(c, ":hover::-webkit-scrollbar-thumb") &&
		!strings.Contains(c, "scrolling::-webkit-scrollbar-thumb:hover") {
		t.Error("滚动条不应跟随容器 hover 常驻显示")
	}
}

// 界面里引用了某个全大写常量、却没在任何资源文件里定义它——浏览器会在那一行
// 抛 ReferenceError，而表现往往是「点了没反应」：事件处理器整体不执行。
//
// 真事：给 share.html 接 i18n 时把 `t(LIC_KEY[lic] || ...)` 写进去了，却漏掉了
// `const LIC_KEY = {...}`。页面照常渲染、静态检查全过、`t("license.oss")` 也返回
// 了正确值，只有点「下载图片」时抛 `LIC_KEY is not defined`——那个按钮什么都不做。
// 是导出海报做视觉确认时才发现的。
//
// 这里只查全大写（含数字下划线、长度≥4）的标识符：这是本项目里「模块级常量」的
// 命名习惯，范围够窄，不会误伤 DOM 类型名（那些带小写）。
func TestAssetConstantsAreDefined(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("assets", "*.*js"))
	if err != nil {
		t.Fatalf("列资源失败: %v", err)
	}
	pages, err := filepath.Glob(filepath.Join("assets", "*.html"))
	if err != nil {
		t.Fatalf("列页面失败: %v", err)
	}
	files = append(files, pages...)

	defined := map[string]bool{}
	shared := map[string]bool{}
	code := map[string]string{}
	pageScope := map[string]map[string]bool{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", f, err)
		}
		js := jsCodeOf(f, string(data))
		code[f] = js
		// 共享 .js 是同一条全局链（页面按顺序 <script src> 加载），它们的定义
		// 互相可见；HTML 里的内联脚本则是各自独立的作用域。
		target := defined
		if strings.HasSuffix(f, ".js") {
			target = shared
		}
		for _, m := range constDeclRe.FindAllStringSubmatch(js, -1) {
			target[m[1]] = true
		}
		for _, m := range windowDeclRe.FindAllStringSubmatch(js, -1) {
			target[m[1]] = true
		}
	}
	// 页面能用到的 = 本页内联脚本定义的 + 共享 .js 定义的。
	for k := range shared {
		defined[k] = true
	}
	for _, f := range files {
		if !strings.HasSuffix(f, ".html") {
			continue
		}
		own := map[string]bool{}
		for _, m := range constDeclRe.FindAllStringSubmatch(code[f], -1) {
			own[m[1]] = true
		}
		for _, m := range windowDeclRe.FindAllStringSubmatch(code[f], -1) {
			own[m[1]] = true
		}
		for k := range shared {
			own[k] = true
		}
		pageScope[f] = own
	}

	// 这些不是本项目的常量，是浏览器/语言自带的名字，不参与检查。
	builtin := map[string]bool{
		"URL": true, "JSON": true, "SVG": true, "HTTP": true, "HTTPS": true,
		"CSS": true, "DOM": true, "HTML": true, "API": true, "SSE": true,
		"CTRL": true, "ESC": true, "ENTER": true, "TAB": true, "SHIFT": true,
		"ALT": true, "TODO": true, "NOTE": true, "PNG": true, "JPEG": true,
		"POST": true, "GET": true, "PUT": true, "DELETE": true, "PATCH": true,
		"CSS3": true, "UTC": true, "ID": true, "OK": true, "UUID": true,
	}

	seen := map[string]bool{}
	for f, c := range code {
		// 页面用本页作用域；共享 .js 用合并后的 defined。
		scope := defined
		if own, ok := pageScope[f]; ok {
			scope = own
		}
		if testing.Verbose() {
			var names []string
			for _, m := range constUseRe.FindAllStringSubmatch(c, -1) {
				names = append(names, m[1])
			}
			t.Logf("%s: %d 字节 JS，标识符=%v", filepath.Base(f), len(c), names)
		}
		for _, m := range constUseRe.FindAllStringSubmatch(c, -1) {
			name := m[1]
			if builtin[name] || scope[name] || seen[name] || hexColor.MatchString(name) {
				continue
			}
			seen[name] = true
			t.Errorf("%s 里用了 %s，但所有资源文件里都没有定义它——运行到那行会抛 ReferenceError",
				filepath.Base(f), name)
		}
	}
}
