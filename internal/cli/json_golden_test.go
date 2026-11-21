package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// 黄金快照只比对"字段树 + 类型"，不比对具体值：
// 这样换机器、换清单内容不会误报，但删字段 / 改类型 / 改数组元素形状会立刻失败。
//
// 更新快照：UPDATE_GOLDEN=1 go test ./internal/cli/ -run TestJSONGolden
func TestJSONGolden(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		setup func(t *testing.T)
	}{
		{name: "toollist-list", args: []string{"toollist", "list", "--format", "json"}},
		{name: "toollist-show", args: []string{"toollist", "show", "essentials", "--format", "json"}},
		{name: "toollist-verify", args: []string{"toollist", "verify", "--all", "--format", "json"}},
		{name: "toollist-lint", args: []string{"toollist", "lint", "--all", "--format", "json"}},
		// audit 不吃 -f（那是 install 系的持久 flag，会被忽略）；用 --toollist 固定清单，结果才确定。
		{name: "audit", args: []string{"audit", "--toollist", "essentials", "--format", "json"}},
		{name: "doctor", args: []string{"doctor", "--format", "json"}},
		{name: "preset-list", args: []string{"preset", "list", "--format", "json"}, setup: func(t *testing.T) {
			// 隔离 HOME，保证 presets 为空且输出 [] 而不是机器上的真实预设
			dir := t.TempDir()
			t.Setenv("HOME", dir)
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
			got, err := json.MarshalIndent(shapeOf(doc), "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')

			path := filepath.Join(dir, c.name+".json")
			if os.Getenv("UPDATE_GOLDEN") == "1" {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("缺少快照 %s：先跑 UPDATE_GOLDEN=1 go test ./internal/cli/ -run TestJSONGolden 并提交", path)
			}
			if string(want) != string(got) {
				t.Fatalf("JSON 形状变了：%s\n--- 期望 ---\n%s\n--- 实际 ---\n%s\n若确属新增字段，更新快照并同步 docs/JSON-CONTRACTS.md", path, want, got)
			}
		})
	}
}

// shapeOf 把任意 JSON 值折叠成"结构"：对象保留键，数组取首元素（空数组记为 "[]"）。
func shapeOf(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = shapeOf(val)
		}
		return out
	case []any:
		if len(t) == 0 {
			return "[]"
		}
		return []any{shapeOf(t[0])}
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

// 保证键顺序稳定：map 在 JSON 里本来无序，但 MarshalIndent 会排序。
var _ = sort.Strings
