package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/log"
)

// verifyReport is what a post-run check found.
type verifyReport struct {
	// Confirmed packages the backend now reports as installed.
	Confirmed int
	// Suspicious packages the run reported success for but the system does not
	// show as installed. They are the ones worth telling the user about: the
	// install "worked", it just did not land.
	Suspicious []string
	// Checked is how many successes were looked up.
	Checked int
}

// verifyInstalled re-reads the installed set after a run and compares it with
// what the run claimed. It is the only way to catch the case that has no error
// anywhere: a package manager returns success, the package is not there.
//
// Verification is best-effort by design. If the backend cannot list installed
// packages, the check is skipped rather than turned into a failure — a failed
// look-up is not evidence that the install failed.
func verifyInstalled(ctx context.Context, be backend.Backend, summary *engine.Summary) (*verifyReport, error) {
	if summary == nil {
		return nil, nil
	}
	var succeeded []string
	for _, r := range summary.Results {
		if r.Status == engine.StatusSuccess || r.Status == engine.StatusNeedsReboot {
			succeeded = append(succeeded, r.Package.ID)
		}
	}
	if len(succeeded) == 0 {
		return nil, nil
	}

	provider, ok := be.(backend.InstalledSetProvider)
	if !ok {
		logger.Debug("后端不支持批量查询，跳过复核", "backend", be.Name())
		return nil, nil
	}
	set, err := provider.InstalledSet(ctx)
	if err != nil {
		logger.Warn("复核失败：无法获取已装列表", "backend", be.Name(), "error", err)
		return nil, err
	}
	if len(set) == 0 {
		logger.Debug("复核跳过：已装列表为空（可能扫描受限）")
		return nil, nil
	}

	rep := &verifyReport{}
	for _, id := range succeeded {
		rep.Checked++
		if set[id] || set[strings.ToLower(id)] {
			rep.Confirmed++
			continue
		}
		rep.Suspicious = append(rep.Suspicious, id)
		logger.Warn("复核不一致：报告成功但未在系统中找到", "id", id)
	}
	return rep, nil
}

// printVerifyReport shows the outcome, and only bothers the user when something
// does not add up.
func printVerifyReport(rep *verifyReport, quiet bool) {
	if rep == nil || rep.Checked == 0 {
		return
	}
	if len(rep.Suspicious) == 0 {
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
