package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newMock returns a local OpenAI-compatible server returning a canned reply.
func newMock(t *testing.T, status int, content string, hdr *http.Header) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hdr != nil {
			*hdr = r.Header.Clone()
		}
		if status != http.StatusOK {
			w.WriteHeader(status)
			_, _ = w.Write([]byte("nope"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, content)
	}))
}

func clientFor(url string) *Client {
	return NewClient(&Config{BaseURL: url, APIKey: "sk-test-key", Model: "m"})
}

func TestChat_ParsesResponse(t *testing.T) {
	var hdr http.Header
	srv := newMock(t, http.StatusOK, "  hello  ", &hdr)
	defer srv.Close()

	out, err := clientFor(srv.URL).Chat(context.Background(), "sys", "usr")
	if err != nil {
		t.Fatal(err)
	}
	if out != "hello" {
		t.Errorf("out = %q, want hello (trimmed)", out)
	}
	if !strings.HasPrefix(hdr.Get("Authorization"), "Bearer ") {
		t.Errorf("missing bearer auth header: %q", hdr.Get("Authorization"))
	}
}

func TestChat_HTTPError(t *testing.T) {
	srv := newMock(t, http.StatusUnauthorized, "", nil)
	defer srv.Close()
	_, err := clientFor(srv.URL).Chat(context.Background(), "s", "u")
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("want HTTP 401 error, got %v", err)
	}
}

func TestChat_EmptyChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[]}`))
	}))
	defer srv.Close()
	if _, err := clientFor(srv.URL).Chat(context.Background(), "s", "u"); err == nil {
		t.Fatal("expected empty-response error")
	}
}

func TestComplete(t *testing.T) {
	srv := newMock(t, http.StatusOK, "答案", nil)
	defer srv.Close()
	out, err := clientFor(srv.URL).Complete(context.Background(), "q")
	if err != nil || out != "答案" {
		t.Fatalf("Complete = %q, %v", out, err)
	}
}

func TestConfig_ConfiguredAndMask(t *testing.T) {
	var nilCfg *Config
	if nilCfg.Configured() {
		t.Error("nil config should not be configured")
	}
	c := &Config{BaseURL: "https://x/v1", APIKey: "sk-abcdefghij", Model: "m"}
	if !c.Configured() {
		t.Error("should be configured")
	}
	m := c.MaskedKey()
	if !strings.HasPrefix(m, "sk-a") || !strings.HasSuffix(m, "ghij") || !strings.Contains(m, "•") {
		t.Errorf("masked = %q", m)
	}
}

// 状态码要翻成「该怎么办」。以前只有「LLM 返回 HTTP 401: nope」，
// 用户得自己去搜 401 是什么意思。
func TestCompleteHTTPStatusHints(t *testing.T) {
	cases := []struct {
		status int
		want   string
	}{
		{http.StatusUnauthorized, "api-key 不对或已失效"},
		{http.StatusForbidden, "api-key 不对或已失效"},
		{http.StatusNotFound, "检查 base-url 是否少写或多写了 /v1"},
		{http.StatusTooManyRequests, "请求太频繁或额度用完"},
		{http.StatusBadRequest, "模型名不存在或不支持 chat 接口"},
	}
	for _, tc := range cases {
		srv := newMock(t, tc.status, "", nil)
		_, err := clientFor(srv.URL).Complete(context.Background(), "hi")
		srv.Close()
		if err == nil {
			t.Fatalf("HTTP %d 应当报错", tc.status)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("HTTP %d 的提示缺 %q：%v", tc.status, tc.want, err)
		}
	}
}

// 网络层错误要翻成一句人话：原文里地址、方法、系统调用混在一起，读不出重点。
func TestNetErrText(t *testing.T) {
	cases := map[string]string{
		`Post "http://x": dial tcp 127.0.0.1:9: connectex: No connection could be made`: "连接被拒绝",
		"dial tcp: lookup nope: no such host":                                           "域名解析失败",
		"dial tcp: i/o timeout":                                                         "连接超时",
		"x509: certificate has expired":                                                 "TLS 证书校验失败",
		"read: EOF":                                                                     "连接被对方断开",
	}
	for in, want := range cases {
		if got := netErrText(errors.New(in)); !strings.Contains(got, want) {
			t.Errorf("netErrText(%q) = %q，want 含 %q", in, got, want)
		}
	}
	// 认不出来的错误原样返回，不要吞掉信息。
	if got := netErrText(errors.New("some other failure")); got != "some other failure" {
		t.Errorf("未知错误应原样返回，得到 %q", got)
	}
}
