package preset

import (
	"os"
	"path/filepath"
	"testing"
)

// A corrupt preset file must not break listing; loading it must return an error.
func TestCorruptPresetTolerated(t *testing.T) {
	// 必须用 withTempHome：Windows 上 os.UserConfigDir() 读的是 %APPDATA%，
	// 只设 HOME 会让这个测试把 bad.yaml 写进用户真实的预设目录。
	withTempHome(t)

	dir, err := os.UserConfigDir()
	if err != nil {
		t.Skipf("no user config dir: %v", err)
	}
	pdir := filepath.Join(dir, "sis", "presets")
	if err := os.MkdirAll(pdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pdir, "bad.yaml"), []byte("a: [1, 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	names, err := List()
	if err != nil {
		t.Fatalf("List should tolerate corrupt file, got %v", err)
	}
	found := false
	for _, n := range names {
		if n == "bad" {
			found = true
		}
	}
	if !found {
		t.Errorf("List should include 'bad', got %v", names)
	}
	if _, err := Load("bad"); err == nil {
		t.Error("Load of corrupt preset should error")
	}
}
