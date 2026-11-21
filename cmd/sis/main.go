package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/cli"
)

var (
	// Version is the product version. Release builds override it via
	// -ldflags "-X main.Version=<tag>"; a plain `go build` reports the
	// current development version.
	Version = "0.5.0"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	// 双身份：从 .app 里双击启动（无参数）走原生窗口；
	// 终端里带子命令仍是 CLI。与 Magpie 的打包方式一致。
	if inAppBundle() && len(os.Args) == 1 {
		os.Args = append(os.Args, "gui", "--native", "--no-open")
	}
	if err := cli.Execute(Version, Commit, Date); err != nil {
		var ee *cli.ExitError
		if errors.As(err, &ee) {
			// 退出码之外还要有原因，否则 JSON / silent 模式下排障只能靠猜。
			if ee.Err != nil {
				fmt.Fprintln(os.Stderr, ee.Err)
			}
			os.Exit(ee.Code)
		}
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}

// inAppBundle reports whether the executable lives inside a macOS .app bundle.
func inAppBundle() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return strings.Contains(exe, ".app/Contents/MacOS/")
}
