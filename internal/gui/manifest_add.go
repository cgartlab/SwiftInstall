package gui

import (
	"encoding/json"
	"errors"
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
			"ok": false,
			// AppendPackage 返回的错误已经带了「备份清单失败: …」/「写入清单失败: …」
			// 这样的前缀，这里再加一层会变成「写入清单失败：写入清单失败: open …」。
			"error": err.Error(),
			// 提示要跟着原因走。这条记录本身有问题（ID 含换行、为空）时，
			// 说「可能没有写权限或磁盘已满」是把用户往错误方向引——他该改
			// 的是数据，不是查权限。
			"hint": manifestAddHint(err, source),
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

// manifestAddHint 按失败原因给下一步。写不进去和数据本身有问题，是两件事。
func manifestAddHint(err error, source string) string {
	if errors.Is(err, manifest.ErrInvalidPackage) {
		return "这条记录没有被写入，清单文件保持原样。改成包管理器里的真实 ID 后再试一次。"
	}
	// 不能断言「已备份」：备份本身也可能失败（磁盘满、没有写权限），
	// 那时候 .bak 根本不存在，而用户会以为原文件已经安全了。
	return "清单文件可能没有写权限或磁盘已满。写入前会先把原文件存成 " + source + ".bak；如果这一步也失败了，原文件没有被改动，内容仍是完整的。"
}
