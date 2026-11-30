package ui

import (
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// SilentRenderer prints nothing: for scripts that only care about the exit code.
type SilentRenderer struct{}

func NewSilentRenderer() *SilentRenderer { return &SilentRenderer{} }

func (s *SilentRenderer) Plan(p *engine.Plan) {}

func (s *SilentRenderer) Header(total int, source string, action string) {}

func (s *SilentRenderer) Progress(index int, total int, pkg manifest.Package, result engine.Result) {
}

func (s *SilentRenderer) Activity(pkg manifest.Package, line string) {}

func (s *SilentRenderer) Summary(summary *engine.Summary) {}
