//go:build !windows

package gui

import (
	"runtime"

	"github.com/cgartlab/SwiftInstall/internal/execx"
)

// openBrowser 用系统命令打开默认浏览器。这些平台上子进程本来就在父进程的终端里，
// 不存在"弹出一个新终端"的问题。
func openBrowser(url string) error {
	cmd := "xdg-open"
	if runtime.GOOS == "darwin" {
		cmd = "open"
	}
	return execx.CommandBackground(cmd, url).Start()
}
