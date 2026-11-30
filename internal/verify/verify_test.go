package verify

import (
	"context"
	"errors"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// fakeBackend can (or cannot) list installed packages.
type fakeBackend struct {
	set    map[string]bool
	setErr error
}

func (b *fakeBackend) Name() string  { return "fake" }
func (b *fakeBackend) Detect() error { return nil }
func (b *fakeBackend) IsInstalled(_ context.Context, id string) (bool, error) {
	return b.set[id], nil
}
func (b *fakeBackend) Install(context.Context, string, backend.InstallOptions) (*backend.Output, error) {
	return &backend.Output{}, nil
}
func (b *fakeBackend) Uninstall(context.Context, string) (*backend.Output, error) {
	return &backend.Output{}, nil
}
func (b *fakeBackend) InstalledSet(context.Context) (map[string]bool, error) {
	return b.set, b.setErr
}

// plainBackend deliberately lacks InstalledSet.
type plainBackend struct{ *fakeBackend }

func (b *plainBackend) Name() string { return "fake" }

func summaryOf(statuses map[string]engine.Status) *engine.Summary {
	s := &engine.Summary{}
	for id, st := range statuses {
		s.Results = append(s.Results, engine.Result{Package: manifest.Package{ID: id}, Status: st})
	}
	return s
}

func TestConfirmsInstalledPackages(t *testing.T) {
	be := &fakeBackend{set: map[string]bool{"Git.Git": true, "7zip.7zip": true}}
	rep, err := Installed(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess, "7zip.7zip": engine.StatusSuccess}))
	if err != nil {
		t.Fatalf("Installed: %v", err)
	}
	if rep.Checked != 2 || rep.Confirmed != 2 || !rep.OK() {
		t.Errorf("report = %+v, want 2/2 and OK", rep)
	}
}

// TestCatchesSilentMiss is the whole point: the run said success, the system says
// otherwise, and only this check notices.
func TestCatchesSilentMiss(t *testing.T) {
	be := &fakeBackend{set: map[string]bool{"Git.Git": true}}
	rep, err := Installed(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess, "Ghost.App": engine.StatusSuccess}))
	if err != nil {
		t.Fatalf("Installed: %v", err)
	}
	if rep.Confirmed != 1 || len(rep.Suspicious) != 1 || rep.Suspicious[0] != "Ghost.App" {
		t.Errorf("report = %+v, want Ghost.App flagged", rep)
	}
	if rep.OK() {
		t.Errorf("OK() must be false with a suspicious package")
	}
}

func TestMatchesCaseInsensitively(t *testing.T) {
	be := &fakeBackend{set: map[string]bool{"calibre.calibre": true}}
	rep, err := Installed(context.Background(), be,
		summaryOf(map[string]engine.Status{"Calibre.Calibre": engine.StatusSuccess}))
	if err != nil {
		t.Fatalf("Installed: %v", err)
	}
	if rep.Confirmed != 1 {
		t.Errorf("a case-only difference should confirm: %+v", rep)
	}
}

func TestVerifiesNeedsRebootToo(t *testing.T) {
	// A reboot-pending package should still be present in the installed list.
	be := &fakeBackend{set: map[string]bool{"Valve.Steam": true}}
	rep, _ := Installed(context.Background(), be,
		summaryOf(map[string]engine.Status{"Valve.Steam": engine.StatusNeedsReboot}))
	if rep == nil || rep.Confirmed != 1 {
		t.Errorf("report = %+v, want the reboot case confirmed", rep)
	}
}

func TestSkipsWhenBackendCannotList(t *testing.T) {
	be := &plainBackend{&fakeBackend{set: map[string]bool{}}}
	rep, err := Installed(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess}))
	if err != nil {
		t.Errorf("missing capability must not be an error: %v", err)
	}
	if rep != nil {
		t.Errorf("report = %+v, want nil when the check is impossible", rep)
	}
}

func TestSkipsOnEmptyListing(t *testing.T) {
	// An empty listing usually means the scan was restricted, not that nothing is
	// installed; reporting every package as suspicious would be noise.
	be := &fakeBackend{set: map[string]bool{}}
	rep, err := Installed(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess}))
	if err != nil || rep != nil {
		t.Errorf("rep=%+v err=%v, want nil/nil", rep, err)
	}
}

func TestPropagatesListingError(t *testing.T) {
	be := &fakeBackend{setErr: errors.New("boom")}
	rep, err := Installed(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess}))
	if err == nil {
		t.Errorf("want the listing error back")
	}
	if rep != nil {
		t.Errorf("report = %+v, want nil", rep)
	}
}

func TestIgnoresFailedAndSkipped(t *testing.T) {
	be := &fakeBackend{set: map[string]bool{}}
	rep, err := Installed(context.Background(), be, summaryOf(map[string]engine.Status{
		"a": engine.StatusFailed,
		"b": engine.StatusSkipped,
		"c": engine.StatusOptionalFailed,
	}))
	if err != nil {
		t.Fatalf("Installed: %v", err)
	}
	if rep != nil {
		t.Errorf("nothing succeeded, so there is nothing to verify: %+v", rep)
	}
}

func TestNilInputsAreSafe(t *testing.T) {
	if rep, err := Installed(context.Background(), nil, &engine.Summary{}); rep != nil || err != nil {
		t.Errorf("nil backend: rep=%+v err=%v", rep, err)
	}
	if rep, err := Installed(context.Background(), &fakeBackend{}, nil); rep != nil || err != nil {
		t.Errorf("nil summary: rep=%+v err=%v", rep, err)
	}
}
