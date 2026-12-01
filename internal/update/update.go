// Package update implements SwiftInstall's self-update: checking GitHub
// Releases for a newer build, downloading the matching executable with its
// SHA256 checksum, and swapping it in while the current program is running.
//
// The two failure modes are kept apart on purpose. "There is no newer version"
// is a successful *Result with HasUpdate=false; "GitHub could not be asked" is
// an error that says why. Swallowing the second into the first would tell a user
// with no network that they are up to date.
//
// The GUI and the CLI use this same package, so the check they show and the
// upgrade they perform can never disagree about versions, assets or checksums.
package update

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// RepoOwner and RepoName identify the GitHub repository releases come from.
	RepoOwner = "cgartlab"
	RepoName  = "SwiftInstall"

	// DefaultAPIURL is the "latest stable release" endpoint. Drafts and
	// pre-releases are excluded by GitHub itself.
	DefaultAPIURL = "https://api.github.com/repos/" + RepoOwner + "/" + RepoName + "/releases/latest"

	// ChecksumAssetName is the checksum file every release ships. Its content
	// is `sha256sum` output: "<hex>  <filename>" lines.
	ChecksumAssetName = "SHA256SUMS"
)

// Timeouts and limits. They are variables rather than lone constants so tests
// can shorten them, but callers should treat them as fixed defaults.
var (
	// CheckTimeout bounds the release query (8 s).
	CheckTimeout = 8 * time.Second
	// DownloadTimeout bounds one download, checksums included (120 s).
	DownloadTimeout = 120 * time.Second
	// MaxDownloadBytes caps a downloaded executable (100 MB).
	MaxDownloadBytes int64 = 100 << 20
)

// Asset is one downloadable file attached to a release.
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Size int64  `json:"size"`
}

// Result is the answer to "is there a newer version?". HasUpdate=false with a
// nil error means "already up to date"; an error means "could not check".
type Result struct {
	Current   string  `json:"current"`
	Latest    string  `json:"latest"`
	HasUpdate bool    `json:"hasUpdate"`
	Notes     string  `json:"notes"`
	Assets    []Asset `json:"assets"`
	// Comparable is false when Current is not a release version (a local
	// `go build` reports "dev"). Such a build must never be "upgraded" by
	// guesswork, so HasUpdate stays false and Warning explains why.
	Comparable  bool   `json:"comparable"`
	Warning     string `json:"warning,omitempty"`
	PublishedAt string `json:"publishedAt,omitempty"`
	HTMLURL     string `json:"htmlUrl,omitempty"`
}

// Options carries everything a check or an upgrade needs. Zero values mean
// "use the sensible default", so `Check(ctx, update.Options{})` works.
type Options struct {
	// CurrentVersion is the running build's version. Empty = the value the CLI
	// recorded at startup (CurrentVersion), else "dev".
	CurrentVersion string
	// APIURL overrides the release endpoint (tests point this at httptest).
	APIURL string
	// Proxy is an explicit HTTP/HTTPS proxy. Empty = system proxy environment
	// variables (HTTP_PROXY / HTTPS_PROXY / NO_PROXY).
	Proxy string
	// Timeout bounds the release check. Zero = CheckTimeout.
	Timeout time.Duration
	// DownloadTimeout bounds a download. Zero = DownloadTimeout.
	DownloadTimeout time.Duration
	// MaxDownloadBytes caps downloads. Zero = MaxDownloadBytes.
	MaxDownloadBytes int64
	// GOOS/GOARCH default to the running platform.
	GOOS   string
	GOARCH string
	// ExecutablePath is the file to replace. Empty = the running executable.
	ExecutablePath string
	// DownloadDir is where files are written before the swap. Empty =
	// <user cache dir>/sis/updates (on Windows: %LOCALAPPDATA%\sis\updates).
	DownloadDir string
}

// Report describes a completed upgrade.
type Report struct {
	Previous        string `json:"previous"`
	Latest          string `json:"latest"`
	Target          string `json:"target"`
	OldPath         string `json:"oldPath,omitempty"`
	Asset           string `json:"asset"`
	Downloaded      string `json:"downloaded"`
	Size            int64  `json:"size"`
	RestartRequired bool   `json:"restartRequired"`
}

// buildVersion records the version the CLI was built with, so the GUI route can
// read it without importing the cli package.
var buildVersion atomic.Value // string

