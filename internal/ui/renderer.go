package ui

import (
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// Renderer defines how batch operations are presented to the user.
//
// The plan comes first because a batch operation that touches dozens of packages
// must be agreed to knowingly: what will be installed, what is already there and
// will be skipped, and what will be left alone.
type Renderer interface {
	// Plan prints the decided operation before anything is done.
	Plan(p *engine.Plan)

	// Header prints the operation header.
	Header(total int, source string, action string)

	// Progress reports a single package result during the operation.
	Progress(index int, total int, pkg manifest.Package, result engine.Result)

	// Activity reports what a package is doing while it is being worked on, from
	// the package manager's own output. Called only during installs.
	Activity(pkg manifest.Package, line string)

	// Summary prints the final aggregated result.
	Summary(summary *engine.Summary)
}
