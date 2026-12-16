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
	// 隔离配置目录：preset 之类的命令会读 %APPDATA%\sis，不能碰用户真实的。
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", home)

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
