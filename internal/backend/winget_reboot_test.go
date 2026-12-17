package backend

import (
	"context"
	"strings"
	"testing"
)

// winget 在装完需重启时并不返回 0x8A150109：它在 ReportInstallerResult 里把
// 那个码折叠成 S_OK，只在输出里留一行提示。上游自己的 E2E 断言就是
// ExitCode == S_OK 且 stdout 含 "Restart your PC to finish installation."。
//
// 不认这一条，needsReboot 永远是 0：命令行不提示重启，窗口里「重启后生效」
// 的徽标永不出现，随后复核还会把它列成「报告成功但查不到」。
func TestWingetInstallDetectsRestartFromOutput(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("正在安装…\n已成功安装。\nRestart your PC to finish installation.\n")
	}))

	_, err := w.Install(context.Background(), "Foo.Bar", InstallOptions{})
	if err == nil {
		t.Fatal("安装输出里有重启提示，却没有被识别成「需要重启」")
	}
	if !IsRebootRequired(err) {
		t.Fatalf("err = %v，want RebootRequiredError", err)
	}
	// 退出码是成功的，所以不该在提示里报「退出码 0」。
	if strings.Contains(err.Error(), "退出码") {
		t.Errorf("重启提示里不该出现退出码：%q", err.Error())
	}
}

// 中文系统的 winget 输出同样要认。
func TestWingetInstallDetectsLocalizedRestart(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("安装成功。\n请重启电脑以完成安装。\n")
	}))
	if _, err := w.Install(context.Background(), "Foo.Bar", InstallOptions{}); !IsRebootRequired(err) {
		t.Fatalf("err = %v，want RebootRequiredError", err)
	}
}

// 普通成功不能被误判成需要重启，否则每装一个软件都会提示重启。
func TestWingetInstallCleanSuccessIsNotReboot(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("已成功安装\n")
	}))
	if _, err := w.Install(context.Background(), "Foo.Bar", InstallOptions{}); err != nil {
		t.Fatalf("普通成功返回了错误：%v", err)
	}
}
