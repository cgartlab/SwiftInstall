package gui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

// 从网址导入一份软件清单（配合 sis:// 协议：网页上「一键导入」）。
//
// 只允许 https、只允许公网地址、限制 2 MB：这个接口的输入来自网页，
// 不能让一个链接把本机变成任意文件/内网端点的读取器。
const (
	importURLMaxBytes = 2 << 20
	importURLTimeout  = 10 * time.Second
)

// handleToollistImportURL 拉取远端清单并导入。
//
//	POST /api/toollist/import-url  {"url":"https://example.com/list.yaml"}
func (s *server) handleToollistImportURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "只支持 POST"})
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效 JSON"})
		return
	}
	raw := strings.TrimSpace(body.URL)
	if raw == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少清单网址"})
		return
	}
	u, err := url.Parse(raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "网址格式不对"})
		return
	}
	if u.Scheme != "https" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "只支持 https 链接"})
		return
	}
	if isPrivateHost(u.Hostname()) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "不支持内网地址"})
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u.String(), nil)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	req.Header.Set("User-Agent", "SwiftInstall")
	resp, err := importHTTPClient().Do(req)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": "下载清单失败：" + err.Error(),
			"hint":  "检查网络，或先把清单文件下载下来，用「导入软件清单…」手动选文件。",
		})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": "下载清单失败：对方返回 " + resp.Status,
		})
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, importURLMaxBytes+1))
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "读取内容失败：" + err.Error()})
		return
	}
	if len(data) > importURLMaxBytes {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "清单太大（超过 2 MB）"})
		return
	}

	cat, err := toollist.Parse(data)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": "这份链接不是有效的软件清单：" + err.Error(),
		})
		return
	}
	if !toollistIDRe.MatchString(cat.ID) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "清单 id 非法（仅允许字母/数字/点/下划线/连字符）"})
		return
	}
	s.addImported(cat)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"catalog": catalogSummary(cat, true),
		"name":    cat.Title,
		"count":   len(cat.Items),
	})
}

// importHTTPClient 是抓外部清单专用的 client：每一跳重新校验，拨号前检查真实 IP。
//
// 为什么不能只检查一次主机名：
//   - 默认 client 会自动跟随重定向，而重定向目标不再经过我们那句 isPrivateHost，
//     于是 https://attacker/r 一个 302 就能把请求打到 127.0.0.1 或云元数据地址；
//   - 主机名背后的 A 记录可以在「检查」和「连接」之间变（DNS rebinding）。
//
// 所以两处都要管：CheckRedirect 复查每一跳的协议与主机名，DialContext 在实际
// 建立连接前把解析出来的 IP 再看一遍——后者才是真正兜底的那道。
func importHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ip := range ips {
				if isPrivateIP(ip.IP) {
					return nil, fmt.Errorf("%s 指向内网地址，已拒绝", host)
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(host, port))
		},
		TLSHandshakeTimeout: 5 * time.Second,
	}
	return &http.Client{
		Timeout:   importURLTimeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("重定向次数过多")
			}
			if req.URL.Scheme != "https" {
				return fmt.Errorf("只支持 https 链接")
			}
			if isPrivateHost(req.URL.Hostname()) {
				return fmt.Errorf("不支持内网地址")
			}
			return nil
		},
	}
}

// isPrivateIP 判断解析出来的 IP 是否属于不该被外部链接访问的范围。
//
// 用标准库的判断而不是自己拼前缀：IsLoopback / IsPrivate / IsLinkLocal* /
// IsUnspecified 覆盖了 127/8、::1、10/8、172.16/12、192.168/16、fc00::/7、
// 169.254/16、fe80::/10、0.0.0.0、::。这里只补几个它没管的。
func isPrivateIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		// 100.64.0.0/10（运营商级 NAT）与 192.0.0.0/24（IETF 协议分配）。
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return true
		}
		if v4[0] == 192 && v4[1] == 0 && v4[2] == 0 {
			return true
		}
	}
	return false
}

// isPrivateHost 挡住明显的内网目标，避免这个接口被当成内网探测器。
//
// 注意 url.Hostname() 会去掉方括号，所以这里比对的是 ::1 而不是 [::1]
// （以前写 [::1] 那条永远不成立，IPv6 回环一直被放行）。
func isPrivateHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" || h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") {
		return true
	}
	if strings.HasPrefix(h, "127.") || strings.HasPrefix(h, "10.") || strings.HasPrefix(h, "192.168.") {
		return true
	}
	if strings.HasPrefix(h, "169.254.") || h == "0.0.0.0" || h == "::" || h == "::1" {
		return true
	}
	// 172.16.0.0/12
	if strings.HasPrefix(h, "172.") {
		var a, b int
		if _, err := fmt.Sscanf(h, "172.%d.%d.", &a, &b); err == nil && a >= 16 && a <= 31 {
			return true
		}
	}
	return false
}
