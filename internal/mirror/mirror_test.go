package mirror

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyRestoreIdempotent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	// Make zshrc exist so sourcing is exercised.
	rc := filepath.Join(dir, ".zshrc")
	if err := os.WriteFile(rc, []byte("# existing\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	done, err := Apply()
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if len(done) == 0 {
		t.Fatal("apply produced no steps")
	}
	env, _ := EnvFile()
	if _, err := os.Stat(env); err != nil {
		t.Fatalf("env file not created: %v", err)
	}
	data, _ := os.ReadFile(rc)
	if !strings.Contains(string(data), beginMarker) {
		t.Fatal("rc not sourced")
	}
	// Apply again must not duplicate the block.
	_, _ = Apply()
	data2, _ := os.ReadFile(rc)
	if strings.Count(string(data2), beginMarker) != 1 {
		t.Fatalf("block duplicated: %d", strings.Count(string(data2), beginMarker))
	}

	_, err = Restore()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if _, err := os.Stat(env); !os.IsNotExist(err) {
		t.Fatal("env file not removed")
	}
	data3, _ := os.ReadFile(rc)
	if strings.Contains(string(data3), beginMarker) {
		t.Fatal("block not removed on restore")
	}
}

func TestEnvContentHasMirrors(t *testing.T) {
	c := envContent()
	for _, want := range []string{"HOMEBREW_BOTTLE_DOMAIN", "SIS_GH_PROXY", "mirrors.ustc.edu.cn"} {
		if !strings.Contains(c, want) {
			t.Errorf("env missing %s", want)
		}
	}
}

// 会改用户 shell rc 的命令，最该断言的是「用户原有内容还在」。
// 原来那条 TestApplyRestoreIdempotent 只验证了块被删掉，没验证这一点。
func TestRestoreKeepsUserContent(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".zshrc")
	const before = "# 我的配置\nexport FOO=1\nalias ll='ls -l'\n"
	const after = "# 写在块后面的内容也要留下\nexport BAR=2\n"
	// 块夹在两段用户内容之间——removeSourced 会连块前的一个换行一起裁掉，
	// 如果裁错了就会吃掉用户的最后一行。
	block := beginMarker + "\n[ -f \"/x/env\" ] && source \"/x/env\"\n" + endMarker + "\n"
	if err := os.WriteFile(rc, []byte(before+block+after), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := removeSourced(rc); err != nil {
		t.Fatalf("removeSourced: %v", err)
	}
	data, err := os.ReadFile(rc)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	if strings.Contains(got, beginMarker) || strings.Contains(got, endMarker) {
		t.Errorf("标记块没删干净:\n%q", got)
	}
	for _, want := range []string{"# 我的配置", "export FOO=1", "alias ll='ls -l'", "# 写在块后面的内容", "export BAR=2"} {
		if !strings.Contains(got, want) {
			t.Errorf("用户内容 %q 被吃掉了，剩下的:\n%q", want, got)
		}
	}
}

// 块不完整（只有开始标记、没有结束标记）时不能乱删——宁可留着，
// 也不能把标记之后的用户内容当块的一部分删掉。
func TestRemoveSourcedLeavesBrokenBlockAlone(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".zshrc")
	const userTail = "export KEEP=me\n"
	if err := os.WriteFile(rc, []byte("# mine\n"+beginMarker+"\nsource /x\n"+userTail), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := removeSourced(rc); err != nil {
		t.Fatalf("removeSourced: %v", err)
	}
	data, _ := os.ReadFile(rc)
	if !strings.Contains(string(data), userTail) {
		t.Errorf("块不完整时不该动用户内容，剩下:\n%q", string(data))
	}
}

// 多个块（历史遗留）都要删干净。
func TestRemoveSourcedRemovesAllBlocks(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".zshrc")
	blk := beginMarker + "\nsource /x\n" + endMarker + "\n"
	if err := os.WriteFile(rc, []byte("a\n"+blk+"b\n"+blk+"c\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := removeSourced(rc); err != nil {
		t.Fatalf("removeSourced: %v", err)
	}
	data, _ := os.ReadFile(rc)
	if strings.Contains(string(data), beginMarker) {
		t.Errorf("还有块没删:\n%q", string(data))
	}
	for _, want := range []string{"a", "b", "c"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("用户内容 %q 丢了:\n%q", want, string(data))
		}
	}
}
