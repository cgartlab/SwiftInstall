package residue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustMkdirAll(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
}

// 根目录内部的条目可以删。
func TestRemoveDeletesInsideRoot(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "Vendor.App")
	mustMkdirAll(t, filepath.Join(target, "cache"))
	if err := os.WriteFile(filepath.Join(target, "cache", "x.bin"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := Remove([]Entry{{Path: target, Size: 5}}, []string{root})
	if len(res.Paths) != 1 {
		t.Fatalf("应删除 1 项，得到 %+v", res)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Errorf("目录仍然存在")
	}
	if res.Freed != 5 {
		t.Errorf("Freed = %d，期望 5", res.Freed)
	}
}

// 这些情况一律拒绝——删错用户数据是不可逆的。
func TestRemoveRefusesDangerousPaths(t *testing.T) {
	root := t.TempDir()

	// 根下第一层的普通目录是**允许**删除的（那正是扫描结果），
	// 这里只验证真正危险的几类：根本身、越界、受保护名、带上级引用。
	allowed := filepath.Join(root, "Public")
	mustMkdirAll(t, allowed)

	other := t.TempDir()
	outside := filepath.Join(other, "Vendor.App")
	mustMkdirAll(t, outside)

	cases := []struct {
		name string
		path string
	}{
		{"根目录本身", root},
		{"不在任何根里", outside},
		{"受保护目录名", filepath.Join(root, "Documents", "Vendor.App")},
		{"带上级引用", filepath.Join(root, "A", "..", "..", "evil")},
	}
	for _, c := range cases {
		mustMkdirAll(t, c.path)
		res := Remove([]Entry{{Path: c.path, Size: 1}}, []string{root})
		if len(res.Paths) != 0 {
			t.Errorf("%s 不应被删除，但被删了：%+v", c.name, res.Paths)
		}
		if len(res.Refused) == 0 {
			t.Errorf("%s 应给出拒绝原因", c.name)
		}
	}

	_ = allowed
	// 被拒绝的目录必须仍然存在
	for _, p := range []string{outside} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s 被误删了", p)
		}
	}
}

// 拒绝理由要能读懂：用户需要知道为什么不删，而不是一串英文。
func TestRemoveRefusalReasonsAreChinese(t *testing.T) {
	root := t.TempDir()
	res := Remove([]Entry{{Path: root}}, []string{root})
	if len(res.Refused) != 1 {
		t.Fatalf("期望 1 条拒绝，得到 %+v", res)
	}
	reason := res.Refused[0]
	hasHan := false
	for _, r := range reason {
		if r >= 0x4E00 && r <= 0x9FFF {
			hasHan = true
			break
		}
	}
	if !hasHan {
		t.Errorf("拒绝理由应为中文：%q", reason)
	}
}

// 删除不存在的条目不该panic，也不该算作删除成功。
func TestRemoveMissingPathIsNotSuccess(t *testing.T) {
	root := t.TempDir()
	ghost := filepath.Join(root, "Vendor.App")
	res := Remove([]Entry{{Path: ghost}}, []string{root})
	if len(res.Paths) != 0 {
		t.Errorf("不存在的路径不应计入已删除：%+v", res)
	}
	if len(res.Failed) == 0 && len(res.Refused) == 0 {
		t.Errorf("不存在的路径应有说明，得到 %+v", res)
	}
}

func TestUnsafeReason(t *testing.T) {
	root := t.TempDir()
	ok := filepath.Join(root, "App", "Data")
	if r := unsafeReason(ok, []string{root}); r != "" {
		t.Errorf("根内两级应允许，得到 %q", r)
	}
	if r := unsafeReason(root, []string{root}); r == "" || !strings.Contains(r, "根目录") {
		t.Errorf("根目录本身应被拒绝，得到 %q", r)
	}
}

// 保护名单必须覆盖 macOS 与 Linux 的系统/家目录名。
//
// 默认扫描根本来就是 ~/Library/Caches 这类具体子目录，所以这些名字平时不会
// 出现在相对路径里。加它们是为了「万一根被放宽」——比如将来有人加一个
// --root 开关，或者扫描根改成 ~/Library。`sis residue --purge` 是唯一会真删
// 用户数据的功能，纵深防御比省几行更值。
//
// 以前名单里只有 Windows 名字（appdata / program files / programdata），
// macOS 的 library、caches、keychains 一个都没有。
func TestProtectedNamesCoverMacOSAndLinux(t *testing.T) {
	root := t.TempDir()

	mustMkdirAll(t, filepath.Join(root, "Vendor.App")) // 对照组：普通目录应当允许

	cases := []struct{ name, path string }{
		{"macOS ~/Library", filepath.Join(root, "Library", "Vendor.App")},
		{"macOS Caches", filepath.Join(root, "Caches", "Vendor.App")},
		{"macOS Application Support", filepath.Join(root, "Application Support", "Vendor.App")},
		{"macOS Keychains", filepath.Join(root, "Keychains")},
		{"Linux .config", filepath.Join(root, ".config", "vendor")},
		{"Linux /usr", filepath.Join(root, "usr", "share")},
		{"Linux /etc", filepath.Join(root, "etc", "vendor")},
	}
	for _, tc := range cases {
		mustMkdirAll(t, tc.path)
		if reason := unsafeReason(tc.path, []string{root}); reason == "" {
			t.Errorf("%s（%s）没有被拒绝——受保护目录名没覆盖到", tc.name, tc.path)
		}
	}

	// 对照组仍然可删：加上保护名之后，普通目录不能被误伤。
	ok := filepath.Join(root, "Vendor.App")
	if reason := unsafeReason(ok, []string{root}); reason != "" {
		t.Errorf("普通目录 %s 被误拒：%s", ok, reason)
	}
}

// %PROGRAMDATA% 下的系统目录必须受保护。
//
// DefaultRoots 在 Windows 上把 PROGRAMDATA 当扫描根，所以那里的每个一级目录
// 都会成为「残留」候选。实测本机：Package Cache 369 MB（Windows Installer
// 的原始安装包缓存，删了会导致已装程序无法修复/卸载）、Microsoft 1.3 GB、
// USOShared 82 MB（Windows Update）。审计 SEC-09 报的就是这一条。
func TestProtectedNamesCoverProgramData(t *testing.T) {
	root := t.TempDir()

	cases := []string{
		"Package Cache",
		"Microsoft",
		"Packages",
		"USOShared",
		"Microsoft.NET",
		"Common Files",
	}
	for _, name := range cases {
		p := filepath.Join(root, name, "Vendor.App")
		mustMkdirAll(t, p)
		if reason := unsafeReason(p, []string{root}); reason == "" {
			t.Errorf("%s 下的路径没有被拒绝——%s 会被 --purge 删掉", name, name)
		}
		// 目录本身（作为扫描根下的一级条目）也必须被拒。
		dir := filepath.Join(root, name)
		if reason := unsafeReason(dir, []string{root}); reason == "" {
			t.Errorf("一级目录 %q 没有被拒绝", name)
		}
	}

	// 对照组：普通厂商目录仍然可删。
	ok := filepath.Join(root, "Vendor.App")
	mustMkdirAll(t, ok)
	if reason := unsafeReason(ok, []string{root}); reason != "" {
		t.Errorf("普通目录 %s 被误拒：%s", ok, reason)
	}
}
