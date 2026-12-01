package update

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// swapRename replaces the package's rename indirection for one test and fails
// the nth call, simulating a file that cannot be moved (an antivirus lock, a
// read-only folder). It returns a func restoring the real implementation.
func swapRename(t *testing.T, failCall int, calls *int) {
	t.Helper()
	orig := renameFile
	renameFile = func(oldpath, newpath string) error {
		*calls = *calls + 1
		if *calls == failCall {
			return errors.New("模拟：文件被占用")
		}
		return orig(oldpath, newpath)
	}
	t.Cleanup(func() { renameFile = orig })
}

func TestReplaceExecutableSwapsAndKeepsBackup(t *testing.T) {
	dir := t.TempDir()
	target := writeFile(t, dir, "sis.exe", []byte("MZ-old-build"))
	staged := writeFile(t, dir, "sis.exe.new-20260101-000000", []byte("MZ-new-build"))

	oldPath, err := replaceExecutable(target, staged)
	if err != nil {
		t.Fatalf("replaceExecutable: %v", err)
	}
	if got := readFile(t, target); got != "MZ-new-build" {
		t.Errorf("target content = %q, want the new build", got)
	}
	if !strings.Contains(oldPath, ".old-") {
		t.Errorf("backup path = %q, want a .old- suffix", oldPath)
	}
	if got := readFile(t, oldPath); got != "MZ-old-build" {
		t.Errorf("backup content = %q, want the previous build", got)
	}
}

// TestReplaceRestoresProgramWhenInstallFails is the failure that matters: the
// old program has been renamed and the new one cannot be put in place. The user
// must still have a working program afterwards.
func TestReplaceRestoresProgramWhenInstallFails(t *testing.T) {
	dir := t.TempDir()
	target := writeFile(t, dir, "sis.exe", []byte("MZ-old-build"))
	staged := writeFile(t, dir, "sis.exe.new-20260101-000000", []byte("MZ-new-build"))

	calls := 0
	swapRename(t, 2, &calls) // 1: target→backup, 2: staged→target fails, 3: restore

	oldPath, err := replaceExecutable(target, staged)
	if err == nil {
		t.Fatal("replaceExecutable succeeded, want failure")
	}
	if oldPath != "" {
		t.Errorf("oldPath = %q, want empty on failure", oldPath)
	}
	if !strings.Contains(err.Error(), "原程序已恢复") {
		t.Errorf("error = %q, want it to state the program was restored", err)
	}
	if got := readFile(t, target); got != "MZ-old-build" {
		t.Errorf("target content = %q, want the old build restored", got)
	}
	// Restoring consumes the backup name: nothing may be left behind.
	for _, name := range listDir(t, dir) {
		if strings.Contains(name, ".old-") {
			t.Errorf("leftover backup after successful restore: %s", name)
		}
	}
}

// TestReplaceReportsWhenRestoreAlsoFails: if even the restore fails, the error
// must say where the program still is, because that file is the only copy.
func TestReplaceReportsWhenRestoreAlsoFails(t *testing.T) {
	dir := t.TempDir()
	target := writeFile(t, dir, "sis.exe", []byte("MZ-old-build"))
	staged := writeFile(t, dir, "sis.exe.new-20260101-000000", []byte("MZ-new-build"))

	calls := 0
	orig := renameFile
	renameFile = func(oldpath, newpath string) error {
		calls++
		// 1: target→backup succeeds; 2: staged→target fails; 3: restore fails.
		if calls == 2 || calls == 3 {
			return errors.New("模拟：文件被占用")
		}
		return orig(oldpath, newpath)
	}
	t.Cleanup(func() { renameFile = orig })

	oldPath, err := replaceExecutable(target, staged)
	if err == nil {
		t.Fatal("replaceExecutable succeeded, want failure")
	}
	if oldPath != "" {
		t.Errorf("oldPath = %q, want empty (the caller has no backup to report)", oldPath)
	}
	if !strings.Contains(err.Error(), "无法把原程序恢复") {
		t.Errorf("error = %q, want it to explain that restoration failed", err)
	}
	if !strings.Contains(err.Error(), "请手动") {
		t.Errorf("error = %q, want manual recovery instructions", err)
	}
	// The previous build still exists under the backup name.
	var backup string
	for _, name := range listDir(t, dir) {
		if strings.Contains(name, ".old-") {
			backup = filepath.Join(dir, name)
		}
	}
	if backup == "" {
		t.Fatal("backup file disappeared; the only working build is lost")
	}
	if got := readFile(t, backup); got != "MZ-old-build" {
		t.Errorf("backup content = %q", got)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Errorf("target should be absent after a failed restore (err=%v)", err)
	}
}

func TestReplaceMissingTarget(t *testing.T) {
	dir := t.TempDir()
	staged := writeFile(t, dir, "sis.exe.new-x", []byte("MZ-new"))
	if _, err := replaceExecutable(filepath.Join(dir, "nope.exe"), staged); err == nil {
		t.Fatal("replaceExecutable succeeded without a target")
	} else if !strings.Contains(err.Error(), "找不到当前程序") {
		t.Errorf("error = %q", err)
	}
}

func TestBackupPathIsUnique(t *testing.T) {
	dir := t.TempDir()
	target := writeFile(t, dir, "sis.exe", []byte("MZ"))
	first := backupPath(target)
	if first == target {
		t.Fatal("backupPath returned the target itself")
	}
	if err := os.WriteFile(first, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	second := backupPath(target)
	if second == first {
		t.Fatal("backupPath reused an existing path")
	}
}

func TestCleanupOldFilesRemovesLeftoversButNotTheProgram(t *testing.T) {
	dir := t.TempDir()
	target := writeFile(t, dir, "sis.exe", []byte("MZ-current"))
	staleOld := writeFile(t, dir, "sis.exe.old-20250101-000000", []byte("MZ-ancient"))
	staleNew := writeFile(t, dir, "sis.exe.new-20250101-000000", []byte("MZ-half"))
	unrelated := writeFile(t, dir, "other.exe", []byte("MZ-other"))

	removed := CleanupOldFiles(target)
	if len(removed) != 2 {
		t.Errorf("removed %v, want the two leftovers", removed)
	}
	for _, p := range []string{staleOld, staleNew} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s still exists after cleanup (err=%v)", p, err)
		}
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("cleanup removed the program itself: %v", err)
	}
	if _, err := os.Stat(unrelated); err != nil {
		t.Errorf("cleanup removed an unrelated file: %v", err)
	}
}

// TestCleanupKeepsCurrentBackup: the backup made moments ago is the running
// program's only copy, so a cleanup sweep must not delete it.
func TestCleanupKeepsCurrentBackup(t *testing.T) {
	dir := t.TempDir()
	target := writeFile(t, dir, "sis.exe", []byte("MZ-new"))
	keep := writeFile(t, dir, "sis.exe.old-20260101-000000", []byte("MZ-old"))
	stale := writeFile(t, dir, "sis.exe.old-20250101-000000", []byte("MZ-ancient"))

	cleanupLeftovers(target, keep)

	if _, err := os.Stat(keep); err != nil {
		t.Errorf("current backup was removed: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale backup still exists (err=%v)", err)
	}
}
