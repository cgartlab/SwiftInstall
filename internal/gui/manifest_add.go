package gui

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/cgartlab/SwiftInstall/internal/pkgmeta"
)

// handleManifestAdd 把一款软件真正写进安装清单。
//
//	POST /api/manifest/add
//	{"id":"7zip.7zip","source":"","category":"工具","kind":""}
//
// 为什么需要它：界面上的「添加」以前只是往内存里的数组 push 一条，关掉窗口
// 就没了——用户以为已经加进清单，下次打开却没有。这不是懒，是假的。
//
// 当前数据源是预设时拒绝写入：预设是只读模板，改它等于改别人的清单文件。
func (s *server) handleManifestAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "只支持 POST"})
		return
	}
	var body struct {
		ID       string `json:"id"`
		Source   string `json:"source"`
		Kind     string `json:"kind"`
		Category string `json:"category"`
		Optional bool   `json:"optional"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效 JSON"})
		return
	}
	id := strings.TrimSpace(body.ID)
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少软件 ID"})
		return
	}

	source := s.currentSource()
	if strings.HasPrefix(source, "preset:") {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": "当前用的是预设「" + strings.TrimSpace(strings.TrimPrefix(source, "preset:")) + "」，预设是只读模板。",
			"hint":  "先「另存为预设」保存一份自己的副本，或从左侧切回清单文件，再添加。",
		})
		return
	}
	if source == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": "这次启动没有可写的清单文件。",
			"hint":  "用 -f 指定一个清单文件路径启动（例如 sis app -f software_list.txt），或先另存为预设。",
		})
		return
	}

	// 已经在清单里就不重复追加。
	s.manMu.RLock()
	exists := false
	for _, p := range s.opts.Manifest.Packages {
		if p.ID == id {
			exists = true
			break
		}
	}
	s.manMu.RUnlock()
	if exists {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "already": true})
		return
	}

	category := strings.TrimSpace(body.Category)
	if category == "" {
		category = sourceCategoryLabel(body.Source)
	}
	pkg := manifest.Package{
		ID:       id,
		Source:   strings.TrimSpace(body.Source),
		Kind:     strings.TrimSpace(body.Kind),
		Category: category,
		Optional: body.Optional,
	}
	if err := manifest.AppendPackage(source, pkg); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": "写入清单失败：" + err.Error(),
			"hint":  "清单文件可能没有写权限；原文件已备份为 " + source + ".bak。",
		})
		return
	}

	// 内存里的那份也跟上，界面立刻能看到，不必重开窗口。
	s.manMu.Lock()
	s.opts.Manifest.Packages = append(s.opts.Manifest.Packages, pkg)
	s.manMu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"package": pkg,
		"name":    pkgmeta.Display(id),
	})
}

// sourceCategoryLabel 给来源一个中文分类名，写进清单时至少不是空分类。
func sourceCategoryLabel(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "npm":
		return "npm 包"
	case "github":
		return "GitHub 工具"
	case "brew":
		return "macOS 软件"
	case "", "winget":
		return "winget 包"
	default:
		return source
	}
}
