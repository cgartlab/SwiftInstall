package update

import (
	"strings"
	"testing"
)

// TestCompare pins the ordering rules the release check depends on. Version
// strings look comparable and are not: "0.10.0" sorts before "0.9.0" as text,
// a missing trailing segment must count as zero, and a pre-release must lose to
// its own release. Every case here is one a hand-written comparison gets wrong.
func TestCompare(t *testing.T) {
	cases := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{"tag prefix ignored", "v0.5.0", "0.5.0", 0},
		{"same", "0.5.0", "0.5.0", 0},
		{"patch newer", "v0.6.0", "v0.5.0", 1},
		{"patch older", "v0.5.0", "v0.6.0", -1},
		{"numeric beats lexical", "0.10.0", "0.9.0", 1},
		{"numeric beats lexical reversed", "0.9.0", "0.10.0", -1},
		{"missing segment is zero", "0.5", "0.5.0", 0},
		{"missing segment newer by extra", "0.5.0.1", "0.5.0", 1},
		{"major differs", "1.0.0", "0.99.99", 1},
		{"release beats prerelease", "1.0.0", "1.0.0-beta", 1},
		{"prerelease loses to release", "1.0.0-rc.1", "1.0.0", -1},
		{"prerelease numeric compare", "1.0.0-beta.2", "1.0.0-beta.10", -1},
		{"prerelease alpha beats beta", "1.0.0-alpha", "1.0.0-beta", -1},
		{"shorter prerelease set loses", "1.0.0-beta", "1.0.0-beta.1", -1},
		{"alphanumeric beats numeric per semver", "1.0.0-1", "1.0.0-alpha", -1},
		{"build metadata ignored", "2.0.0+build.7", "2.0.0", 0},
		{"build metadata alone differs", "v1.2.3+sha.abc", "1.2.3+sha.def", 0},
		{"uppercase V", "V1.2.3", "1.2.2", 1},
		{"double digit segments", "10.0.0", "9.99.99", 1},
		{"rc release vs beta", "0.6.0-rc.2", "0.6.0-beta.3", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Compare(tc.a, tc.b)
			if err != nil {
				t.Fatalf("Compare(%q, %q): %v", tc.a, tc.b, err)
			}
			if got != tc.want {
				t.Errorf("Compare(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
			// Ordering must be antisymmetric.
			back, err := Compare(tc.b, tc.a)
			if err != nil {
				t.Fatalf("Compare(%q, %q): %v", tc.b, tc.a, err)
			}
			if back != -tc.want {
				t.Errorf("Compare(%q, %q) = %d, want %d (antisymmetry)", tc.b, tc.a, back, -tc.want)
			}
		})
	}
}

// TestCompareRejectsNonVersions: a local build says "dev", and that must not be
// ordered against a release as if it were older or newer.
func TestCompareRejectsNonVersions(t *testing.T) {
	bad := []string{"", " ", "dev", "v", "1..2", "abc", "1.0.0-", "1.0.0-alpha..1", "main", "0.5.x"}
	for _, s := range bad {
		if _, err := Compare(s, "1.0.0"); err == nil {
			t.Errorf("Compare(%q, %q) = nil error, want rejection", s, "1.0.0")
		}
	}
}

func TestComparable(t *testing.T) {
	for _, s := range []string{"v0.5.0", "0.5", "V1.2.3", "1.0.0-rc.1", "2.0.0+meta"} {
		if !comparable(s) {
			t.Errorf("comparable(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"", "dev", "unknown", "v", "1.0.0-"} {
		if comparable(s) {
			t.Errorf("comparable(%q) = true, want false", s)
		}
	}
}

func TestParseVersionCoreNumbers(t *testing.T) {
	v, err := parseVersion("v1.20.300")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.core) != 3 || v.core[0] != 1 || v.core[1] != 20 || v.core[2] != 300 {
		t.Fatalf("core = %v, want [1 20 300]", v.core)
	}
	if len(v.pre) != 0 {
		t.Fatalf("pre = %v, want empty", v.pre)
	}
}

func TestCurrentVersionDefaultDev(t *testing.T) {
	saved := CurrentVersion()
	t.Cleanup(func() {
		if saved == "dev" {
			buildVersion.Store("")
		} else {
			buildVersion.Store(saved)
		}
	})
	buildVersion.Store("")
	if got := CurrentVersion(); got != "dev" {
		t.Fatalf("CurrentVersion() = %q, want dev", got)
	}
	SetCurrentVersion("v0.6.0")
	if got := CurrentVersion(); got != "v0.6.0" {
		t.Fatalf("CurrentVersion() = %q, want v0.6.0", got)
	}
	// An empty value must not wipe a recorded version.
	SetCurrentVersion("  ")
	if got := CurrentVersion(); got != "v0.6.0" {
		t.Fatalf("CurrentVersion() after empty set = %q, want v0.6.0", got)
	}
}

func TestAssetName(t *testing.T) {
	cases := []struct {
		goos, goarch string
		desktop      bool
		want         string
	}{
		{"windows", "amd64", false, "sis-windows-amd64.exe"},
		{"windows", "amd64", true, "sis-desktop-windows-amd64.exe"},
		{"darwin", "arm64", false, "sis-darwin-arm64"},
		{"linux", "amd64", false, "sis-linux-amd64"},
		{"darwin", "amd64", true, "sis-darwin-amd64"},
	}
	for _, tc := range cases {
		if got := assetName(tc.goos, tc.goarch, tc.desktop); got != tc.want {
			t.Errorf("assetName(%s, %s, %v) = %q, want %q", tc.goos, tc.goarch, tc.desktop, got, tc.want)
		}
	}
}

func TestIsDesktopBinary(t *testing.T) {
	if !isDesktopBinary(`C:\Users\x\AppData\Local\SwiftInstall\sis-desktop.exe`) {
		t.Error("sis-desktop.exe should be recognised as the desktop build")
	}
	if isDesktopBinary(`C:\Users\x\AppData\Local\SwiftInstall\sis.exe`) {
		t.Error("sis.exe should not be recognised as the desktop build")
	}
}

func TestShortVersion(t *testing.T) {
	if got := shortVersion("v0.5.0"); got != "0.5.0" {
		t.Errorf("shortVersion(v0.5.0) = %q", got)
	}
	long := strings.Repeat("9", 64)
	if got := shortVersion(long); len(got) != 32 {
		t.Errorf("shortVersion(long) length = %d, want 32", len(got))
	}
}
