package preset

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// withTempHome points the OS config dir at a temp location for the test so
// preset.Dir() isolates from the user's real config.
func withTempHome(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	// Unix: os.UserConfigDir() prefers XDG_CONFIG_HOME over HOME/.config.
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	// Windows: os.UserConfigDir() reads %APPDATA% and ignores HOME /
	// XDG_CONFIG_HOME. Without this, tests read/write the real roaming profile
	// and pick up presets left behind by earlier runs.
	t.Setenv("APPDATA", filepath.Join(dir, "AppData", "Roaming"))
	// macOS UserConfigDir uses ~/Library/Application Support via HOME.

	// 隔离必须真的生效：否则测试会读写用户真实的预设目录，留下一堆
	// 叫 bad / toollist-x 的垃圾预设（已经发生过一次）。
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir: %v", err)
	}
	if !strings.HasPrefix(base, dir) {
		t.Fatalf("测试隔离失败：UserConfigDir() = %q，不在临时目录 %q 下", base, dir)
	}
}

func TestSaveLoadListDelete(t *testing.T) {
	withTempHome(t)

	m := &manifest.Manifest{Packages: []manifest.Package{
		{ID: "git", Kind: "formula", Category: "Dev"},
		{ID: "figma", Kind: "cask", Category: "Design"},
	}}
	if err := Save("work", m); err != nil {
		t.Fatalf("save: %v", err)
	}

	names, err := List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(names) != 1 || names[0] != "work" {
		t.Fatalf("names = %v", names)
	}

	loaded, err := Load("work")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(loaded.Packages) != 2 || loaded.Packages[1].ID != "figma" {
		t.Fatalf("loaded = %+v", loaded.Packages)
	}

	if err := Delete("work"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	names, _ = List()
	if len(names) != 0 {
		t.Fatalf("expected empty after delete, got %v", names)
	}
}

func TestLoadMissing(t *testing.T) {
	withTempHome(t)
	if _, err := Load("nope"); err == nil {
		t.Fatal("expected error for missing preset")
	}
}

func TestInvalidName(t *testing.T) {
	withTempHome(t)
	// 空格：中间允许（内置清单标题就是中文短语），首尾与连续空格不行。
	for _, bad := range []string{"", "a/b", "..", " leading", "trailing ", "double  space", "名前\t"} {
		if _, err := Path(bad); err == nil {
			t.Errorf("expected error for name %q", bad)
		}
	}
}

// 内置清单的标题带空格，改成用它当预设名之后，这类名字必须能通过校验——
// 否则"把清单存为预设"会在界面上直接报错。
func TestNameAllowsInnerSpaces(t *testing.T) {
	withTempHome(t)
	for _, ok := range []string{"Windows 新手上手软件清单", "我的 常用软件", "work 2026"} {
		if _, err := Path(ok); err != nil {
			t.Errorf("name %q 应可用，得到错误 %v", ok, err)
		}
	}
}

func TestSaveFileIsValidManifest(t *testing.T) {
	withTempHome(t)
	m := &manifest.Manifest{Packages: []manifest.Package{{ID: "go", Kind: "formula"}}}
	if err := Save("dev", m); err != nil {
		t.Fatalf("save: %v", err)
	}
	p, _ := Path("dev")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("preset file not created: %v", err)
	}
	// Round-trips through the manifest parser (format sniffing etc.).
	if _, err := manifest.ParseManifest(p); err != nil {
		t.Fatalf("saved preset fails to parse: %v", err)
	}
	// Confirm it landed under HOME-based config dir.
	if !filepath.IsAbs(p) {
		t.Fatalf("preset path not absolute: %s", p)
	}
}
