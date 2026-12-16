package backend

import (
	"strings"
	"testing"
)

// .pkg 类 cask（sfm 之类）内部要 sudo，而子进程的 stdin 是空设备时 sudo 只会
// 甩一句英文。用户看到 "brew exited with code 1: sudo: a terminal is required"
// 完全不知道该怎么办——这里断言我们换成了能照做的说法。
func TestBrewExitErrorExplainsSudo(t *testing.T) {
	for _, stderr := range []string{
		"sudo: a terminal is required to read the password",
		"sudo: a password is required",
		"sudo: no tty present and no askpass program specified",
	} {
		err := &brewExitError{ExitCode: 1, Stderr: stderr}
		msg := err.Error()
		if !strings.Contains(msg, "管理员密码") {
			t.Errorf("stderr=%q 时没有说明需要管理员密码：%s", stderr, msg)
		}
		if !strings.Contains(msg, "sis install") {
			t.Errorf("stderr=%q 时没有给出下一步：%s", stderr, msg)
		}
	}
}

// 普通失败不能被误判成密码问题，否则用户会去找一个不存在的密码框。
func TestBrewExitErrorKeepsOrdinaryFailures(t *testing.T) {
	err := &brewExitError{ExitCode: 1, Stderr: `Error: No available formula with the name "nope".`}
	msg := err.Error()
	if strings.Contains(msg, "管理员密码") {
		t.Errorf("普通失败被误判成密码问题：%s", msg)
	}
	if !strings.Contains(msg, "No available formula") {
		t.Errorf("原始错误信息丢了：%s", msg)
	}
}

func TestSudoProblem(t *testing.T) {
	if sudoProblem("") {
		t.Error("空输出不该判成 sudo 问题")
	}
	if !sudoProblem("SUDO: A TERMINAL IS REQUIRED") {
		t.Error("大小写不敏感")
	}
}