// SetCurrentVersion records the running build's version. The CLI calls it once
// at startup; an empty value is ignored.
func SetCurrentVersion(v string) {
	if s := strings.TrimSpace(v); s != "" {
		buildVersion.Store(s)
	}
}

// CurrentVersion returns the recorded build version, or "dev" if none was set.
func CurrentVersion() string {
	if v, ok := buildVersion.Load().(string); ok && v != "" {
		return v
	}
	return "dev"
}

func (o Options) version() string {
	if s := strings.TrimSpace(o.CurrentVersion); s != "" {
		return s
	}
	return CurrentVersion()
}

func (o Options) apiURL() string {
	if s := strings.TrimSpace(o.APIURL); s != "" {
		return s
	}
	return DefaultAPIURL
}

func (o Options) checkTimeout() time.Duration {
	if o.Timeout > 0 {
		return o.Timeout
	}
	return CheckTimeout
}

func (o Options) downloadTimeout() time.Duration {
	if o.DownloadTimeout > 0 {
		return o.DownloadTimeout
	}
	return DownloadTimeout
}

func (o Options) maxDownloadBytes() int64 {
	if o.MaxDownloadBytes > 0 {
		return o.MaxDownloadBytes
	}
	return MaxDownloadBytes
}

func (o Options) goos() string {
	if o.GOOS != "" {
		return o.GOOS
	}
	return runtime.GOOS
}

func (o Options) goarch() string {
	if o.GOARCH != "" {
		return o.GOARCH
	}
	return runtime.GOARCH
}

// downloadDir resolves where downloads and their .part files live.
func (o Options) downloadDir() string {
	if o.DownloadDir != "" {
		return o.DownloadDir
	}
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "sis", "updates")
}

// executable resolves the file an upgrade replaces: the configured path, else
// the running executable, with symlinks resolved so a linked install keeps its
// link pointing at the replaced file.
func (o Options) executable() (string, error) {
	p := o.ExecutablePath
	if p == "" {
		self, err := os.Executable()
		if err != nil {
			return "", fmt.Errorf("无法确定当前程序的位置：%v", err)
		}
		p = self
	}
	p, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("无法确定当前程序的位置（%s）：%v", p, err)
	}
	if real, err := filepath.EvalSymlinks(p); err == nil {
		p = real
	}
	return p, nil
}

// assetName is the release artifact that replaces the running program:
// sis-<os>-<arch>[.exe], or the desktop build when a desktop binary is running.
func assetName(goos, goarch string, desktop bool) string {
	if goos == "windows" {
		if desktop {
			return "sis-desktop-windows-" + goarch + ".exe"
		}
		return "sis-windows-" + goarch + ".exe"
	}
	return "sis-" + goos + "-" + goarch
}

// isDesktopBinary reports whether this executable is the windowed build, which
// must be replaced by the windowed artifact (the two differ in subsystem).
func isDesktopBinary(path string) bool {
	return strings.Contains(strings.ToLower(filepath.Base(path)), "desktop")
}

func findAsset(assets []Asset, name string) (Asset, bool) {
	for _, a := range assets {
		if a.Name == name {
			return a, true
		}
	}
	return Asset{}, false
}

// pickExecutableAsset chooses the executable artifact. The exact platform name
// wins; failing that, any artifact for this OS/arch that ends in the right
// suffix (releases have occasionally been repackaged) is accepted, so an
// upgrade does not fail over a naming drift.
func pickExecutableAsset(assets []Asset, goos, goarch string, desktop bool) (Asset, error) {
	want := assetName(goos, goarch, desktop)
	if a, ok := findAsset(assets, want); ok {
		return a, nil
	}
	for _, a := range assets {
		name := strings.ToLower(a.Name)
		if !strings.HasPrefix(name, "sis-") || !strings.Contains(name, strings.ToLower(goos)) || !strings.Contains(name, strings.ToLower(goarch)) {
			continue
		}
		if goos == "windows" && !strings.HasSuffix(name, ".exe") {
			continue
		}
		if desktop != strings.Contains(name, "desktop") {
			continue
		}
		return a, nil
	}
	return Asset{}, fmt.Errorf("这个发行版里没有适用于 %s/%s 的可执行文件（期望 %s）；请从 https://github.com/%s/%s/releases 手动下载", goos, goarch, want, RepoOwner, RepoName)
}
