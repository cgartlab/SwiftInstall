package gui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/cgartlab/SwiftInstall/internal/engine"
)

// 界面设置。
//
// 为什么需要一份配置文件：界面上的偏好（主题、快捷键、安装行为）必须跨启动保留，
// 而 `sis web` 每次的端口都不一样——localStorage 是按来源隔离的，换端口就等于
// 换站点，存不住。所以放在 %APPDATA%\sis\gui.json（与 llm.json 同目录）。
//
// 这与 AGENTS.md 里「不要重新引入配置文件」并不冲突：那条针对的是**CLI 行为**
// （flag 驱动、无隐式状态）。界面偏好是用户明确要求可调的，且只影响窗口。

// Shortcuts 是可以在设置页改的快捷键。值形如 "Ctrl+K"、"?"、"F5"。
type Shortcuts struct {
	Palette      string `json:"palette"`      // 命令面板
	Help         string `json:"help"`         // 快捷键帮助
	SelectAll    string `json:"selectAll"`    // 全选 / 取消全选
	FocusSearch  string `json:"focusSearch"`  // 聚焦搜索框
	RefreshState string `json:"refreshState"` // 重新检测安装状态
}

// Behavior 是安装行为的默认值。指针字段为 nil 表示「跟随清单文件」。
type Behavior struct {
	SkipExisting *bool  `json:"skipExisting"`
	RetryCount   int    `json:"retryCount"`
	RetryDelay   int    `json:"retryDelay"`
	Proxy        string `json:"proxy"`
}

// Settings 是整份界面设置。
type Settings struct {
	Theme            string    `json:"theme"` // auto | light | dark
	Shortcuts        Shortcuts `json:"shortcuts"`
	Behavior         Behavior  `json:"behavior"`
	SelectedIds      []string  `json:"selectedIds"`
	AutoCheckUpdate  bool      `json:"autoCheckUpdate"`
	ConfirmBeforeRun bool      `json:"confirmBeforeRun"`
}

// DefaultSettings 是第一次启动时的取值：与既有行为一致，不引入惊喜。
func DefaultSettings() Settings {
	return Settings{
		Theme: "auto",
		Shortcuts: Shortcuts{
			Palette:      "Ctrl+K",
			Help:         "?",
			SelectAll:    "Ctrl+A",
			FocusSearch:  "/",
			RefreshState: "F5",
		},
		Behavior:         Behavior{},
		AutoCheckUpdate:  true,
		ConfirmBeforeRun: true,
	}
}

var settingsMu sync.Mutex

// SettingsPath 返回设置文件位置。
func SettingsPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		base = filepath.Join(os.Getenv("HOME"), ".config")
	}
	dir := filepath.Join(base, "sis")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "gui.json"), nil
}

// LoadSettings 读取设置；文件不存在或损坏时返回默认值（不报错）。
func LoadSettings() Settings {
	def := DefaultSettings()
	p, err := SettingsPath()
	if err != nil {
		return def
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return def
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return def
	}
	return normaliseSettings(s)
}

// normaliseSettings 把缺省/非法值补成可用值。
func normaliseSettings(s Settings) Settings {
	def := DefaultSettings()
	switch s.Theme {
	case "auto", "light", "dark":
	default:
		s.Theme = def.Theme
	}
	// 空字符串的快捷键会让对应动作彻底失灵，逐个补默认值。
	if strings.TrimSpace(s.Shortcuts.Palette) == "" {
		s.Shortcuts.Palette = def.Shortcuts.Palette
	}
	if strings.TrimSpace(s.Shortcuts.Help) == "" {
		s.Shortcuts.Help = def.Shortcuts.Help
	}
	if strings.TrimSpace(s.Shortcuts.SelectAll) == "" {
		s.Shortcuts.SelectAll = def.Shortcuts.SelectAll
	}
	if strings.TrimSpace(s.Shortcuts.FocusSearch) == "" {
		s.Shortcuts.FocusSearch = def.Shortcuts.FocusSearch
	}
	if strings.TrimSpace(s.Shortcuts.RefreshState) == "" {
		s.Shortcuts.RefreshState = def.Shortcuts.RefreshState
	}
	if s.Behavior.RetryCount < 0 {
		s.Behavior.RetryCount = 0
	}
	if s.Behavior.RetryCount > 10 {
		s.Behavior.RetryCount = 10
	}
	if s.Behavior.RetryDelay < 0 {
		s.Behavior.RetryDelay = 0
	}
	if s.Behavior.RetryDelay > 120 {
		s.Behavior.RetryDelay = 120
	}
	return s
}

