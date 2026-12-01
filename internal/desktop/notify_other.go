//go:build !windows

package desktop

// ReportFatal 在非 Windows 平台上直接打到 stderr；这些平台的桌面版通常从终端启动，
// 或者有系统级的错误上报，不需要额外的对话框。
func ReportFatal(msg string) {
	println(msg)
}
