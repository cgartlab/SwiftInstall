package backend

import (
	"errors"
	"fmt"
	"strings"
)

// codeText 把退出码写成人看得懂的形式。
//
// Windows HRESULT（winget 用它）是一串负数：直接打印得到 -1978335212，
// 用户拿这个数去搜什么都搜不到。winget 自己的文档与 `winget error` 都用
// 0x8A150014 这种十六进制写法，所以高位为 1 的 32 位值按十六进制显示。
func codeText(code int) string {
	if u := uint32(code); u >= 0x80000000 {
		return fmt.Sprintf("0x%08X", u)
	}
	return fmt.Sprintf("%d", code)
}

// RebootRequiredError says the package manager finished, and the machine has to
// restart before the work counts as done.
//
// It is not a failure. Windows reports it as a success code precisely so callers
// do not treat it as one; the mistake to avoid is filing it under "failed" (or
// under "succeeded" and never mentioning the restart).
type RebootRequiredError struct {
	Code   int
	Detail string
}

func (e *RebootRequiredError) Error() string {
	detail := strings.TrimSpace(e.Detail)
	if detail == "" {
		detail = "安装已完成，但需要重启才能生效"
	}
	// Code 为 0 表示「退出码是成功，重启这件事是从输出里读出来的」
	// （winget 把 0x8A150109 折叠成 S_OK，只留一行提示）。
	// 那种情况下报「退出码 0」只会让用户困惑。
	if e.Code == 0 {
		return detail
	}
	return fmt.Sprintf("%s（退出码 %s）", detail, codeText(e.Code))
}

// IsRebootRequired reports whether err means "restart, then it is done".
func IsRebootRequired(err error) bool {
	var e *RebootRequiredError
	return errors.As(err, &e)
}

// winget's own reboot HRESULTs, from `winget error --output`.
const (
	// The install is complete; a restart finishes it.
	codeRebootRequiredToFinish = -1978334967 // 0x8A150109
	// The machine has to restart before the install can be attempted.
	codeRebootRequiredForInstall = -1978334966 // 0x8A15010A
	// The installer has already scheduled a restart.
	codeRebootInitiated = -1978334965 // 0x8A15010B

	// Windows Installer's own success-but-restart codes, which surface through
	// winget for packages whose manifest does not map them.
	msiRebootRequired  = 3010 // ERROR_SUCCESS_REBOOT_REQUIRED
	msiRebootInitiated = 1641 // ERROR_SUCCESS_REBOOT_INITIATED

	// Reboot already pending from something else; nothing was attempted.
	codePendingReboot = 350
)

// rebootCodes are the exit codes that mean "restart", not "failed".
var rebootCodes = map[int]bool{
	codeRebootRequiredToFinish:   true,
	codeRebootInitiated:          true,
	msiRebootRequired:            true,
	msiRebootInitiated:           true,
	codeRebootRequiredForInstall: false, // restart first, then install: a failure with a clear next step
}

// explainCode turns a package manager's exit code into something a person can
// act on. An unknown code keeps the raw output, because a wrong guess is worse
// than the truth.
//
// This is the difference between "安装失败" and "程序正在运行，请先退出再试":
// the first tells the user a fact they already knew, the second tells them what
// to do.
func explainCode(code int, output string) string {
	switch code {
	case -1978334975: // 0x8A150101 PACKAGE_IN_USE
		return "程序正在运行，请先退出该程序再重试"
	case -1978334974: // 0x8A150102 INSTALL_IN_PROGRESS
		return "另一个安装正在进行，请等它结束后重试"
	case -1978334973: // 0x8A150103 FILE_IN_USE
		return "有文件正被占用，请关闭相关程序后重试"
	case -1978334969: // 0x8A150107 NO_NETWORK
		return "需要联网才能安装，请检查网络后重试"
	case -1978334968: // 0x8A150108 CONTACT_SUPPORT
		return "安装程序报错，可稍后重试或改用其它安装方式"
	case codeRebootRequiredToFinish, msiRebootRequired:
		return "安装已完成，需要重启才能生效"
	case codeRebootRequiredForInstall:
		return "需要先重启电脑，再重新安装"
	case codeRebootInitiated, msiRebootInitiated:
		return "安装程序已发起重启"
	case codePendingReboot:
		return "系统有待完成的重启，建议重启后再安装"
	case -1978334955: // 0x8A150115 INSTALL_CUSTOM_ERROR
		return "安装程序返回了自定义错误"
	case -1978334964: // 0x8A15010C CANCELLED_BY_USER
		return "安装被取消"
	}
	if msg := firstLine(output); msg != "" {
		return msg
	}
	return "安装失败"
}

// firstLine keeps a backend's own message when there is nothing better, trimmed
// so one long line cannot swallow a summary.
func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			if len(line) > 160 {
				line = line[:160] + "…"
			}
			return line
		}
	}
	return ""
}

// wrapExit classifies a non-zero exit. Reboot codes become RebootRequiredError so
// callers can count them as success-with-restart; everything else keeps the
// explanation from explainCode.
func wrapExit(code int, output string) error {
	code = normalizeCode(code)
	if reboot, ok := rebootCodes[code]; ok && reboot {
		return &RebootRequiredError{Code: code, Detail: explainCode(code, output)}
	}
	return fmt.Errorf("%s（退出码 %s）", explainCode(code, output), codeText(code))
}

// normalizeCode folds a 32-bit Windows exit status into the signed form the
// documentation uses. Go can hand back either: an HRESULT such as 0x8A150109
// arrives as 2316632329 or as -1978334967 depending on the path it took, and the
// reboot table is written with negative numbers.
func normalizeCode(code int) int {
	if code > 0x7FFFFFFF {
		return int(int32(uint32(code)))
	}
	return code
}
