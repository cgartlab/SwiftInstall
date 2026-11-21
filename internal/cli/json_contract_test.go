package cli

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

// runJSON 执行一条命令并返回标准输出。命令用 fmt.Println 直接写 os.Stdout，
// 所以这里临时重定向；只用于本地命令，不会联网。
func runJSON(t *testing.T, args ...string) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	cmd := newRootCmd("test", "", "")
	cmd.SetArgs(args)
	cmd.SetOut(io.Discard)
	execErr := cmd.Execute()

	_ = w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	if execErr != nil {
		t.Fatalf("命令 %v 失败: %v\n输出: %s", args, execErr, out)
	}
	return string(out)
}

// toollist list：裸数组，每项含 id/title/items/equivalences/playbooks。
func TestToollistListJSONShape(t *testing.T) {
	out := runJSON(t, "toollist", "list", "--format", "json")
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("应为 JSON 数组: %v\n%s", err, out)
	}
	if len(rows) == 0 {
		t.Fatal("清单为空")
	}
	for _, k := range []string{"id", "title", "items", "equivalences", "playbooks"} {
		if _, ok := rows[0][k]; !ok {
			t.Errorf("缺少字段 %q，实际: %v", k, rows[0])
		}
	}
}

// toollist verify：对象，含 catalogs 数组，每项 catalog + problems。
func TestToollistVerifyJSONShape(t *testing.T) {
	out := runJSON(t, "toollist", "verify", "--all", "--format", "json")
	var doc struct {
		Catalogs []struct {
			Catalog  string           `json:"catalog"`
			Problems []map[string]any `json:"problems"`
		} `json:"catalogs"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("parse: %v\n%s", err, out)
	}
	if len(doc.Catalogs) == 0 {
		t.Fatal("catalogs 为空")
	}
	if doc.Catalogs[0].Catalog == "" {
		t.Error("catalog 字段为空")
	}
	// problems 必须是 []，不能是 null——否则下游遍历会拿到 nil。
	var raw struct {
		Catalogs []struct {
			Problems []map[string]any `json:"problems"`
		} `json:"catalogs"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err == nil {
		if raw.Catalogs[0].Problems == nil {
			t.Error("problems 输出为 null，应为 []")
		}
	}
}

// toollist lint：对象，含 issues 数组（无问题时是 []，不是 null）。
func TestToollistLintJSONShape(t *testing.T) {
	out := runJSON(t, "toollist", "lint", "--all", "--format", "json")
	if !strings.Contains(out, `"issues":[]`) && !strings.Contains(out, `"issues": [`) {
		t.Fatalf("issues 应为数组: %s", out)
	}
	var doc struct {
		Issues []map[string]any `json:"issues"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("parse: %v", err)
	}
}
