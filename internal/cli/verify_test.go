package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// verifyBackend is a backend that can (or cannot) list installed packages.
type verifyBackend struct {
	set     map[string]bool
	setErr  error
	bulkOff bool // pretend this backend has no InstalledSet capability
}

func (b *verifyBackend) Name() string  { return "verify" }
func (b *verifyBackend) Detect() error { return nil }
func (b *verifyBackend) IsInstalled(_ context.Context, id string) (bool, error) {
	return b.set[id], nil
}
func (b *verifyBackend) Install(_ context.Context, id string, _ backend.InstallOptions) (*backend.Output, error) {
	return &backend.Output{}, nil
}
func (b *verifyBackend) Uninstall(_ context.Context, id string) (*backend.Output, error) {
	return &backend.Output{}, nil
}

// bulkBackend exposes InstalledSet; verifyBackend on its own does not implement it.
type bulkBackend struct{ *verifyBackend }

func (b *bulkBackend) InstalledSet(context.Context) (map[string]bool, error) {
	return b.set, b.setErr
}

func summaryOf(statuses map[string]engine.Status) *engine.Summary {
	s := &engine.Summary{}
	for id, st := range statuses {
		s.Results = append(s.Results, engine.Result{Package: manifest.Package{ID: id}, Status: st})
	}
	return s
}

func TestVerifyConfirmsInstalledPackages(t *testing.T) {
	be := &bulkBackend{&verifyBackend{set: map[string]bool{"Git.Git": true, "7zip.7zip": true}}}
	rep, err := verifyInstalled(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess, "7zip.7zip": engine.StatusSuccess}))
	if err != nil {
		t.Fatalf("verifyInstalled: %v", err)
	}
	if rep.Checked != 2 || rep.Confirmed != 2 || len(rep.Suspicious) != 0 {
		t.Errorf("report = %+v, want 2/2 and nothing suspicious", rep)
	}
}

// TestVerifyCatchesSilentMiss is the whole point: the run said success, the
// system says otherwise, and only this check notices.
func TestVerifyCatchesSilentMiss(t *testing.T) {
	be := &bulkBackend{&verifyBackend{set: map[string]bool{"Git.Git": true}}}
	rep, err := verifyInstalled(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess, "Ghost.App": engine.StatusSuccess}))
	if err != nil {
		t.Fatalf("verifyInstalled: %v", err)
	}
	if rep.Confirmed != 1 || len(rep.Suspicious) != 1 || rep.Suspicious[0] != "Ghost.App" {
		t.Errorf("report = %+v, want Ghost.App flagged", rep)
	}
}

func TestVerifyMatchesCaseInsensitively(t *testing.T) {
	be := &bulkBackend{&verifyBackend{set: map[string]bool{"calibre.calibre": true}}}
	rep, err := verifyInstalled(context.Background(), be,
		summaryOf(map[string]engine.Status{"Calibre.Calibre": engine.StatusSuccess}))
	if err != nil {
		t.Fatalf("verifyInstalled: %v", err)
	}
	if rep.Confirmed != 1 {
		t.Errorf("case-only difference should confirm: %+v", rep)
	}
}

func TestVerifySkipsWhenBackendCannotList(t *testing.T) {
	be := &verifyBackend{set: map[string]bool{}}
	rep, err := verifyInstalled(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess}))
	if err != nil {
		t.Errorf("missing capability must not be an error: %v", err)
	}
	if rep != nil {
		t.Errorf("report = %+v, want nil when the check is impossible", rep)
	}
}

func TestVerifySkipsOnEmptyListing(t *testing.T) {
	// An empty listing usually means the scan was restricted, not that nothing
	// is installed; reporting every package as suspicious would be noise.
	be := &bulkBackend{&verifyBackend{set: map[string]bool{}}}
	rep, err := verifyInstalled(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess}))
	if err != nil || rep != nil {
		t.Errorf("rep=%+v err=%v, want nil/nil", rep, err)
	}
}

func TestVerifyPropagatesListingError(t *testing.T) {
	be := &bulkBackend{&verifyBackend{setErr: errors.New("boom")}}
	rep, err := verifyInstalled(context.Background(), be,
		summaryOf(map[string]engine.Status{"Git.Git": engine.StatusSuccess}))
	if err == nil {
		t.Errorf("want the listing error back")
	}
	if rep != nil {
		t.Errorf("report = %+v, want nil", rep)
	}
}

func TestVerifyIgnoresFailedAndSkipped(t *testing.T) {
	be := &bulkBackend{&verifyBackend{set: map[string]bool{}}}
	rep, err := verifyInstalled(context.Background(), be, summaryOf(map[string]engine.Status{
		"a": engine.StatusFailed,
		"b": engine.StatusSkipped,
		"c": engine.StatusOptionalFailed,
	}))
	if err != nil {
		t.Fatalf("verifyInstalled: %v", err)
	}
	if rep != nil {
		t.Errorf("nothing succeeded, so there is nothing to verify: %+v", rep)
	}
}
