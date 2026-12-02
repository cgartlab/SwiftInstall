package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/engine"
)

// 设置是跨启动的状态，读写两侧都要稳：文件缺失、损坏、字段非法都不能让界面
// 起不来，也不能悄悄把用户的键位清空。

func TestLoadSettingsDefaultsWhenMissing(t *testing.T) {
	isolateConfig(t)
	got := LoadSettings()
	def := DefaultSettings()
	if got.Theme != def.Theme {
		t.Errorf("主题 = %q，想要 %q", got.Theme, def.Theme)
	}
	if got.Shortcuts != def.Shortcuts {
		t.Errorf("快捷键 = %+v，想要 %+v", got.Shortcuts, def.Shortcuts)
	}
	if !got.AutoCheckUpdate {
		t.Error("首次启动应默认开启「检查程序更新」")
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	isolateConfig(t)
	yes := true
	want := Settings{
		Theme:           "dark",
		Shortcuts:       Shortcuts{Palette: "Ctrl+Shift+P", Help: "F1", SelectAll: "Ctrl+A", FocusSearch: "F3", RefreshState: "F5"},
		Behavior:        Behavior{SkipExisting: &yes, RetryCount: 3, RetryDelay: 5, Proxy: "http://127.0.0.1:7890"},
		AutoCheckUpdate: false,
	}
	if err := SaveSettings(want); err != nil {
		t.Fatalf("保存失败：%v", err)
	}
	got := LoadSettings()
	if got.Theme != want.Theme || got.Shortcuts != want.Shortcuts {
		t.Errorf("读回来不一致：%+v", got)
	}
	if got.Behavior.SkipExisting == nil || !*got.Behavior.SkipExisting {
		t.Error("skipExisting=true 没有保留")
	}
	if got.Behavior.RetryCount != 3 || got.Behavior.RetryDelay != 5 {
		t.Errorf("重试参数 = %+v", got.Behavior)
	}
	if got.Behavior.Proxy != want.Behavior.Proxy {
		t.Errorf("代理 = %q", got.Behavior.Proxy)
	}
	if got.AutoCheckUpdate {
		t.Error("autoCheckUpdate=false 没有保留")
	}
}

func TestLoadSettingsCorruptFileFallsBack(t *testing.T) {
	isolateConfig(t)
	p, err := SettingsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("{ 这不是 JSON"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := LoadSettings()
	if got.Shortcuts.Palette != "Ctrl+K" {
		t.Errorf("损坏的文件应回退到默认值，实际 %+v", got.Shortcuts)
	}
}

func TestNormaliseSettingsFillsAndClamps(t *testing.T) {
	got := normaliseSettings(Settings{
		Theme:     "neon",
		Shortcuts: Shortcuts{Palette: "  ", Help: ""},
		Behavior:  Behavior{RetryCount: 99, RetryDelay: -4},
	})
	if got.Theme != "auto" {
		t.Errorf("非法主题应回退 auto，实际 %q", got.Theme)
	}
	if got.Shortcuts.Palette != "Ctrl+K" || got.Shortcuts.Help != "?" {
		t.Errorf("空快捷键应补默认值，实际 %+v", got.Shortcuts)
	}
	if got.Shortcuts.SelectAll == "" || got.Shortcuts.FocusSearch == "" || got.Shortcuts.RefreshState == "" {
		t.Errorf("其余快捷键也应补齐，实际 %+v", got.Shortcuts)
	}
	if got.Behavior.RetryCount != 10 {
		t.Errorf("重试次数应被夹到 10，实际 %d", got.Behavior.RetryCount)
	}
	if got.Behavior.RetryDelay != 0 {
		t.Errorf("重试间隔应被夹到 0，实际 %d", got.Behavior.RetryDelay)
	}
}

func TestThemeAttrOnlyForExplicitChoice(t *testing.T) {
	isolateConfig(t)
	if got := themeAttr(); got != "" {
		t.Errorf("默认 auto 时不该注入属性，实际 %q", got)
	}
	s := DefaultSettings()
	s.Theme = "dark"
	if err := SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if got := themeAttr(); got != "dark" {
		t.Errorf("themeAttr() = %q，想要 dark", got)
	}
}

func TestInjectTheme(t *testing.T) {
	page := []byte(`<!DOCTYPE html><html lang="zh-CN"><head></head><body></body></html>`)
	got := string(injectTheme(page, "dark"))
	if !strings.Contains(got, `data-theme="dark"`) {
		t.Fatalf("没有注入属性：%s", got)
	}
	if !strings.Contains(got, `<html lang="zh-CN" data-theme="dark">`) {
		t.Errorf("属性位置不对：%s", got)
	}
	// 已经带属性就不重复注入（页面自己也写了属性时不能出现两个）。
	twice := string(injectTheme([]byte(got), "light"))
	if strings.Count(twice, "data-theme") != 1 {
		t.Errorf("重复注入：%s", twice)
	}
	// 不是 HTML 的输入原样返回。
	if raw := string(injectTheme([]byte("not html"), "dark")); raw != "not html" {
		t.Errorf("非 HTML 被改动了：%q", raw)
	}
}

func TestEngineOptionsSettingsOverrideFlags(t *testing.T) {
	isolateConfig(t)
	yes := true
	s := DefaultSettings()
	s.Behavior = Behavior{SkipExisting: &yes, RetryCount: 4, RetryDelay: 7, Proxy: "http://127.0.0.1:8080"}
	if err := SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	srv := &server{opts: Options{SkipExisting: false, RetryCount: 1, RetryDelay: 1, Proxy: ""}}

	inst := srv.engineOptions("install")
	if !inst.SkipExisting {
		t.Error("设置里 skipExisting=true 应覆盖命令行默认值")
	}
	if inst.RetryCount != 4 || inst.RetryDelay != 7 || inst.Proxy != "http://127.0.0.1:8080" {
		t.Errorf("设置没有覆盖命令行参数：%+v", inst)
	}
	// 卸载不受 skipExisting 影响。
	if un := srv.engineOptions("uninstall"); un.SkipExisting {
		t.Error("卸载不该跳过已安装项")
	}
	// 界面设置缺省时，命令行参数照旧生效。
	isolateConfig(t)
	srv2 := &server{opts: Options{SkipExisting: true, RetryCount: 2, RetryDelay: 3}}
	got := srv2.engineOptions("install")
	if !got.SkipExisting || got.RetryCount != 2 || got.RetryDelay != 3 {
		t.Errorf("缺省设置应沿用命令行参数，实际 %+v", got)
	}
	var _ engine.Options = got
}

func TestSettingsEndpointGetAndPost(t *testing.T) {
	isolateConfig(t)
	srv := &server{opts: Options{Version: "9.9.9"}}

	rec := httptest.NewRecorder()
	srv.handleSettings(rec, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET 状态 = %d", rec.Code)
	}
	var payload settingsPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("响应不是 JSON：%v", err)
	}
	if payload.Version != "9.9.9" {
		t.Errorf("版本 = %q", payload.Version)
	}
	if len(payload.Shortcuts) == 0 {
		t.Error("缺少可改快捷键的说明列表")
	}

	body := `{"theme":"light","shortcuts":{"palette":"Ctrl+P"},"autoCheckUpdate":false}`
	rec = httptest.NewRecorder()
	srv.handleSettings(rec, httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST 状态 = %d", rec.Code)
	}
	got := LoadSettings()
	if got.Theme != "light" || got.Shortcuts.Palette != "Ctrl+P" {
		t.Errorf("没有落盘：%+v", got)
	}
	if got.AutoCheckUpdate {
		t.Error("autoCheckUpdate=false 没有落盘")
	}
	// 只提交了一个键，其余键要补默认值，不能变成空串。
	if got.Shortcuts.Help != "?" {
		t.Errorf("未提交的快捷键被清空了：%+v", got.Shortcuts)
	}
}

func TestSettingsEndpointRejectsBadJSON(t *testing.T) {
	isolateConfig(t)
	srv := &server{}
	rec := httptest.NewRecorder()
	srv.handleSettings(rec, httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader("{oops")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("状态 = %d，想要 400", rec.Code)
	}
	// 坏请求不该改动磁盘上的设置。
	if got := LoadSettings(); got.Theme != "auto" {
		t.Errorf("坏请求污染了设置：%+v", got)
	}
}

func TestClearIconCacheRemovesFiles(t *testing.T) {
	isolateConfig(t)
	dir := iconCacheDir()
	if dir == "" {
		t.Skip("这个平台没有图标缓存目录")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.png", "b.svg"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	srv := &server{}
	rec := httptest.NewRecorder()
	srv.handleClearIconCache(rec, httptest.NewRequest(http.MethodPost, "/api/settings/clear-icons", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d", rec.Code)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("还有 %d 个文件没清掉", len(entries))
	}
}

func TestSettingsResetRestoresDefaults(t *testing.T) {
	isolateConfig(t)
	s := DefaultSettings()
	s.Theme = "dark"
	s.Shortcuts.Palette = "Ctrl+Shift+K"
	if err := SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	srv := &server{}
	rec := httptest.NewRecorder()
	srv.handleSettingsReset(rec, httptest.NewRequest(http.MethodPost, "/api/settings/reset", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d", rec.Code)
	}
	got := LoadSettings()
	if got.Theme != "auto" || got.Shortcuts.Palette != "Ctrl+K" {
		t.Errorf("恢复默认没生效：%+v", got)
	}
}
