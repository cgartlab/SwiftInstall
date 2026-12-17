package preset_test

import (
	"encoding/json"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/preset"
)

// `--format json` 的空列表必须是 `[]`，不能是 `null`。
//
// `sis preset list --format json` 以前在没有任何预设时输出 {"presets": null}：
// 脚本里 `j.presets.map(...)` 直接 TypeError。根因是 preset.List 用
// `var names []string` 声明，nil slice 序列化成 null；改成 make(...) 后是 []。
func TestPresetListJSONEmitsEmptyArray(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)

	names, err := preset.List()
	if err != nil {
		t.Fatal(err)
	}
	if names == nil {
		t.Fatal("preset.List 返回了 nil slice，序列化出来会是 null")
	}

	b, err := json.Marshal(map[string]any{"presets": names})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{"presets":[]}` {
		t.Errorf("空列表序列化 = %s，want {\"presets\":[]}", got)
	}
}