// SaveSettings 写盘（0600：里面可能含代理凭据）。
func SaveSettings(s Settings) error {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	s = normaliseSettings(s)
	p, err := SettingsPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}

// themeAttr 返回要写进 <html data-theme> 的值；auto 时留空交给 CSS 媒体查询。
func themeAttr() string {
	switch LoadSettings().Theme {
	case "light", "dark":
		return LoadSettings().Theme
	}
	return ""
}

// settingsPayload 是 /api/settings 的响应：设置 + 路径 + 版本信息。
type settingsPayload struct {
	Settings  Settings          `json:"settings"`
	Defaults  Settings          `json:"defaults"`
	Paths     map[string]string `json:"paths"`
	Version   string            `json:"version"`
	Commit    string            `json:"commit"`
	Date      string            `json:"date"`
	Platform  string            `json:"platform"`
	Shortcuts []shortcutDoc     `json:"shortcutDocs"`
}

type shortcutDoc struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	What  string `json:"what"`
}

// shortcutDocs 是设置页展示的「可改快捷键」清单。
func shortcutDocsList() []shortcutDoc {
	return []shortcutDoc{
		{"palette", "命令面板", "搜索并跳转到任意页面或动作"},
		{"help", "快捷键帮助", "显示这一页（就是当前表格）"},
		{"selectAll", "全选 / 取消全选", "选中或取消当前清单里的全部软件"},
		{"focusSearch", "聚焦搜索框", "把光标放进顶部搜索框"},
		{"refreshState", "重新检测安装状态", "重新读取本机已安装情况"},
	}
}

func (s *server) settingsPayload() settingsPayload {
	paths := map[string]string{}
	if p, err := SettingsPath(); err == nil {
		paths["settings"] = p
	}
	// 预设是内置模板，没有磁盘路径；把它当成路径显示会误导用户去「复制一个
	// 不存在的文件路径」，所以单独列成「当前来源」。
	if src := s.currentSource(); src != "" {
		if strings.HasPrefix(src, "preset:") {
			paths["source"] = "内置预设 · " + strings.TrimPrefix(src, "preset:")
		} else {
			paths["manifest"] = src
		}
	}
	if p := loggerPath(); p != "" {
		paths["logs"] = p
	}
	if d := iconCacheDir(); d != "" {
		paths["icons"] = d
	}
	return settingsPayload{
		Settings:  LoadSettings(),
		Defaults:  DefaultSettings(),
		Paths:     paths,
		Version:   s.opts.Version,
		Commit:    s.opts.Commit,
		Date:      s.opts.Date,
		Platform:  runtime.GOOS,
		Shortcuts: shortcutDocsList(),
	}
}

// handleSettings 读写设置。
//
//	GET  /api/settings → 当前设置 + 路径 + 版本
//	POST /api/settings → 保存（整体覆盖）
func (s *server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.settingsPayload())
	case http.MethodPost:
		var raw map[string]json.RawMessage
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&raw); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "无效 JSON"})
			return
		}
		merged, err := applySettingsPatch(raw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "无效的设置项：" + err.Error()})
			return
		}
		if err := SaveSettings(merged); err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "保存失败：" + err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": LoadSettings()})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "不支持的方法"})
	}
}

// applySettingsPatch 把「只带部分字段」的请求合并到当前设置上。
//
// 以前这里是整体覆盖：主界面每次刷新列表都会 POST 一次 `{selectedIds}` 来记住
// 勾选，于是用户在设置页刚选的深色主题、填的代理、改的重试次数，会在下一次
// 列表刷新时被悄悄写回默认值——不报错，只是「怎么又变回去了」。
// 现在只有请求里真的出现的键才会改，其余保持原样；出现但取值非法的键直接
// 返回 400，而不是把它悄悄改成一个用户没选过的值。
func applySettingsPatch(raw map[string]json.RawMessage) (Settings, error) {
	cur := LoadSettings()
	for key, v := range raw {
		var err error
		switch key {
		case "theme":
			err = json.Unmarshal(v, &cur.Theme)
		case "shortcuts":
			err = json.Unmarshal(v, &cur.Shortcuts)
		case "behavior":
			err = applyBehaviorPatch(v, &cur.Behavior)
		case "selectedIds":
			err = json.Unmarshal(v, &cur.SelectedIds)
		case "autoCheckUpdate":
			err = json.Unmarshal(v, &cur.AutoCheckUpdate)
		case "confirmBeforeRun":
			err = json.Unmarshal(v, &cur.ConfirmBeforeRun)
		}
		if err != nil {
			return cur, fmt.Errorf("%s: %w", key, err)
		}
	}
	return cur, nil
}

