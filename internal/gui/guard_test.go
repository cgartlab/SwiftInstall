package gui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// countingBackend records whether anything was actually asked to install.
// The guard tests below are about requests that must never reach this far.
type countingBackend struct {
	installs atomic.Int32
}

func (c *countingBackend) Name() string  { return "counting" }
func (c *countingBackend) Detect() error { return nil }

func (c *countingBackend) IsInstalled(context.Context, string) (bool, error) { return false, nil }

func (c *countingBackend) Install(context.Context, string, backend.InstallOptions) (*backend.Output, error) {
	c.installs.Add(1)
	return &backend.Output{}, nil
}

func (c *countingBackend) Uninstall(context.Context, string) (*backend.Output, error) {
	return &backend.Output{}, nil
}

// guardedServer builds the real handler (guard included) over a backend that
// only counts calls.
func guardedServer(t *testing.T, embedded bool) (http.Handler, *countingBackend) {
	t.Helper()
	be := &countingBackend{}
	m := &manifest.Manifest{Packages: []manifest.Package{{ID: "git", Category: "Dev"}}}
	h, err := NewHandler(Options{
		Manifest: m,
		Source:   "test.yaml",
		Backend:  be,
		Embedded: embedded,
	})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	return h, be
}

func do(h http.Handler, method, target, host string, headers map[string]string) *httptest.ResponseRecorder {
	return doFrom(h, method, target, host, "127.0.0.1:49152", headers)
}

// doFrom is do with an explicit peer address, for the LAN-mode checks.
func doFrom(h http.Handler, method, target, host, remote string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	if host != "" {
		req.Host = host
	}
	req.RemoteAddr = remote
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// 最要紧的一条：一个网页只要能让浏览器发出这个请求，机器就会开始装软件。
// 实测确认过修复前的行为（带 Origin: https://evil.example 的 GET /api/run
// 会一路跑到 winget 报错），所以这里断言的是「根本到不了安装器」。
func TestGuardBlocksCrossSiteRun(t *testing.T) {
	h, be := guardedServer(t, false)

	for name, headers := range map[string]map[string]string{
		"fetch-metadata": {"Sec-Fetch-Site": "cross-site"},
		"same-site":      {"Sec-Fetch-Site": "same-site"},
		"foreign-origin": {"Origin": "https://evil.example"},
		"null-origin":    {"Origin": "null"},
		"rebinding":      {"Sec-Fetch-Site": "same-origin"},
	} {
		host := "127.0.0.1:18080"
		if name == "rebinding" {
			// DNS rebinding: the request lands on 127.0.0.1 but carries the
			// attacker's name, and the browser reports it as same-origin.
			host = "evil.example:18080"
		}
		rec := do(h, http.MethodGet, "/api/run?action=install&ids=git", host, headers)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", name, rec.Code)
		}
	}
	if got := be.installs.Load(); got != 0 {
		t.Fatalf("被拒的请求仍然触发了 %d 次安装", got)
	}
}

