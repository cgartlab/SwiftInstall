package cli

import (
	"errors"
	"fmt"
	"testing"
)

// 退出码是脚本和我们的契约。这些断言把它钉住，避免以后有人「顺手」改回 1。
func TestExitCodeOf(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"没有错误", nil, ExitOK},
		{"未归类的错误", errors.New("boom"), ExitFailed},
		{"用法错误", usageErrorf("bad flag %q", "-x"), ExitUsage},
		{"环境缺失", withCode(ExitEnv, errors.New("没有 winget")), ExitEnv},
		{"部分失败", withCode(ExitPartial, errors.New("1 项失败")), ExitPartial},
		{"全部失败", withCode(ExitAllFail, errors.New("3 项全失败")), ExitAllFail},
	}

	for _, tc := range cases {
		if got := ExitCodeOf(tc.err); got != tc.want {
			t.Errorf("%s: ExitCodeOf = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// 包了一层再包一层也要能认出来（errors.As 穿透 fmt.Errorf %w）。
func TestExitCodeOfSurvivesWrapping(t *testing.T) {
	err := fmt.Errorf("外层：%w", withCode(ExitEnv, errors.New("没有包管理器")))
	if got := ExitCodeOf(err); got != ExitEnv {
		t.Fatalf("ExitCodeOf = %d, want %d", got, ExitEnv)
	}
}

func TestExitCodeForSummary(t *testing.T) {
	cases := []struct{ succeeded, failed, want int }{
		{5, 0, ExitOK},
		{0, 0, ExitOK}, // 什么都没做不算失败
		{3, 2, ExitPartial},
		{0, 4, ExitAllFail},
	}
	for _, tc := range cases {
		if got := exitCodeForSummary(tc.succeeded, tc.failed); got != tc.want {
			t.Errorf("succeeded=%d failed=%d → %d, want %d", tc.succeeded, tc.failed, got, tc.want)
		}
	}
}

// cobra 的原始措辞要被翻成中文，并且带上用法退出码——
// 否则「命令写错了」和「装失败了」在脚本看来没有区别。
func TestHumanizeErrorMarksUsage(t *testing.T) {
	for _, msg := range []string{
		`unknown command "instal" for "sis"`,
		"unknown flag: --formt",
		"accepts 1 arg(s), received 0",
		"requires at least 1 arg(s), only received 0",
		"flag needs an argument: --file",
	} {
		err := humanizeError(errors.New(msg))
		if got := ExitCodeOf(err); got != ExitUsage {
			t.Errorf("%q → 退出码 %d, want %d（中文：%v）", msg, got, ExitUsage, err)
		}
	}
}

// 不是 cobra 措辞的错误不能被误判成用法错误。
func TestHumanizeErrorLeavesOtherErrorsAlone(t *testing.T) {
	err := humanizeError(errors.New("winget 不可用"))
	if got := ExitCodeOf(err); got != ExitFailed {
		t.Fatalf("ExitCodeOf = %d, want %d", got, ExitFailed)
	}
}
