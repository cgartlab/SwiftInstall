package backend

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 夹具取自 Homebrew 官方 API（formulae.brew.sh），字段与 `brew info --json=v2`
// 里的条目同构。brew 命令本身只在 macOS 上有，但这些 JSON 在任何平台都能测。
func readFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("读夹具失败: %v", err)
	}
	return strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
}

// brew info --json=v2 的外层是 {"formulae":[...]} 或 {"casks":[...]}，
// 而 formulae.brew.sh 直接返回条目本身——这里补上外层包装。
func wrap(key, body string) string { return `{"` + key + `":[` + body + `]}` }

func TestParseBrewInfoFormula(t *testing.T) {
	out := wrap("formulae", readFixture(t, "brew-info-git.json"))
	info, repo, subdir, err := parseBrewInfo(out, "git")
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if info.Kind != "formula" {
		t.Errorf("Kind = %q, want formula", info.Kind)
	}
	if info.Name != "git" {
		t.Errorf("Name = %q", info.Name)
	}
	if info.Desc == "" || !strings.Contains(strings.ToLower(info.Desc), "revision control") {
		t.Errorf("Desc = %q", info.Desc)
	}
	if info.Homepage != "https://git-scm.com" {
		t.Errorf("Homepage = %q", info.Homepage)
	}
	if info.Version == "" {
		t.Error("Version 为空")
	}
	if info.SourceURL == "" {
		t.Error("SourceURL 为空：更新历史拿不到源码地址")
	}
	if repo != "Homebrew/homebrew-core" || subdir != "Formula" {
		t.Errorf("repo/subdir = %q/%q", repo, subdir)
	}
}

func TestParseBrewInfoCask(t *testing.T) {
	out := wrap("casks", readFixture(t, "brew-cask-vscode.json"))
	info, repo, subdir, err := parseBrewInfo(out, "visual-studio-code")
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if info.Kind != "cask" {
		t.Errorf("Kind = %q, want cask", info.Kind)
	}
	if info.Version == "" {
		t.Error("Version 为空")
	}
	if info.Desc == "" {
		t.Error("Desc 为空")
	}
	if repo != "Homebrew/homebrew-cask" || subdir != "Casks" {
		t.Errorf("repo/subdir = %q/%q", repo, subdir)
	}
}

// 两条通道同时有内容时以 formula 为准（同名包不会两边都有，但顺序要确定）。
func TestParseBrewInfoPrefersFormula(t *testing.T) {
	f := readFixture(t, "brew-info-git.json")
	c := readFixture(t, "brew-cask-vscode.json")
	out := `{"formulae":[` + f + `],"casks":[` + c + `]}`
	info, _, _, err := parseBrewInfo(out, "git")
	if err != nil {
		t.Fatal(err)
	}
	if info.Kind != "formula" {
		t.Errorf("Kind = %q，want formula（先 formula 后 cask）", info.Kind)
	}
}

func TestParseBrewInfoErrors(t *testing.T) {
	if _, _, _, err := parseBrewInfo(`{"formulae":[],"casks":[]}`, "nope"); err == nil {
		t.Error("两条通道都空时必须报错")
	}
	if _, _, _, err := parseBrewInfo("not json", "git"); err == nil {
		t.Error("坏 JSON 必须报错")
	}
	if _, _, _, err := parseBrewInfo("", "git"); err == nil {
		t.Error("空输出必须报错")
	}
}
