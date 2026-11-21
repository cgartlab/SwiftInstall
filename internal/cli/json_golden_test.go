package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// 黄金快照只比对"字段树 + 类型"，不比对具体值。
//
// 三条设计约束（都是被 QA 打回来之后补的）：
//  1. 与宿主环境解耦：audit / doctor 只看顶层字段，数组记成 "array"，
//     否则 runner 上没有 /Applications、没有 brew，形状就会变；
//  2. 数组取所有元素的**键并集**，不只看首元素——否则清单内容一改就误报；
//  3. UPDATE_GOLDEN 在 CI 环境拒绝执行，防止"改坏契约再顺手重写快照"。
//
// 更新快照：UPDATE_GOLDEN=1 go test ./internal/cli/ -run TestJSONGolden
func TestJSONGolden(t *testing.T) {
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if isCI() {
			t.Fatal("CI 环境下禁止重写 JSON 快照：契约变更必须走代码评审")
		}
	}

	catalog := "essentials"
	if runtime.GOOS == "windows" {
		catalog = "windows-essentials"
	}

	cases := []struct {
		name string
		args []string

		setup func(t *testing.T)
	}{
		{name: "toollist-list", args: []string{"toollist", "list", "--format", "json"}},
		{name: "toollist-show", args: []string{"toollist", "show", catalog, "--format", "json"}},
		{name: "toollist-verify", args: []string{"toollist", "verify", "--all", "--format", "json"}},
		{name: "toollist-lint", args: []string{"toollist", "lint", "--all", "--format", "json"}},
		// audit 的形状取决于本机装了什么、有没有包管理器；只校验顶层契约。
		{name: "audit", args: []string{"audit", "--toollist", catalog, "--format", "json"}},
		{name: "doctor", args: []string{"doctor", "--format", "json"}},
		{name: "preset-list", args: []string{"preset", "list", "--format", "json"}, setup: func(t *testing.T) {
			// preset 走 os.UserConfigDir()：macOS 看 HOME，Linux 看 XDG_CONFIG_HOME，
			// Windows 看 USERPROFILE。三个都要隔离，否则读到真实预设。
			dir := t.TempDir()
			t.Setenv("HOME", dir)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
			t.Setenv("USERPROFILE", dir)
		}},
	}

	dir := filepath.Join("testdata", "json")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.setup != nil {
				c.setup(t)
			}
			out := runJSON(t, c.args...)
			var doc any
			if err := json.Unmarshal([]byte(out), &doc); err != nil {
				t.Fatalf("输出不是合法 JSON: %v\n%s", err, out)
			}
			shape := shapeOf(doc, false)
			got, err := json.MarshalIndent(shape, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')

			path := filepath.Join(dir, snapshotName(c.name))
			if os.Getenv("UPDATE_GOLDEN") == "1" {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				if runtime.GOOS == "windows" {
					// Windows 快照尚未提供：显式跳过并写明原因，而不是让 Windows 开发者撞红。
					// 待补项见 docs/ROADMAP.md「JSON 契约加固」。
					t.Skipf("Windows 快照待补（%s）：需要 Windows 机器跑 UPDATE_GOLDEN=1 生成后提交", path)
				}
				t.Fatalf("缺少快照 %s：先跑 UPDATE_GOLDEN=1 go test ./internal/cli/ -run TestJSONGolden 并提交", path)
			}
			var wantShape any
			if err := json.Unmarshal(want, &wantShape); err != nil {
				t.Fatalf("快照不是合法 JSON: %v", err)
			}
			if !shapeMatch(wantShape, shape) {
				t.Fatalf("JSON 形状变了：%s\n--- 期望 ---\n%s\n--- 实际 ---\n%s\n若确属新增字段，更新快照并同步 docs/JSON-CONTRACTS.md", path, want, got)
			}
		})
	}
}

