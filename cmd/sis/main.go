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
		// 退出码是给脚本看的：参数错、环境缺失、部分失败、全部失败必须能区分。
		os.Exit(cli.ExitCodeOf(err))
	}
	bootlog.Mark("main exit: clean")
}

// isDesktopLaunch 判断这次启动是不是「打开桌面窗口」。
//
// 判定必须严格：只有 `sis app` / `sis gui`（子命令就是第一个参数）才算。
// 之前是「参数里出现 app/gui 就算」，于是 `sis --preset app list` 被误判成开
// 窗口——终端一个字都不输出，用户以为命令坏了。
//
// `--help` / `-h` 一律不算：帮助必须打到终端，重定向到文件等于没有帮助。
func isDesktopLaunch() bool {
	args := os.Args[1:]
	if len(args) == 0 {
		return false
	}
	for _, a := range args {
		switch a {
		case "--help", "-h", "help", "--version", "-v":
			return false
		}
	}
	switch args[0] {
	case "app", "gui":
		return true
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
