// Package verify checks a finished batch against reality.
//
// It exists for the one failure that leaves no trace anywhere else: a package
// manager returns success and the package is not there. Nothing in the run's own
// results can reveal that, so the only way to know is to look again afterwards.
package verify

import (
	"context"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/log"
)

// Report is what a post-run check found.
type Report struct {
	// Confirmed is how many successes the system now agrees with.
	Confirmed int
	// Suspicious are packages the run reported success for that the system does
	// not show. These are the ones worth telling a person about.
	Suspicious []string
	// Checked is how many successes were looked up.
	Checked int
}

// OK reports whether everything the run claimed can be seen.
func (r *Report) OK() bool { return r != nil && len(r.Suspicious) == 0 }

// Installed re-reads the installed set and compares it with what the run claimed.
//
// Verification is best-effort by design. A backend that cannot list installed
// packages, an empty listing (a restricted scan) or a failed query all mean "the
// check could not be done", never "the install failed": a look-up that did not
// happen is not evidence of anything.
func Installed(ctx context.Context, be backend.Backend, summary *engine.Summary) (*Report, error) {
	if be == nil || summary == nil {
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

	rep := &Report{}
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
