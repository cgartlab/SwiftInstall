package backend

import (
	"errors"
	"testing"
)

// IsPermanent 决定引擎要不要继续重试。判错的代价是用户白等：
// 判成「可重试」= 对着「重试中…」空转；判成「永久」= 一个本来能成的包被放弃。
func TestIsPermanent(t *testing.T) {
	table := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		// winget 的退出码是 locale 无关的信号：中文 Windows 上 stderr 是中文，
		// 只看英文片段会漏掉整台中文系统。
		{"winget 找不到包（退出码）", &wingetExitError{ExitCode: 0x8A150014, Stderr: "找不到与输入条件匹配的包。"}, true},
		{"winget 另一个空结果码", &wingetExitError{ExitCode: 0x8A15002B, Stderr: "x"}, true},
		{"winget 多个版本（英文）", &wingetExitError{ExitCode: 1, Stderr: "Multiple versions of this package are installed."}, true},
		{"winget 网络失败", &wingetExitError{ExitCode: 1, Stderr: "Failed to connect to the server"}, false},
		{"brew formula 不存在", &brewExitError{ExitCode: 1, Stderr: "Error: No available formula with the name \"foo\"."}, true},
		{"brew cask 不存在", &brewExitError{ExitCode: 1, Stderr: "Error: No Cask with this name exists."}, true},
		{"brew 网络失败", &brewExitError{ExitCode: 1, Stderr: "Error: Failed to download resource"}, false},
		{"普通错误", errors.New("fork/exec: permission denied"), false},
	}
	for _, tc := range table {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsPermanent(tc.err); got != tc.want {
				t.Errorf("IsPermanent(%v) = %v，want %v", tc.err, got, tc.want)
			}
		})
	}
}
