//go:build !windows

package desktop

import "os"

// 非 Windows 平台：没有 WebView2 这回事，也不会用到这些对话框。
func ReportFatal(msg string) {}

func askOpenURL(title, msg, url string) {}

func webView2Installed() bool { return true }

func osReadDir(dir string) ([]os.DirEntry, error) { return nil, os.ErrNotExist }
