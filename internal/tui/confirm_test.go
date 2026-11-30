package tui

import (
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// selectAll marks every package selected, the way the "a" key does.
func selectAllInTest(m *model) {
	for _, p := range m.packages {
		p.selected = true
	}
}

func TestInstallKeyAsksBeforeRunning(t *testing.T) {
	m := newTestModel(&fakeBackend{})
	m.buildRows()
	selectAllInTest(m)

	got, cmd := press(m, "i")
	if cmd != nil {
		t.Errorf("pressing i must not start the batch on its own")
	}
	if got.mode != modeConfirm {
		t.Fatalf("mode = %v, want modeConfirm", got.mode)
	}
	if got.pendingAction != "install" {
		t.Errorf("pendingAction = %q", got.pendingAction)
	}
	view := got.View()
	if !strings.Contains(view, "确认安装") {
		t.Errorf("confirmation view missing title:\n%s", view)
	}
	if !strings.Contains(view, "enter 执行") {
		t.Errorf("confirmation view missing the key hint:\n%s", view)
	}
}

func TestConfirmEscapeCancels(t *testing.T) {
	m := newTestModel(&fakeBackend{})
	m.buildRows()
	selectAllInTest(m)
	m, _ = press(m, "i")

	got, _ := press(m, "esc")
	if got.mode != modeBrowse {
		t.Errorf("mode = %v, want back to browse", got.mode)
	}
	if got.pendingAction != "" {
		t.Errorf("pendingAction not cleared: %q", got.pendingAction)
	}
	if !strings.Contains(got.notice, "已取消") {
		t.Errorf("notice = %q, want a cancellation message", got.notice)
	}
}

func TestConfirmEnterStartsTheBatch(t *testing.T) {
	m := newTestModel(&fakeBackend{})
	m.buildRows()
	selectAllInTest(m)
	m, _ = press(m, "i")

	got, cmd := press(m, "enter")
	if got.mode != modeRunning {
		t.Errorf("mode = %v, want modeRunning", got.mode)
	}
	if cmd == nil {
		t.Errorf("enter should start the batch")
	}
}

func TestInstallKeyWithoutSelectionNotices(t *testing.T) {
	m := newTestModel(&fakeBackend{})
	m.buildRows()
	for _, p := range m.packages {
		p.selected = false
	}
	got, cmd := press(m, "i")
	if cmd != nil || got.mode != modeBrowse {
		t.Errorf("mode = %v, cmd = %v; want a notice, not a batch", got.mode, cmd)
	}
	if !strings.Contains(got.notice, "未选择") {
		t.Errorf("notice = %q", got.notice)
	}
}

// TestUninstallKeyWithNothingInstalledNotices covers the dead end the batch would
// otherwise walk into: nothing to remove, so say so instead of confirming zero.
func TestUninstallKeyWithNothingInstalledNotices(t *testing.T) {
	m := newTestModel(&fakeBackend{})
	m.buildRows()
	selectAllInTest(m)
	for _, p := range m.packages {
		p.installed = false
		p.known = true
	}

	got, _ := press(m, "u")
	if got.mode != modeBrowse {
		t.Errorf("mode = %v, want browse", got.mode)
	}
	if !strings.Contains(got.notice, "没有可卸载") {
		t.Errorf("notice = %q", got.notice)
	}
}

func TestConfirmCountsSplitSelection(t *testing.T) {
	m := newTestModel(&fakeBackend{})
	m.buildRows()
	pkgs := []*pkgRow{
		{pkg: manifest.Package{ID: "a"}, installed: true, known: true, selected: true},
		{pkg: manifest.Package{ID: "b"}, installed: false, known: true, selected: true},
		{pkg: manifest.Package{ID: "c"}, installed: true, known: true, selected: false},
	}
	m.packages = pkgs

	todo, skipped := m.confirmCounts("install")
	if todo != 2 || skipped != 1 {
		t.Errorf("install counts = %d/%d, want 2 todo / 1 reinstall", todo, skipped)
	}
	todo, skipped = m.confirmCounts("uninstall")
	if todo != 1 || skipped != 1 {
		t.Errorf("uninstall counts = %d/%d, want 1 todo / 1 absent", todo, skipped)
	}
}
