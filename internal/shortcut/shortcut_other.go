//go:build !windows && !darwin

package shortcut

import "fmt"

// NeedsWindowBinary 见 shortcut_windows.go。Linux 的入口是 .desktop 文件，
// 同样不需要额外的窗口版二进制。
func NeedsWindowBinary() bool { return false }

// Create 在 Linux 上暂不可用：入口应当是 ~/.local/share/applications/*.desktop，
// 与 Windows 的 .lnk、macOS 的 .app 是三套不同的规范，需要单独实现。
// 返回错误而不是假装成功——否则安装脚本会打印「已创建快捷方式」但什么都没发生。
func Create(exePath, iconPath string) (*Result, error) {
	return nil, fmt.Errorf("此平台暂不支持自动创建快捷方式（Linux 请自行创建 .desktop 文件，或用 sis web 在浏览器中打开）")
}

func Remove() (*Result, error) {
	return nil, fmt.Errorf("此平台暂不支持自动创建快捷方式")
}
