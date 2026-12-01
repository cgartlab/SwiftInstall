package desktop

import "testing"

func TestWebView2InstalledOnThisMachine(t *testing.T) {
	if !webView2Installed() {
		t.Log("本机未检测到 WebView2 —— 如果你的窗口能开，说明检测有误")
	} else {
		t.Log("检测到 WebView2")
	}
}
