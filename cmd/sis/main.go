package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cgartlab/SwiftInstall/internal/bootlog"
	"github.com/cgartlab/SwiftInstall/internal/cli"
)

var (
	// Version is the product version. Release builds override it via
	// -ldflags "-X main.Version=<tag>". A plain `go build` says "dev": a local
	// binary reporting an old release number is a lie that wastes someone's
	// afternoon chasing a bug that was fixed long ago.
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	// 第一行就留痕：桌面版没有控制台，进程若在日志器初始化前退出，
	// 事后将完全没有线索（用户只看到"闪一下"）。这两行成本极低。
	bootlog.Mark("main start version=%s args=%v cwd=%s", Version, os.Args[1:], mustGetwd())
	// 桌面版（GUI 子系统）没有 stderr：任何 goroutine 的 panic 堆栈都会写进黑洞。
	// 这里把它接到文件上，「闪退」才可能留下真正的原因，而不是只有一句「没反应」。
	if isDesktopLaunch() {
		redirectStderr()
	}
	defer bootlog.Catch()

	err := cli.Execute(Version, Commit, Date)
	if err != nil {
		bootlog.Mark("Execute returned error: %v", err)
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	bootlog.Mark("main exit: clean")
}

// isDesktopLaunch 判断这次启动是不是「打开桌面窗口」。
func isDesktopLaunch() bool {
	for _, a := range os.Args[1:] {
		if a == "app" || a == "gui" {
			return true
		}
		if len(a) > 0 && a[0] != '-' {
			return false
		}
	}
	return false
}

// redirectStderr 把 stdout/stderr 接到 boot.log 同目录的 stderr.log（追加）。
// 设置失败就保持原样——诊断能力可以没有，功能不能因此受影响。
func redirectStderr() {
	p := bootlog.StderrPath()
	if p == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	os.Stdout = f
	os.Stderr = f
}
func mustGetwd() string {
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Sprintf("(cwd 不可用: %v)", err)
	}
	return wd
}