// shapeOf 把任意 JSON 值折叠成"结构"。
// shallow=true 时只保留顶层键；数组统一记 "array"（不进入元素）。
func shapeOf(v any, shallow bool) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if shallow {
				out[k] = shallowType(val)
				continue
			}
			out[k] = shapeOf(val, false)
		}
		return out
	case []any:
		if shallow {
			return "array"
		}
		return arrayShape(t)
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "bool"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

func shallowType(v any) string {
	switch v.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "bool"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

// arrayShape 合并所有元素的键，避免"只看首元素"导致内容一改就误报。
func arrayShape(items []any) any {
	if len(items) == 0 {
		return "[]" // 空数组的元素类型无从得知，见 JSON-CONTRACTS 的限制说明
	}
	merged := map[string]any{}
	sawObject := false
	for _, it := range items {
		switch t := it.(type) {
		case map[string]any:
			sawObject = true
			for k, val := range t {
				if _, ok := merged[k]; !ok {
					merged[k] = shapeOf(val, false)
				}
			}
		default:
			// 标量数组（[]string 等）：也表示为数组形状，
			// 这样"空 vs 非空"能走同一套通配规则。
			return []any{shallowType(it)}
		}
	}
	if !sawObject {
		return "[]"
	}
	return []any{merged}
}

// snapshotName 按平台区分：windows 清单多了 winget 字段，不能与 macOS 共用一份快照。
func snapshotName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".windows.json"
	}
	return name + ".json"
}

func isCI() bool {
	for _, k := range []string{"CI", "GITHUB_ACTIONS"} {
		switch strings.ToLower(strings.TrimSpace(os.Getenv(k))) {
		case "", "0", "false", "no":
		default:
			return true
		}
	}
	return false
}

// shapeMatch 递归比对形状。
// 约定：期望值 "[]" 表示"这里是个数组，元素形状不作要求"——
// 干净 runner 上数组常为空，元素形状无法观测，不能因此判失败。
func shapeMatch(want, got any) bool {
	if w, ok := want.(string); ok {
		if w == "[]" {
			return isArrayShape(got)
		}
		return want == got
	}
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok || len(w) != len(g) {
			return false
		}
		for k, wv := range w {
			gv, ok := g[k]
			if !ok || !shapeMatch(wv, gv) {
				return false
			}
		}
		return true
	case []any:
		// 对称通配：实际为空数组（干净 runner 上很常见）视为"元素形状未知"，放行。
		if gs, ok := got.(string); ok && gs == "[]" {
			return true
		}
		g, ok := got.([]any)
		if !ok || len(g) == 0 {
			return false
		}
		return shapeMatch(w[0], g[0])
	}
	return false
}

// isArrayShape 判断一个"形状"是否描述数组。
func isArrayShape(v any) bool {
	if s, ok := v.(string); ok {
		return s == "[]"
	}
	_, ok := v.([]any)
	return ok
}

// 通配规则单测：空数组与"元素形状已知"的数组必须互相兼容。
func TestShapeMatchEmptyArrays(t *testing.T) {
	cases := []struct {
		name string
		want any
		got  any
		ok   bool
	}{
		{"空 vs 空", "[]", "[]", true},
		{"快照有元素、实际为空", []any{map[string]any{"a": "string"}}, "[]", true},
		{"快照是字符串数组、实际为空", []any{"string"}, "[]", true},
		{"快照为空、实际有元素", "[]", []any{map[string]any{"a": "string"}}, true},
		{"类型不同", "string", "number", false},
		{"键不同", map[string]any{"a": "string"}, map[string]any{"b": "string"}, false},
		{"多一个键", map[string]any{"a": "string"}, map[string]any{"a": "string", "b": "string"}, false},
		{"null 不能冒充数组", []any{"string"}, "null", false},
	}
	for _, c := range cases {
		if got := shapeMatch(c.want, c.got); got != c.ok {
			t.Errorf("%s: shapeMatch = %v, want %v", c.name, got, c.ok)
		}
	}
}
