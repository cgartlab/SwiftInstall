package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/verify"
)

// printVerifyReport shows the outcome of the post-run check, and only bothers the
// user when something does not add up.
func printVerifyReport(rep *verify.Report, quiet bool) {
	if rep == nil || rep.Checked == 0 {
		return
	}
	if rep.OK() {
		if !quiet {
			fmt.Fprintf(os.Stderr, "  复核：%d 项确认已安装。\n", rep.Confirmed)
		}
		return
	}
	if quiet {
		return
	}
	fmt.Fprintf(os.Stderr, "  复核：%d 项确认已安装，%d 项报告成功但当前查不到：\n",
		rep.Confirmed, len(rep.Suspicious))
	for _, id := range rep.Suspicious {
		fmt.Fprintf(os.Stderr, "    ? %s\n", id)
	}
	fmt.Fprintln(os.Stderr, "  这可能是因为需要重启，或软件装在了清单无法识别的位置。")
	fmt.Fprintln(os.Stderr, "  用 `sis status` 可复查；重启后再查一次通常能确认。")
}

// verifyAfterRun runs the shared check and prints it.
func verifyAfterRun(ctx context.Context, be backend.Backend, summary *engine.Summary, quiet bool) {
	rep, err := verify.Installed(ctx, be, summary)
	if err != nil {
		return // a failed look-up is not a failed install; it was logged
	}
	printVerifyReport(rep, quiet)
}
