//go:build !windows

package shortcut

import "fmt"

// Create 在非 Windows 平台上暂不可用：macOS 用 .app 包、Linux 用 .desktop 文件，
// 各自的规范不同，需要单独实现，不能拿 Windows 的做法糊过去。
func Create(exePath, iconPath string) (*Result, error) {
	return nil, fmt.Errorf("此平台暂不支持自动创建快捷方式")
}

func Remove() (*Result, error) {
	return nil, fmt.Errorf("此平台暂不支持自动创建快捷方式")
}
