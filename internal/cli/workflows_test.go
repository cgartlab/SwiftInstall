package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// 第三方 action 必须钉到 40 位 commit SHA。
//
// 浮动引用（`@v7`、`@main`）指向的是可以被移动的东西：上游改一下 tag、往 main
// 推一次，我们下一次 CI 跑的就是别人的代码。而 CI 里的 token 是写权限的——
// argus 那条还握着 pull-requests: write。
//
// 钉 SHA 之后升级要显式改这一行（或者让 Dependabot 来改）。顺带这条测试也保证
// 每个 workflow 是合法 YAML：解析不了会直接失败。
func TestWorkflowsPinActionsToCommitSHA(t *testing.T) {
	dir := filepath.Join("..", "..", ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读取 %s: %v", dir, err)
	}
	sha := regexp.MustCompile(`^[^@]+@[0-9a-f]{40}$`)

	checked := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || (!strings.HasSuffix(name, ".yml") && !strings.HasSuffix(name, ".yaml")) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("读取 %s: %v", name, err)
		}
		var doc any
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("%s 不是合法 YAML: %v", name, err)
		}
		for _, use := range collectUses(doc) {
			checked++
			if !sha.MatchString(use) {
				t.Errorf("%s: %s 没有钉到 commit SHA（浮动引用可被上游改写）", name, use)
			}
		}
	}
	if checked == 0 {
		t.Fatal("一个 action 引用都没找到——测试本身可能失效了")
	}
}

// collectUses 递归找出所有 uses 字段的值。
func collectUses(v any) []string {
	var out []string
	switch node := v.(type) {
	case map[string]any:
		for k, child := range node {
			if k == "uses" {
				if s, ok := child.(string); ok {
					out = append(out, s)
				}
				continue
			}
			out = append(out, collectUses(child)...)
		}
	case []any:
		for _, child := range node {
			out = append(out, collectUses(child)...)
		}
	}
	return out
}
