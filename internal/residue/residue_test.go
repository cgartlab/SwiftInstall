package residue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
}

func TestScanFindsDirectoriesByPackageName(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"Git/config":                    "x",
		"SomeOtherApp/data":             "y",
		"NodeJS/cache/a":                "zz",
		"unrelated/deep/inside/gitfile": "no",
	})

	entries, err := Scan([]string{"Git.Git", "OpenJS.NodeJS"}, Options{Roots: []string{root}})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %+v, want 2 (Git and NodeJS)", entries)
	}
	// Sorted by package then path.
	if entries[0].Package != "Git.Git" || filepath.Base(entries[0].Path) != "Git" {
		t.Errorf("first entry = %+v", entries[0])
	}
	if entries[1].Package != "OpenJS.NodeJS" {
		t.Errorf("second entry = %+v", entries[1])
	}
	if entries[1].Size != 2 {
		t.Errorf("size = %d, want 2 (contents of NodeJS tree)", entries[1].Size)
	}
	for _, e := range entries {
		if e.Kind != "目录" {
			t.Errorf("kind = %q, want 目录", e.Kind)
		}
		if e.Reason == "" {
			t.Errorf("entry without a reason: %+v", e)
		}
	}
}

// TestScanDoesNotSubstringMatch guards against "git" claiming "digital-garden",
// which would make the report useless noise.
func TestScanDoesNotSubstringMatch(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"digital-garden/notes": "x",
		"gitlab-runner/conf":   "y",
	})
	entries, _ := Scan([]string{"Git.Git"}, Options{Roots: []string{root}})
	if len(entries) != 0 {
		t.Errorf("substring matches should be ignored, got %+v", entries)
	}
}

func TestScanNormalisesSeparators(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"Visual Studio Code/Cache": "x",
	})
	entries, _ := Scan([]string{"Microsoft.VisualStudioCode"}, Options{Roots: []string{root}})
	if len(entries) != 1 {
		t.Fatalf("entries = %+v, want 1", entries)
	}
	if entries[0].Package != "Microsoft.VisualStudioCode" {
		t.Errorf("package = %q", entries[0].Package)
	}
}

func TestScanSkipsShortNames(t *testing.T) {
	// A two-letter package short name would match half the disk.
	root := t.TempDir()
	writeTree(t, root, map[string]string{"ab/x": "1"})
	entries, _ := Scan([]string{"Vendor.ab"}, Options{Roots: []string{root}})
	if len(entries) != 0 {
		t.Errorf("short names must not be matched, got %+v", entries)
	}
}

func TestScanToleratesMissingRoot(t *testing.T) {
	entries, err := Scan([]string{"Git.Git"}, Options{Roots: []string{filepath.Join(t.TempDir(), "nope")}})
	if err != nil {
		t.Errorf("missing root should not be an error: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %+v", entries)
	}
}

func TestScanDeduplicatesPaths(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"Git/x": "1"})
	// Two IDs that both point at the same directory.
	entries, _ := Scan([]string{"Git.Git", "Git.Git.Extra"}, Options{Roots: []string{root}})
	if len(entries) != 1 {
		t.Errorf("same path reported %d times: %+v", len(entries), entries)
	}
}

func TestHumanSize(t *testing.T) {
	cases := map[int64]string{
		0:         "0 B",
		512:       "512 B",
		1024:      "1 KB",
		1536:      "1.5 KB",
		1048576:   "1 MB",
		12 << 20:  "12 MB",
		300 << 20: "300 MB",
		2 << 30:   "2 GB",
	}
	for in, want := range cases {
		if got := HumanSize(in); got != want {
			t.Errorf("HumanSize(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestDefaultRootsExistAndAreDirs(t *testing.T) {
	for _, r := range DefaultRoots() {
		fi, err := os.Stat(r)
		if err != nil || !fi.IsDir() {
			t.Errorf("root %q is not a directory", r)
		}
	}
}

// --purge 会真删数据，报告里的理由必须说清「是 ID 完全一致，还是从末段推的」。
// 以前两种情况都写「名称完全匹配」，等于把推断说成事实。
func TestScanReasonDistinguishesFullAndShortMatch(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Gyan.FFmpeg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "FFmpeg"), 0o755); err != nil {
		t.Fatal(err)
	}

	entries, err := Scan([]string{"Gyan.FFmpeg"}, Options{Roots: []string{root}})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("命中 %d 条，want 2：%+v", len(entries), entries)
	}

	byDir := map[string]Entry{}
	for _, e := range entries {
		byDir[filepath.Base(e.Path)] = e
	}

	full, ok := byDir["Gyan.FFmpeg"]
	if !ok {
		t.Fatal("没有命中 Gyan.FFmpeg")
	}
	if !strings.Contains(full.Reason, "包 ID 一致") {
		t.Errorf("全 ID 命中的理由应当是「与包 ID 一致」，实际 %q", full.Reason)
	}

	short, ok := byDir["FFmpeg"]
	if !ok {
		t.Fatal("没有命中 FFmpeg")
	}
	if !strings.Contains(short.Reason, "末段") {
		t.Errorf("末段命中的理由应当写明是推断，实际 %q", short.Reason)
	}
	if !strings.Contains(short.Reason, "Gyan.FFmpeg") {
		t.Errorf("末段命中的理由应当写明是从哪个 ID 推的，实际 %q", short.Reason)
	}
}
