package gui

import (
	"encoding/json"
	"fmt"
	"io"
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
	resp, err := (&http.Client{Timeout: importURLTimeout}).Do(req)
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

// isPrivateHost 挡住明显的内网目标，避免这个接口被当成内网探测器。
func isPrivateHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" || h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") {
		return true
	}
	if strings.HasPrefix(h, "127.") || strings.HasPrefix(h, "10.") || strings.HasPrefix(h, "192.168.") {
		return true
	}
	if strings.HasPrefix(h, "169.254.") || h == "0.0.0.0" || h == "[::1]" {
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
