package gui

import (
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
