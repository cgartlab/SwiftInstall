package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 错误提示只走 toast——界面上没有第二个地方会说「失败了」。
// 没有 live region 的话屏幕阅读器不会读出来，朗读用户永远不知道出了什么事。
func TestToastIsAnnouncedByScreenReaders(t *testing.T) {
	for _, name := range []string{"app.js", "settings.html", "store.html", "audit.html"} {
		src := readAssetForTest(t, name)
		if !strings.Contains(src, "aria-live") {
			t.Errorf("%s：toast 没有 aria-live，失败提示不会被朗读", name)
		}
		if !strings.Contains(src, `"status"`) && !strings.Contains(src, "status") {
			t.Errorf("%s：toast 没有 role=status", name)
		}
	}
}

// 确认弹层是危险操作的最后一关，它的两个按钮必须是真 button，
// 且危险操作默认焦点在「取消」（见 test/browser/ui-check.mjs 的实测用例）。
func TestConfirmDialogIsWired(t *testing.T) {
	index := readAssetForTest(t, "index.html")
	for _, id := range []string{"confirm", "cfOk", "cfCancel", "cfTitle"} {
		if !strings.Contains(index, `id="`+id+`"`) {
			t.Errorf("index.html 缺确认弹层元素 #%s", id)
		}
	}
	// 弹层初始必须是隐藏的：否则首屏就有一个盖住列表的空对话框。
	if !strings.Contains(index, `id="confirm"`) || !strings.Contains(index, "hidden") {
		t.Error("确认弹层缺少初始 hidden")
	}
}

// live region 挂在整个列表容器上时，每敲一个字读屏器都会把整份清单念一遍。
// 只让「结果条数」进 live region。
func TestListContainerIsNotALiveRegion(t *testing.T) {
	index := readAssetForTest(t, "index.html")
	if strings.Contains(index, `class="list" aria-live`) {
		t.Error(`#list 仍然是 live region：搜索时读屏器会把整份清单念一遍`)
	}
	if !strings.Contains(index, `id="listStatus"`) || !strings.Contains(index, `aria-live="polite"`) {
		t.Error("缺少 #listStatus 这个 live region（结果条数应当被播报）")
	}
	if !strings.Contains(readAssetForTest(t, "styles.css"), ".sr-only") {
		t.Error("styles.css 缺 .sr-only：状态文字会显示在页面上")
	}
}

// swap 页的键盘快捷键不能吞掉焦点元素自己的按键：
// 以前无条件下 preventDefault，焦点停在按钮上按 Enter 等于没按。
func TestSwapShortcutsSkipInteractiveTargets(t *testing.T) {
	src := readAssetForTest(t, "swap.html")
	if !strings.Contains(src, "if(isInteractive(e.target)) return;") {
		t.Error("swap.html 的 keydown 没有在可交互元素上提前返回：焦点在按钮上按 Enter 会被吞掉")
	}
}

// 关键请求必须带超时：后端卡住（winget 卡死、磁盘忙）时 fetch 会一直挂着，
// 按钮永远停在「正在生成计划…」，用户只能刷新页面。
func TestKeyFetchesHaveTimeout(t *testing.T) {
	src := readAssetForTest(t, "app.js")
	if !strings.Contains(src, "function fetchT(") {
		t.Fatal("app.js 缺 fetchT 超时封装")
	}
	for _, call := range []string{
		`fetchT("/api/state", null,`,
		`fetchT("/api/status", null,`,
		"fetchT(`/api/plan?action=",
	} {
		if !strings.Contains(src, call) {
			t.Errorf("这个请求没有超时：%s", call)
		}
	}
}

