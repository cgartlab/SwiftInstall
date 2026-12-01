//go:build gui && !windows

package desktop

// claimSingleInstance 在非 Windows 平台上暂不处理：macOS 与 Linux 的窗口激活
// 机制完全不同（NSApplication / D-Bus），需要各自实现，不能拿 Windows 的做法糊过去。
// 返回 true 表示照常启动。
func claimSingleInstance(title string) bool { return true }
