package manifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleYAML = `# 示例清单
settings:
  skip_existing: true

packages:
  # Dev
  - id: Git.Git
    category: Dev

  # Game
  - id: Valve.Steam
`

// 追加必须只加一条、不破坏已有内容与注释。
func TestAppendPackageKeepsExistingContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "list.yaml")
	if err := os.WriteFile(path, []byte(sampleYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AppendPackage(path, Package{ID: "OpenJS.NodeJS", Category: "Dev"}); err != nil {
		t.Fatalf("AppendPackage: %v", err)
	}
	data, _ := os.ReadFile(path)
	got := string(data)
	if !strings.Contains(got, "# 示例清单") || !strings.Contains(got, "# Game") {
		t.Errorf("注释被丢了:\n%s", got)
	}
	if !strings.Contains(got, "  - id: Git.Git") {
		t.Errorf("原有条目被改了:\n%s", got)
	}
	if !strings.Contains(got, "  - id: OpenJS.NodeJS") || !strings.Contains(got, "    category: Dev") {
		t.Errorf("新条目格式不对:\n%s", got)
	}

	m, err := ParseManifest(path)
	if err != nil {
		t.Fatalf("追加后无法解析: %v", err)
	}
	if len(m.Packages) != 3 {
		t.Errorf("包数 = %d，期望 3", len(m.Packages))
	}
	if m.Packages[2].ID != "OpenJS.NodeJS" {
		t.Errorf("最后一条 = %q", m.Packages[2].ID)
	}
}

// 写之前要留一份 .bak，用户可以自己回退。
func TestAppendPackageWritesBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "list.yaml")
	_ = os.WriteFile(path, []byte(sampleYAML), 0o644)
	if err := AppendPackage(path, Package{ID: "Foo.Bar"}); err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("没有备份: %v", err)
	}
	if string(backup) != sampleYAML {
		t.Error("备份内容与原文件不一致")
	}
}

// 纯文本清单按一行一个 ID 追加。
func TestAppendPackagePlainList(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "list.txt")
	_ = os.WriteFile(path, []byte("Git.Git\nValve.Steam\n"), 0o644)
	if err := AppendPackage(path, Package{ID: "7zip.7zip"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.HasSuffix(string(data), "7zip.7zip\n") {
		t.Errorf("纯文本追加结果 = %q", data)
	}
}

// 需要引号的值要加引号，否则 YAML 会解析错或报错。
func TestQuoteYAML(t *testing.T) {
	cases := map[string]string{
		"Git.Git":    "Git.Git",
		"a b":        `"a b"`,
		"x: y":       `"x: y"`,
		"true":       `"true"`,
		"":           `""`,
		"owner/repo": "owner/repo",
		"7zip.7zip":  "7zip.7zip",
	}
	for in, want := range cases {
		if got := quoteYAML(in); got != want {
			t.Errorf("quoteYAML(%q) = %q，期望 %q", in, got, want)
		}
	}
}

// ID 里带换行会把一条记录变成两条。
//
// 纯文本清单是「一行一个 ID」：追加 `{"id":"git\nevil"}` 会写进两行，等于
// 注入一个用户没点过的包。以前这条分支没有任何净化——`line := pkg.ID` 直接
// 拼上去，而且 TXT 清单写之前不重新解析（validateManifestText 只对 YAML 跑），
// 所以没有任何一层会拦住它。
func TestAppendPackageRejectsNewlineInID(t *testing.T) {
	dir := t.TempDir()

	// 纯 TXT 清单
	txtPath := filepath.Join(dir, "list.txt")
	const txtOrig = "ripgrep\n"
	if err := os.WriteFile(txtPath, []byte(txtOrig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AppendPackage(txtPath, Package{ID: "git\nevil"}); err == nil {
		t.Error("TXT 清单：带换行的 ID 应当被拒绝，否则会注入一条额外记录")
	}
	got, err := os.ReadFile(txtPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != txtOrig {
		t.Errorf("被拒绝之后文件不该被改动，实际:\n%q", string(got))
	}

	// YAML 清单同样拒绝：带换行的 ID 在任何格式下都没有意义。
	yamlPath := filepath.Join(dir, "list.yaml")
	const yamlOrig = "packages:\n  - id: ripgrep\n"
	if err := os.WriteFile(yamlPath, []byte(yamlOrig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AppendPackage(yamlPath, Package{ID: "git\nevil"}); err == nil {
		t.Error("YAML 清单：带换行的 ID 也应当被拒绝")
	}

	// 制表符与 NUL 一并拒绝。
	for _, bad := range []string{"git\tevil", "git\x00evil", "git\revil"} {
		if err := AppendPackage(txtPath, Package{ID: bad}); err == nil {
			t.Errorf("ID %q 含有控制字符，应当被拒绝", bad)
		}
	}

	// 正常 ID 仍然能追加——别把口子收得过紧。
	if err := AppendPackage(txtPath, Package{ID: "Git.Git"}); err != nil {
		t.Fatalf("正常 ID 追加失败: %v", err)
	}
	final, _ := os.ReadFile(txtPath)
	if !strings.Contains(string(final), "Git.Git") {
		t.Errorf("正常 ID 没有被写进去，实际:\n%q", string(final))
	}
}