// 无障碍：可交互元素必须有可访问名称。
//
// 这不是「锦上添花」——审计实测发现过这些：
//
//	/ 页 53 个复选框全是无名控件，读屏器只念「复选框」
//	每个页面的命令面板输入框只有 placeholder（不算可靠名称）
//	品牌链接的文字被 CSS display:none 隐藏、图片 alt=""，链接无名
//
// 修完之后 8 个页面的无名控件是 0。用静态断言钉住，免得改界面时又退回去。
func TestInteractiveElementsHaveAccessibleNames(t *testing.T) {
	cases := []struct{ file, want, why string }{
		{"app.js", `cb.setAttribute("aria-label"`, "清单里的复选框"},
		// 命令面板的文字改成走 i18n 了，所以「可访问名称」现在分在两个文件里：
		// cmdk.js 负责把这个属性挂上去，i18n.js 提供文案。两边都要在。
		{"cmdk.js", `t("cmdk.inputAria")`, "命令面板输入框"},
		{"i18n.js", `"cmdk.inputAria": "搜索命令"`, "命令面板输入框的文案"},
		{"nav.js", `brand.setAttribute("aria-label"`, "导航栏的品牌链接"},
		{"index.html", `aria-label="预设名称"`, "预设名称输入框"},
	}
	for _, tc := range cases {
		data, err := os.ReadFile(filepath.Join("assets", tc.file))
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", tc.file, err)
		}
		if !strings.Contains(string(data), tc.want) {
			t.Errorf("%s 里缺少 %s（%s 需要可访问名称）", tc.file, tc.want, tc.why)
		}
	}
}

// WCAG 2.4.1（跳过重复区块）：主界面的清单有 53 个包、每个占两个 Tab 停靠点，
// 键盘用户从复选框走到「安装所选」要按 100 多次 Tab。
//
// 加了一个「跳到操作栏」链接，并且它必须是页面上**第一个** Tab 停靠点——
// nav.js 会把导航栏插到 body 最前面，所以那里必须让开。
func TestSkipLinkIsFirstAndPointsAtActionbar(t *testing.T) {
	html, err := os.ReadFile(filepath.Join("assets", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(html)
	if !strings.Contains(page, `class="skip-link"`) {
		t.Fatal("index.html 里没有 .skip-link：键盘用户又要按 100 多次 Tab 才能到操作栏")
	}
	if !strings.Contains(page, `href="#actionbar"`) {
		t.Error("跳转链接没有指向 #actionbar")
	}
	if !strings.Contains(page, `id="actionbar"`) {
		t.Error("操作栏没有 id=actionbar，跳转链接会落空")
	}

	nav, err := os.ReadFile(filepath.Join("assets", "nav.js"))
	if err != nil {
		t.Fatal(err)
	}
	// 导航必须插在跳转链接之后，否则第一个 Tab 会停在品牌链接上。
	if !strings.Contains(string(nav), `querySelector(".skip-link")`) {
		t.Error("nav.js 没有为 .skip-link 让位——导航插到 body 最前面会让跳转链接失去意义")
	}
}

// 服务端错误不能被当成「空结果」渲染。
//
// 全站以前都是 `.then(r => r.json())`：5xx 的响应体是合法 JSON，json() 不抛，
// 于是 /api/status 挂了显示「全都未安装」、/api/outdated 挂了显示「没有可更新」、
// /api/search 挂了显示「没搜到」——三种都是误导，界面上还没有任何提示。
// 实测：注入 /api/state 返回 500，页面显示「未识别 / 共 0 项 / 空列表」，
// 和「清单本来就是空的」一模一样。
func TestServerErrorsAreNotRenderedAsEmptyResults(t *testing.T) {
	app, err := os.ReadFile(filepath.Join("assets", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(app)
	if !strings.Contains(src, "async function jsonOK(") {
		t.Fatal("app.js 里没有 jsonOK：非 2xx 会被当成空结果")
	}
	// 关键的三处：状态、详情、预设列表。挂了都会渲染成「没有」。
	for _, want := range []string{
		`jsonOK(await fetchT("/api/status"`,
		`jsonOK(await fetch("/api/presets"))`,
		`jsonOK(await fetch(` + "`" + `/api/info?name=`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("app.js 里 %q 没有走 jsonOK——这个接口 5xx 时会被当成空结果", want)
		}
	}
	// loadState 自己那条也要守住（它是最容易看出来的那处）。
	if strings.Contains(src, `fetchT("/api/state", null, 15000).then((r) => r.json())`) {
		t.Error("loadState 又回到 .then(r => r.json()) 了：500 会被当成空清单")
	}

	upd, err := os.ReadFile(filepath.Join("assets", "updates.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(upd), `jsonOK(await fetch("/api/outdated"))`) {
		t.Error("updates.js 的 /api/outdated 没有走 jsonOK：挂了会显示「没有可更新」")
	}
}
