package gui

import (
	"net"
	"net/http"
	"net/url"
	"strings"

	logger "github.com/cgartlab/SwiftInstall/internal/log"
)

// contentSecurityPolicy 是本地界面的 CSP。
//
// 页面脚本都是同源文件，但确实还有内联 <script> 与内联事件属性，所以
// script-src 必须带 'unsafe-inline'；真正被这份策略挡住的是三件事：
// 加载远程脚本、被别的站点用 iframe 套住、把表单提交到外站——本地界面被
// 利用的方向恰好就是这三个。
//
// img-src 留着 https: 是刻意的：图片不能执行脚本，收紧它换不到安全收益，
// 却会让某个以后接进来的远程图标源整片失效。
const contentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' 'unsafe-inline'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob: https:; " +
	"font-src 'self' data:; " +
	"connect-src 'self'; " +
	"media-src 'self' data:; " +
	"object-src 'none'; " +
	"frame-ancestors 'none'; " +
	"base-uri 'none'; " +
	"form-action 'self'"

// guard 是界面对外的唯一入口，负责两件事：给出安全响应头，以及挡掉
// 「不是本机这个页面发来的」请求。
//
// 为什么必须挡：界面在 127.0.0.1 上跑着，而 /api/run 会真的调用 winget 装卸
// 软件。浏览器允许任何网页往本地端口发请求，所以「用户随手打开一个网页」
// 就足以让那台机器开始装东西——实测过：带 Origin: https://evil.example 的
// GET /api/run 会一路跑到 winget 报错为止，中间没有任何确认。
//
// 三层判断，从强到弱：
//  1. Sec-Fetch-Site 明确说是 cross-site / same-site 的，直接拒。现代浏览器
//     对 <img>、<script>、<form>、fetch 全都会带这个头，跨站请求跑不掉。
//  2. 带了 Origin 就必须与当前 Host 一致，否则拒。这挡掉跨站表单 POST。
//  3. 看起来是浏览器发来的（带 Fetch Metadata 或 Origin），Host 必须是本机
//     地址之一。这挡 DNS rebinding：攻击者的域名重新解析到 127.0.0.1 之后，
//     请求照样会带 Host: 攻击者域名。
//
// 不带任何浏览器头的请求放行——那不是网页，是本地进程（curl、测试、用户自己
// 的脚本），它本来就能直接运行 winget，从我们这里绕不到任何额外权限。
func (s *server) guard(next http.Handler) http.Handler {
	allowed := s.allowedHosts()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=(), payment=(), usb=()")

		if reason := rejectReason(r, allowed); reason != "" {
			logger.Warn("拒绝了一个不像本机界面的请求",
				"reason", reason,
				"method", r.Method,
				"path", r.URL.Path,
				"host", r.Host,
				"origin", r.Header.Get("Origin"),
				"sec-fetch-site", r.Header.Get("Sec-Fetch-Site"))
			writeJSON(w, http.StatusForbidden, map[string]any{
				"error": "请求被拒绝：" + reason + "。请从 SwiftInstall 自己的窗口或它打开的页面操作。",
			})
			return
		}
		if s.lanWriteBlocked(r) {
			logger.Warn("拒绝了一个来自局域网的写操作",
				"method", r.Method, "path", r.URL.Path, "remote", r.RemoteAddr)
			writeJSON(w, http.StatusForbidden, map[string]any{
				"error": "这是 `sis web --lan` 的只读预览：安装与卸载必须在运行 SwiftInstall 的那台机器上操作。" +
					"确实需要从局域网写入，请在该机器上以 --lan-write 启动。",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isMutating reports whether a request can change this machine's software.
//
// 只看方法不够：/api/run 至今是 GET（界面用 EventSource 读它的进度流），
// 而它恰恰是唯一真的会调用 winget 装卸的接口。所以路径与方法是「或」的关系。
func isMutating(r *http.Request) bool {
	switch r.URL.Path {
	case "/api/icons":
		// 只读，但用 POST 只是为了能传一个数组（见 icons_batch.go）。
		// 把它当成写操作会让 --lan 只读模式下主界面拿不到图标。
		return false
	case "/api/run",
		"/api/update/apply",
		"/api/settings/reset",
		"/api/settings/clear-icons",
		"/api/toollist/import",
		"/api/toollist/import-url",
		"/api/manifest/add":
		return true
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}

// lanWriteBlocked 在 --lan 模式下挡掉「来自其他设备」的写操作。
//
// --lan 的用途是「在别的设备上看看清单」，不是「在别的设备上装软件」。
// 而它没有任何身份校验：接口一旦可写，同网段任何设备 curl 一条命令就能
// 往这台机器装任意包（清单外的 ID 也收，`sources=npm` 甚至等于远程执行代码）。
// 所以默认只读，确实需要时用 --lan-write 显式放开。
func (s *server) lanWriteBlocked(r *http.Request) bool {
	if s.opts.LanWrite || !isExposed(s.opts.Addr) {
		return false
	}
	if !isMutating(r) {
		return false
	}
	return !isLoopbackRemote(r.RemoteAddr)
}

// isLoopbackRemote reports whether the peer address is this machine.
// RemoteAddr 可能带端口，也可能为空（httptest 之类），空值按「本机」处理：
// 拿不到来源地址时挡住一切会让所有本地调用一起失败。
func isLoopbackRemote(remoteAddr string) bool {
	if remoteAddr == "" {
		return true
	}
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	ip := net.ParseIP(strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"))
	if ip == nil {
		return true
	}
	return ip.IsLoopback()
}

// allowedHosts 是本机这个界面可能被访问到的所有主机名。
//
// 端口不参与判断：DNS rebinding 换不掉端口，只能换域名，所以只看主机名。
// 桌面窗口（WebView2）把页面挂在 wails.localhost 上，只有那种构建才认它——
// 浏览器模式不认，否则任何网页都能用一个公共后缀的域名冒充我们。
func (s *server) allowedHosts() map[string]bool {
	hosts := map[string]bool{
		"127.0.0.1": true,
		"localhost": true,
		"::1":       true,
	}
	if s.opts.Embedded {
		hosts["wails.localhost"] = true
	}
	if isExposed(s.opts.Addr) {
		for _, ip := range lanIPv4s() {
			hosts[ip] = true
		}
	}
	return hosts
}

// browserish reports whether the request was sent by a browser engine. Every
// Chromium/Gecko/WebKit release in use sends at least one Fetch Metadata header
// on page-initiated requests; a caller with none of them is a local process.
func browserish(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Site") != "" ||
		r.Header.Get("Sec-Fetch-Mode") != "" ||
		r.Header.Get("Sec-Fetch-Dest") != "" ||
		r.Header.Get("Origin") != ""
}

// rejectReason returns why a request cannot be ours, or "" to let it through.
func rejectReason(r *http.Request, allowed map[string]bool) string {
	switch strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))) {
	case "cross-site", "same-site":
		return "这个请求来自其他站点"
	}

	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || u.Host == "" {
			// Origin: null（沙箱 iframe、file:// 页面）解析不出 Host，一律不认。
			return "请求来源无法识别"
		}
		if !strings.EqualFold(u.Host, r.Host) {
			return "请求来源与当前地址不一致"
		}
	}

	if browserish(r) && !allowed[hostnameOf(r.Host)] {
		return "Host 不是本机地址"
	}
	return ""
}

// hostnameOf strips the port and IPv6 brackets from a Host header value.
func hostnameOf(hostport string) string {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.TrimPrefix(host, "[")
	host = strings.TrimSuffix(host, "]")
	return strings.ToLower(host)
}
