package update

import (
	"net/http"
	"net/url"
	"os"
	"testing"
)

// 这个包里的下载地址都是 httptest 服务器（http://127.0.0.1:PORT），会被
// validateAssetURL 的「https + GitHub 域名」规则拦住。TestMain 里统一放开，
// 让原有的端到端测试继续走通；专门验证这条规则的 TestAssetURLValidation
// 会临时把真实实现装回去。
var realAssetURLAllowed = AssetURLAllowed

func TestMain(m *testing.M) {
	AssetURLAllowed = func(string) bool { return true }
	os.Exit(m.Run())
}

// 下载地址必须在 GitHub 的域名下，且必须是 https。
//
// 地址来自 GitHub API 的响应（browser_download_url）。正常情况下它总是
// github.com，但代码不该相信响应内容——一个被篡改的响应（账号被盗、代理
// 返回伪造 JSON）可以把下载指向任意主机。SHA256SUMS 拦不住：校验文件也来自
// 同一个响应。这是审计 SEC-06 报的那条。
func TestAssetURLValidation(t *testing.T) {
	AssetURLAllowed = realAssetURLAllowed
	defer func() { AssetURLAllowed = func(string) bool { return true } }()

	good := []string{
		"https://github.com/cgartlab/SwiftInstall/releases/download/v0.5.0/sis-windows-amd64.exe",
		"https://github.com/cgartlab/SwiftInstall/releases/download/v0.5.0/SHA256SUMS",
		"https://objects.githubusercontent.com/foo/bar",
	}
	for _, u := range good {
		if err := validateAssetURL(u); err != nil {
			t.Errorf("validateAssetURL(%q) = %v，应当放行", u, err)
		}
	}

	bad := []string{
		"https://evil.example.com/sis.exe",        // 不是 GitHub
		"https://github.com.evil.example/sis.exe", // 前缀伪装
		"http://github.com/x/sis.exe",             // 不是 https
		"https://127.0.0.1:8080/sis.exe",          // 本机服务
		"",                                        // 空
		"不是网址",                                    // 解析不出主机
	}
	for _, u := range bad {
		if err := validateAssetURL(u); err == nil {
			t.Errorf("validateAssetURL(%q) 没有报错——任意主机都能成为下载源", u)
		}
	}

	// 重定向目标也必须在 GitHub 的域名下。
	to := func(raw string) *url.URL { u, _ := url.Parse(raw); return u }
	req := func(raw string) *http.Request { return &http.Request{URL: to(raw)} }
	if err := checkRedirect(req("https://objects.githubusercontent.com/x"), nil); err != nil {
		t.Errorf("指向 githubusercontent.com 的重定向应当放行：%v", err)
	}
	if err := checkRedirect(req("https://evil.example.com/x"), nil); err == nil {
		t.Error("指向外部主机的重定向没有被拒绝")
	}
}
