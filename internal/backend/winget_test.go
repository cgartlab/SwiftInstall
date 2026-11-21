package backend

import (
	"os/exec"
	"reflect"
	"testing"
)

func TestWingetListArgs(t *testing.T) {
	got := wingetListArgs("Microsoft.VisualStudioCode")
	want := []string{"list", "--id", "Microsoft.VisualStudioCode", "--exact", "--accept-source-agreements"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("list args = %v, want %v", got, want)
	}
}

func TestWingetInstallArgs(t *testing.T) {
	got := wingetInstallArgs("7zip.7zip", InstallOptions{})
	want := []string{
		"install", "--id", "7zip.7zip", "--exact", "--silent",
		"--accept-package-agreements", "--accept-source-agreements",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("install args = %v, want %v", got, want)
	}
}

func TestWingetInstallArgsProxy(t *testing.T) {
	got := wingetInstallArgs("7zip.7zip", InstallOptions{Proxy: "http://127.0.0.1:7890"})
	last := got[len(got)-2:]
	if last[0] != "--proxy" || last[1] != "http://127.0.0.1:7890" {
		t.Fatalf("proxy 未按 --proxy <value> 追加：%v", got)
	}
}

func TestWingetUninstallArgs(t *testing.T) {
	got := wingetUninstallArgs("7zip.7zip")
	want := []string{"uninstall", "--id", "7zip.7zip", "--exact", "--silent"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("uninstall args = %v, want %v", got, want)
	}
}

// 带空格/引号的 ID 必须原样作为单个参数，不能被拆开（无 shell 注入面）。
func TestWingetArgsKeepIDAsSingleArgument(t *testing.T) {
	weird := `Foo; rm -rf /`
	for _, args := range [][]string{
		wingetInstallArgs(weird, InstallOptions{}),
		wingetUninstallArgs(weird),
		wingetListArgs(weird),
	} {
		found := false
		for _, a := range args {
			if a == weird {
				found = true
			}
		}
		if !found {
			t.Fatalf("ID 没有被当作单个参数保留：%v", args)
		}
	}
}

// 真实 exec.Command 的 argv：ID 必须是独立元素，不能整体拼成一个字符串。
func TestWingetArgsReachExecAsSeparateArgv(t *testing.T) {
	weird := `a b; c && d | e`
	cmd := exec.Command("winget", wingetInstallArgs(weird, InstallOptions{})...)
	if len(cmd.Args) != 8 {
		t.Fatalf("argv 数量 = %d, want 8（程序名 + 7 个参数）：%v", len(cmd.Args), cmd.Args)
	}
	if cmd.Args[3] != weird {
		t.Fatalf("argv[3] = %q, want %q", cmd.Args[3], weird)
	}
}
