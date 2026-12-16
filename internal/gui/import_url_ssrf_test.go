package gui

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// 这个接口的输入来自网页（sis:// 一键导入），不能让一个链接把本机变成
// 内网探测器，也不能让一次重定向绕开检查。

func TestIsPrivateIP(t *testing.T) {
	private := []string{
		"127.0.0.1", "127.255.255.254", "::1", "::", "0.0.0.0",
		"10.1.2.3", "172.16.0.1", "172.31.255.255", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "100.127.255.255",
		"fe80::1", "fc00::1", "fd12::1", "224.0.0.1", "192.0.0.1",
	}
	for _, s := range private {
		if !isPrivateIP(net.ParseIP(s)) {
			t.Errorf("%s 应当被判定为内网/保留地址", s)
		}
	}
	public := []string{"8.8.8.8", "1.1.1.1", "172.32.0.1", "100.128.0.1", "2606:4700::1111"}
	for _, s := range public {
		if isPrivateIP(net.ParseIP(s)) {
			t.Errorf("%s 是公网地址，不该被拦", s)
		}
	}
	if !isPrivateIP(nil) {
		t.Error("解析不出 IP 时应当按不安全处理")
	}
}

// url.Hostname() 会去掉方括号，所以 ::1 那一条必须按无括号的写法比对——
// 以前写 "[::1]" 是死代码，IPv6 回环一直被放行。
func TestIsPrivateHost(t *testing.T) {
	for _, h := range []string{
		"localhost", "foo.localhost", "printer.local", "",
		"127.0.0.1", "10.0.0.1", "192.168.1.1", "169.254.169.254",
		"0.0.0.0", "::", "::1", "172.16.0.1", "172.31.9.9",
	} {
		if !isPrivateHost(h) {
			t.Errorf("%q 应当被拦", h)
		}
	}
	for _, h := range []string{"example.com", "raw.githubusercontent.com", "8.8.8.8", "172.32.0.1"} {
		if isPrivateHost(h) {
			t.Errorf("%q 是公网主机，不该被拦", h)
		}
	}
}

// 拨号前按真实 IP 复查：这是挡 DNS rebinding 的那道。
func TestImportClientRejectsLoopbackDial(t *testing.T) {
	_, err := importHTTPClient().Get("https://127.0.0.1:9/list.yaml")
	if err == nil {
		t.Fatal("连回环地址竟然成功了")
	}
	if !strings.Contains(err.Error(), "内网地址") {
		t.Fatalf("错误信息没有说明原因：%v", err)
	}
}

// 重定向要逐跳复查，否则一个 302 就能把请求送到内网。
func TestImportClientRedirectChecks(t *testing.T) {
	client := importHTTPClient()
	cases := []struct {
		name    string
		target  string
		wantErr string
	}{
		{"降到 http", "http://example.com/x", "https"},
		{"指向回环", "https://127.0.0.1/x", "内网"},
		{"指向内网", "https://192.168.1.5/x", "内网"},
		{"指向元数据", "https://169.254.169.254/latest/meta-data/", "内网"},
	}
	for _, tc := range cases {
		u, err := url.Parse(tc.target)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		req := &http.Request{URL: u}
		err = client.CheckRedirect(req, []*http.Request{{URL: mustURL(t, "https://example.com/")}})
		if err == nil {
			t.Errorf("%s：重定向到 %s 没有被拦", tc.name, tc.target)
			continue
		}
		if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s：错误信息 %q 里没有 %q", tc.name, err.Error(), tc.wantErr)
		}
	}
	// 公网 https 重定向仍然要放行。
	req := &http.Request{URL: mustURL(t, "https://cdn.example.com/list.yaml")}
	if err := client.CheckRedirect(req, []*http.Request{{URL: mustURL(t, "https://example.com/")}}); err != nil {
		t.Fatalf("公网 https 重定向被误拦：%v", err)
	}
	// 跳数上限。
	via := make([]*http.Request, 5)
	for i := range via {
		via[i] = &http.Request{URL: mustURL(t, "https://example.com/")}
	}
	if err := client.CheckRedirect(&http.Request{URL: mustURL(t, "https://example.com/")}, via); err == nil {
		t.Error("超过 5 跳没有拦")
	}
}

// 接口层：内网地址与 http 链接必须在发请求之前就被拒。
func TestImportURLHandlerRejectsUnsafeTargets(t *testing.T) {
	h, err := NewHandler(Options{})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	cases := []struct{ url, want string }{
		{"http://example.com/list.yaml", "https"},
		{"https://127.0.0.1/list.yaml", "内网"},
		{"https://localhost/list.yaml", "内网"},
		{"https://[::1]/list.yaml", "内网"},
		{"https://169.254.169.254/latest/meta-data/", "内网"},
		{"file:///etc/passwd", "https"},
	}
	for _, tc := range cases {
		body := `{"url":"` + tc.url + `"}`
		rec := postJSONBody(h, "/api/toollist/import-url", body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s：status=%d，want 400（body=%s）", tc.url, rec.Code, rec.Body.String())
			continue
		}
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s：错误信息里没有 %q：%s", tc.url, tc.want, rec.Body.String())
		}
	}
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("解析 %s: %v", raw, err)
	}
	return u
}

func postJSONBody(h http.Handler, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	req.Host = "127.0.0.1"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
