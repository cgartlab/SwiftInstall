package cli

import (
	"errors"
	"fmt"
)

// 退出码是脚本和我们之间的契约。
//
// 以前所有失败都返回 1：参数写错、清单找不到、机器上没有包管理器、装了一半
// 失败，全都一样。调用方没法据此决定「重试还是退出」，只能去解析中文输出——
// 而中文输出我们随时会改。商用工具必须让自动化能判断结果。
//
// 码表（README 的「退出码」一节与 docs/CLI_USAGE.md 有同一份）：
//
//	0  成功
//	1  失败（未归类的运行期错误）
//	2  用法错误：参数、flag、清单格式
//	3  环境缺失：没有包管理器、找不到清单文件
//	4  部分失败：有成功也有失败
//	5  全部失败：一项都没成功
//
// 新增码值前先想清楚「调用方拿到它要做什么」。没有动作可做的区分不要加。
const (
	ExitOK      = 0
	ExitFailed  = 1
	ExitUsage   = 2
	ExitEnv     = 3
	ExitPartial = 4
	ExitAllFail = 5
)

// CodedError 让一个错误携带退出码。
type CodedError struct {
	Code int
	Err  error
}

func (e *CodedError) Error() string { return e.Err.Error() }
func (e *CodedError) Unwrap() error { return e.Err }

// withCode 给错误打上退出码；nil 仍然是 nil。
func withCode(code int, err error) error {
	if err == nil {
		return nil
	}
	return &CodedError{Code: code, Err: err}
}

// usageErrorf 是「参数/清单用错了」的快捷方式。
func usageErrorf(format string, args ...any) error {
	return &CodedError{Code: ExitUsage, Err: fmt.Errorf(format, args...)}
}

// ExitCodeOf 取出一个错误对应的退出码。
func ExitCodeOf(err error) int {
	if err == nil {
		return ExitOK
	}
	var ce *CodedError
	if errors.As(err, &ce) {
		return ce.Code
	}
	return ExitFailed
}

// exitCodeForSummary 把「一批操作的汇总」翻成退出码。
//
// 关键区分是「全都失败」和「只失败一部分」：前者说明这台机器根本干不了这件事
// （环境坏了、权限没有），后者通常重试就能好。脚本对这两种情况的处理完全不同。
func exitCodeForSummary(succeeded, failed int) int {
	switch {
	case failed == 0:
		return ExitOK
	case succeeded == 0:
		return ExitAllFail
	default:
		return ExitPartial
	}
}
