package gui

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
