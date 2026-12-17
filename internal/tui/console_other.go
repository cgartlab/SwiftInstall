//go:build !windows

package tui

import "os"

// StdinIsConsole 判断标准输入是不是一个终端。
//
// 非 Windows 平台上 os.ModeCharDevice 就是正确的判据（/dev/null 不是字符设备，
// 而 tty 是）。Windows 上不行，那边要问 GetConsoleMode，原因见
// console_windows.go。
func StdinIsConsole() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
