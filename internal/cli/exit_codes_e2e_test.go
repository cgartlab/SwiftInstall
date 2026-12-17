package cli

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// 退出码是脚本的契约，所以要从**命令本身**验，而不只是验映射函数：
// 一个 return err 写成 return fmt.Errorf 就会悄悄把 2 变回 1，
// 只有真跑一遍才看得见。
func TestExitCodesEndToEnd(t *testing.T) {
	// 隔离用户目录：preset 之类的命令会读 %APPDATA%\sis，不能碰用户真实的。
	// LOCALAPPDATA 也要设——诊断日志在 %LOCALAPPDATA%\sis\logs，漏了它测试会
	// 往用户真实日志里写（实测日志里出现过一条来自 `-test.paniconexit0` 的
	// `sis llm set --api-key sk-TESTLEAK…`，就是漏这一项留下的）。
	home := t.TempDir()
	// 日志目录单独管：刚退出的子进程可能还短暂持有 sis.log 的句柄，Windows 上
	// 这会让 t.TempDir() 的自动清理偶发失败（unlinkat: being used by another
	// process）。自己建、自己删，删不掉就当临时目录留给系统，不算测试失败。
	logHome, err := os.MkdirTemp("", "sis-e2e-home-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(logHome) })

	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", home)
	t.Setenv("LOCALAPPDATA", logHome)
	t.Setenv("XDG_STATE_HOME", logHome)

	manifest := filepath.Join(t.TempDir(), "m.yaml")
	if err := os.WriteFile(manifest, []byte("packages:\n  - id: git\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()

	cases := []struct {
		name string
		args []string
		want int
	}{
		{"正常执行", []string{"list", "-f", manifest, "--format", "json"}, ExitOK},
		{"清单文件不存在", []string{"list", "-f", filepath.Join(dir, "nope.yaml")}, ExitEnv},
		{"清单路径是目录", []string{"list", "-f", dir}, ExitUsage},
		{"--format 写错", []string{"list", "-f", manifest, "--format", "xml"}, ExitUsage},
		{"内置清单 id 不存在", []string{"toollist", "show", "bogus-id"}, ExitUsage},
		{"校验不存在的内置清单", []string{"toollist", "verify", "bogus-id"}, ExitUsage},
		{"体检指定不存在的清单", []string{"audit", "--toollist", "bogus-id"}, ExitUsage},
		{"搜索缺关键词", []string{"search", ""}, ExitUsage},
		{"预设不存在", []string{"preset", "show", "no-such-preset"}, ExitUsage},
		{"命令名写错", []string{"instal"}, ExitUsage},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := newRootCmd("test", "test", "test")
			cmd.SetArgs(tc.args)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			err := cmd.Execute()
			// 生产路径里 Execute() 会再过一遍 humanizeError（把 cobra 的英文报错
			// 翻成中文、打上用法退出码）。这里照做——否则测的是现实中不存在的
			// 那条路径，`sis instal` 会被误判成退出码 1。
			if err != nil {
				err = humanizeError(err)
			}
			if got := ExitCodeOf(err); got != tc.want {
				t.Fatalf("sis %v → 退出码 %d, want %d（err=%v）",
					tc.args, got, tc.want, err)
			}
		})
	}
}

// 同一类拒绝——「当前没有能回答的人」——在 install / uninstall / residue /
// preset 上必须给同一个退出码。
//
// preset 以前用的是 fmt.Errorf（→1），其余命令是 usageErrorf（→2，ExitUsage）。
// 脚本里因此没法统一判断「是不是少写了 --yes」：一个当成运行时失败、
// 一个当成调用方式不对。
func TestNonInteractiveRefusalIsConsistent(t *testing.T) {
	dir := t.TempDir()
	mf := filepath.Join(dir, "m.yaml")
	if err := os.WriteFile(mf, []byte("packages:\n  - id: git\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 先存一个预设（不存在时不会询问，非交互也能成功）。
	save := newRootCmd("t", "t", "t")
	save.SetArgs([]string{"preset", "save", "t86", "-f", mf})
	save.SetOut(io.Discard)
	save.SetErr(io.Discard)
	if err := save.Execute(); err != nil {
		t.Fatalf("preset save: %v", err)
	}

	// 再删它：没有终端可回答，必须拒绝，且退出码是 ExitUsage。
	del := newRootCmd("t", "t", "t")
	del.SetArgs([]string{"preset", "delete", "t86"})
	del.SetOut(io.Discard)
	del.SetErr(io.Discard)
	err := del.Execute()
	if err == nil {
		t.Fatal("非交互环境下删除预设应当被拒绝")
	}
	if err = humanizeError(err); err != nil {
		if got := ExitCodeOf(err); got != ExitUsage {
			t.Errorf("删除预设的退出码 = %d，want %d（ExitUsage）——与 install/uninstall 不一致",
				got, ExitUsage)
		}
	}
}