// applyBehaviorPatch 逐字段合并 behavior。
//
// skipExisting 是 *bool：null 表示「跟随清单文件」，是一个有意义的取值，
// 不能和「没提供这个字段」混为一谈，所以这里按字段是否出现来判断，
// 而不是看它解出来是不是零值。
func applyBehaviorPatch(v json.RawMessage, b *Behavior) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(v, &fields); err != nil {
		return err
	}
	for key, fv := range fields {
		var err error
		switch key {
		case "skipExisting":
			err = json.Unmarshal(fv, &b.SkipExisting)
		case "retryCount":
			err = json.Unmarshal(fv, &b.RetryCount)
		case "retryDelay":
			err = json.Unmarshal(fv, &b.RetryDelay)
		case "proxy":
			err = json.Unmarshal(fv, &b.Proxy)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
	}
	return nil
}

// handleSettingsReset 恢复默认设置。
func (s *server) handleSettingsReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "只支持 POST"})
		return
	}
	def := DefaultSettings()
	if err := SaveSettings(def); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": def})
}

// handleClearIconCache 清空图标缓存（设置页里的「清空缓存」）。
func (s *server) handleClearIconCache(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "只支持 POST"})
		return
	}
	dir := iconCacheDir()
	if dir == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "找不到图标缓存目录"})
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": 0})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	removed := 0
	for _, e := range entries {
		if err := os.Remove(filepath.Join(dir, e.Name())); err == nil {
			removed++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": removed})
}

// loggerPath 由 gui 侧拿不到 CLI 的日志器，这里给出约定路径。
func loggerPath() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		if d, err := os.UserCacheDir(); err == nil {
			base = d
		}
	}
	if base == "" {
		return ""
	}
	return filepath.Join(base, "sis", "logs", "sis.log")
}

// engineOptions 汇总安装/卸载的实际参数：界面设置优先，其次命令行与清单。
//
// /api/plan 与 /api/run 必须用同一份（AGENTS.md 里那条）——否则弹层承诺的参数
// 与实际执行的参数会不一致。
func (s *server) engineOptions(action string) engine.Options {
	cfg := LoadSettings()

	skip := s.opts.SkipExisting
	if cfg.Behavior.SkipExisting != nil {
		skip = *cfg.Behavior.SkipExisting
	}
	proxy := s.opts.Proxy
	if strings.TrimSpace(cfg.Behavior.Proxy) != "" {
		proxy = strings.TrimSpace(cfg.Behavior.Proxy)
	}
	retry := s.opts.RetryCount
	if cfg.Behavior.RetryCount > 0 {
		retry = cfg.Behavior.RetryCount
	}
	delay := s.opts.RetryDelay
	if cfg.Behavior.RetryDelay > 0 {
		delay = cfg.Behavior.RetryDelay
	}
	return engine.Options{
		SkipExisting: action == "install" && skip,
		Proxy:        proxy,
		RetryCount:   retry,
		RetryDelay:   delay,
	}
}

// newEngine 构造 /api/plan 与 /api/run 共用的引擎。
//
// 两条路径必须完全一致：弹层由 /api/plan 生成，用户是看着那句「另有 N 项未
// 安装，将跳过」才点确认的；如果 /api/run 用的是另一套（比如少了跨源后端），
// 它会把 npm / GitHub 来源的包真的卸掉——弹层说的和实际做的正好相反。
// 以前 plan 漏了 SetBackends，就是这么错的。
func (s *server) newEngine(action string) *engine.Engine {
	eng := engine.New(s.opts.Backend, s.engineOptions(action))
	eng.SetBackends(s.extra)
	return eng
}

// injectTheme 把 data-theme 写进 <html> 标签。
// 页面是静态文件，主题是用户设置——在服务端拼进去，浏览器一拿到就是正确颜色，
// 不会出现「先亮后暗」的闪烁。
func injectTheme(page []byte, theme string) []byte {
	lower := strings.ToLower(string(page))
	i := strings.Index(lower, "<html")
	if i < 0 {
		return page
	}
	end := strings.Index(lower[i:], ">")
	if end < 0 {
		return page
	}
	tagEnd := i + end
	tag := string(page[i : tagEnd+1])
	if strings.Contains(strings.ToLower(tag), "data-theme") {
		return page
	}
	patched := tag[:len(tag)-1] + ` data-theme="` + theme + `">`
	out := make([]byte, 0, len(page)+len(patched))
	out = append(out, page[:i]...)
	out = append(out, patched...)
	out = append(out, page[tagEnd+1:]...)
	return out
}