// 自己的页面必须照常工作，否则守卫就是自伤。
func TestGuardAllowsOwnPage(t *testing.T) {
	h, be := guardedServer(t, false)
	rec := do(h, http.MethodGet, "/api/run?action=install&ids=git", "127.0.0.1:18080", map[string]string{
		"Sec-Fetch-Site": "same-origin",
		"Origin":         "http://127.0.0.1:18080",
		"Sec-Fetch-Mode": "cors",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("同源请求被拒：status %d body=%s", rec.Code, rec.Body.String())
	}
	if got := be.installs.Load(); got != 1 {
		t.Fatalf("同源安装请求没有真的走到安装器：installs=%d", got)
	}
}

// 不带浏览器头的调用方是本地进程（curl、脚本、测试），不是网页；
// 它本来就能直接跑 winget，从接口这里绕不到额外权限。
func TestGuardAllowsLocalProcess(t *testing.T) {
	h, _ := guardedServer(t, false)
	if rec := do(h, http.MethodGet, "/api/state", "example.com", nil); rec.Code != http.StatusOK {
		t.Fatalf("本地进程请求被拒：status %d body=%s", rec.Code, rec.Body.String())
	}
}

// 桌面窗口把页面挂在 wails.localhost 上；只有桌面形态才认这个主机名，
// 浏览器形态不认，否则任何网页都能用一个公共后缀的域名冒充我们。
func TestGuardEmbeddedHostOnlyForDesktop(t *testing.T) {
	headers := map[string]string{"Sec-Fetch-Site": "same-origin"}

	desktop, _ := guardedServer(t, true)
	if rec := do(desktop, http.MethodGet, "/api/state", "wails.localhost", headers); rec.Code != http.StatusOK {
		t.Fatalf("桌面窗口请求被拒：status %d body=%s", rec.Code, rec.Body.String())
	}

	browser, _ := guardedServer(t, false)
	if rec := do(browser, http.MethodGet, "/api/state", "wails.localhost", headers); rec.Code != http.StatusForbidden {
		t.Fatalf("浏览器形态不该接受 wails.localhost：status %d", rec.Code)
	}
}

// 界面是靠这些头吃饭的：没有 CSP 就没有「不许加载远程脚本」这一层。
func TestGuardSetsSecurityHeaders(t *testing.T) {
	h, _ := guardedServer(t, false)
	rec := do(h, http.MethodGet, "/", "127.0.0.1:18080", map[string]string{"Sec-Fetch-Site": "same-origin"})
	if rec.Code != http.StatusOK {
		t.Fatalf("首页 status %d", rec.Code)
	}
	for header, want := range map[string]string{
		"Content-Security-Policy":    "frame-ancestors 'none'",
		"X-Content-Type-Options":     "nosniff",
		"X-Frame-Options":            "DENY",
		"Referrer-Policy":            "no-referrer",
		"Cross-Origin-Opener-Policy": "same-origin",
	} {
		if got := rec.Header().Get(header); !strings.Contains(got, want) {
			t.Errorf("%s = %q, want it to contain %q", header, got, want)
		}
	}
}

func TestHostnameOf(t *testing.T) {
	for in, want := range map[string]string{
		"127.0.0.1:8080":   "127.0.0.1",
		"localhost:8080":   "localhost",
		"[::1]:8080":       "::1",
		"evil.example":     "evil.example",
		"WAILS.localhost":  "wails.localhost",
		"192.168.1.9:9000": "192.168.1.9",
	} {
		if got := hostnameOf(in); got != want {
			t.Errorf("hostnameOf(%q) = %q, want %q", in, got, want)
		}
	}
}

// --lan 模式没有身份校验：默认只读。同网段的任何设备 curl 一条命令就能
// 让这台机器装任意包，所以写操作必须挡在局域网之外。
func TestGuardLANPreviewIsReadOnly(t *testing.T) {
	be := &countingBackend{}
	m := &manifest.Manifest{Packages: []manifest.Package{{ID: "git", Category: "Dev"}}}
	h, err := NewHandler(Options{
		Manifest: m,
		Source:   "test.yaml",
		Backend:  be,
		Addr:     "0.0.0.0:0",
	})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	// 来自另一台设备：读放行，写拒绝。
	otherDevice := "192.168.1.9:51000"
	read := doFrom(h, http.MethodGet, "/api/state", "127.0.0.1:0", otherDevice, map[string]string{"Sec-Fetch-Site": "same-origin"})
	if read.Code != http.StatusOK {
		t.Errorf("局域网读请求被拒：status %d", read.Code)
	}
	write := doFrom(h, http.MethodGet, "/api/run?action=install&ids=git", "127.0.0.1:0", otherDevice, map[string]string{"Sec-Fetch-Site": "same-origin"})
	if write.Code != http.StatusForbidden {
		t.Errorf("局域网写请求没有被拒：status %d", write.Code)
	}
	if got := be.installs.Load(); got != 0 {
		t.Fatalf("只读预览模式下仍然执行了 %d 次安装", got)
	}

	// 本机自己打开这个端口仍然可以装。
	local := doFrom(h, http.MethodGet, "/api/run?action=install&ids=git", "127.0.0.1:0", "127.0.0.1:51001", map[string]string{"Sec-Fetch-Site": "same-origin"})
	if local.Code != http.StatusOK {
		t.Errorf("本机写请求被拒：status %d body=%s", local.Code, local.Body.String())
	}
	if got := be.installs.Load(); got != 1 {
		t.Fatalf("本机安装没有真的执行：installs=%d", got)
	}
}

// 显式 --lan-write 才放开远程写入。
func TestGuardLANWriteOptIn(t *testing.T) {
	be := &countingBackend{}
	m := &manifest.Manifest{Packages: []manifest.Package{{ID: "git", Category: "Dev"}}}
	h, err := NewHandler(Options{
		Manifest: m,
		Source:   "test.yaml",
		Backend:  be,
		Addr:     "0.0.0.0:0",
		LanWrite: true,
	})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	rec := doFrom(h, http.MethodGet, "/api/run?action=install&ids=git", "127.0.0.1:0", "192.168.1.9:51000", map[string]string{"Sec-Fetch-Site": "same-origin"})
	if rec.Code != http.StatusOK {
		t.Fatalf("--lan-write 下远程写请求被拒：status %d body=%s", rec.Code, rec.Body.String())
	}
	if got := be.installs.Load(); got != 1 {
		t.Fatalf("installs=%d, want 1", got)
	}
}

func TestIsLoopbackRemote(t *testing.T) {
	for in, want := range map[string]bool{
		"":               true,
		"127.0.0.1:5000": true,
		"[::1]:5000":     true,
		"192.168.1.9:80": false,
		"10.0.0.2:80":    false,
	} {
		if got := isLoopbackRemote(in); got != want {
			t.Errorf("isLoopbackRemote(%q) = %v, want %v", in, got, want)
		}
	}
}
