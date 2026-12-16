package update

import (
	"os"
	"path/filepath"
	"testing"
)

// 断电 / 被杀进程 / 被安全软件打断，可能停在「当前程序已改名成 .old-、新版本
// 还没改名过来」的那一步。此时 sis.exe 不见了，程序彻底打不开——下次启动
// 必须能自己把备份改回来，否则用户只能去论坛问「点了没反应」。
func TestCleanupRestoresInterruptedSwap(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "sis.exe")
	backup := filepath.Join(dir, "sis.exe.old-20250101-120000")
	if err := os.WriteFile(backup, []byte("old-build"), 0o755); err != nil {
		t.Fatal(err)
	}

	removed := cleanupLeftovers(target, "")

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("中断后没有恢复 %s: %v", target, err)
	}
	if string(got) != "old-build" {
		t.Fatalf("恢复出来的内容不对：%q", got)
	}
	for _, r := range removed {
		if r == target {
			t.Fatalf("刚恢复的程序被当成残留删掉了")
		}
	}
	if _, err := os.Stat(backup); !os.IsNotExist(err) {
		t.Errorf("备份没有改名（应当已经变成 %s）", filepath.Base(target))
	}
}

// 有两个备份时取时间戳最新的那个。
func TestRestoreLatestBackupPicksNewest(t *testing.T) {
	dir := t.TempDir()
	base := "sis.exe"
	for _, name := range []string{"sis.exe.old-20250101-120000", "sis.exe.old-20250601-090000"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := restoreLatestBackup(dir, base); !ok {
		t.Fatal("没有恢复任何备份")
	}
	got, err := os.ReadFile(filepath.Join(dir, base))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "sis.exe.old-20250601-090000" {
		t.Fatalf("恢复的是 %q，应当是最新那份", got)
	}
}

// 目标还在时不能乱动：那是正常运行路径，恢复逻辑不该抢戏。
func TestCleanupLeavesWorkingProgramAlone(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "sis.exe")
	if err := os.WriteFile(target, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, "sis.exe.old-20250101-120000")
	if err := os.WriteFile(stale, []byte("stale"), 0o755); err != nil {
		t.Fatal(err)
	}

	removed := cleanupLeftovers(target, "")

	got, _ := os.ReadFile(target)
	if string(got) != "current" {
		t.Fatalf("正常运行的程序被改动了：%q", got)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("过期的备份没有被清掉")
	}
	found := false
	for _, r := range removed {
		if r == stale {
			found = true
		}
	}
	if !found {
		t.Errorf("removed 里没有记录被清掉的备份：%v", removed)
	}
}
