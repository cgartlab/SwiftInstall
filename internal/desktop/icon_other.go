//go:build gui && !windows

package desktop

// applyWindowIcon 在非 Windows 平台不需要额外处理：Wails 在 macOS/Linux 上
// 会自己用 application.Options.Icon，只有 Windows 的实现是空函数。
// 保留同名函数，让 run_gui.go 不必按平台分叉。
func applyWindowIcon(uintptr) {}
