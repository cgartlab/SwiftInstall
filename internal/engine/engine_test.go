package engine

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// fakeBackend is an in-package backend.Backend implementation that records
// calls and returns scripted results. It lets engine tests run without any
// real package manager.
type fakeBackend struct {
	name string

	installed map[string]bool

	// Scripted results consumed in order; once exhausted, calls succeed.
	installErrs    []error
	uninstallErrs  []error
	isInstalledErr error

	installCalls     []string
	installKinds     []string
	uninstallCalls   []string
	isInstalledCalls []string
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{
		name:      "fake",
		installed: map[string]bool{},
	}
}

func (f *fakeBackend) Name() string  { return f.name }
func (f *fakeBackend) Detect() error { return nil }

func (f *fakeBackend) IsInstalled(_ context.Context, id string) (bool, error) {
	f.isInstalledCalls = append(f.isInstalledCalls, id)
	if f.isInstalledErr != nil {
		return false, f.isInstalledErr
	}
	return f.installed[id], nil
}

func (f *fakeBackend) Install(_ context.Context, id string, opts backend.InstallOptions) (*backend.Output, error) {
	f.installCalls = append(f.installCalls, id)
	f.installKinds = append(f.installKinds, opts.Kind)
	if len(f.installErrs) > 0 {
		err := f.installErrs[0]
		f.installErrs = f.installErrs[1:]
		if err != nil {
			return &backend.Output{ExitCode: 1}, err
		}
	}
	return &backend.Output{ExitCode: 0}, nil
}

func (f *fakeBackend) Uninstall(_ context.Context, id string) (*backend.Output, error) {
	f.uninstallCalls = append(f.uninstallCalls, id)
	if len(f.uninstallErrs) > 0 {
		err := f.uninstallErrs[0]
		f.uninstallErrs = f.uninstallErrs[1:]
		if err != nil {
			return &backend.Output{ExitCode: 1}, err
		}
	}
	return &backend.Output{ExitCode: 0}, nil
}

func manifestOf(pkgs ...manifest.Package) *manifest.Manifest {
	return &manifest.Manifest{Packages: pkgs}
}

func statuses(results []Result) []Status {
	out := make([]Status, len(results))
	for i, r := range results {
		out[i] = r.Status
	}
	return out
}

func TestInstall_SkipExisting(t *testing.T) {
	fb := newFakeBackend()
	fb.installed["already"] = true

	e := New(fb, Options{SkipExisting: true})
	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "already"},
		manifest.Package{ID: "new"},
	))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if summary.Total != 2 || summary.Succeeded != 1 || summary.Skipped != 1 || summary.Failed != 0 {
		t.Errorf("summary = %+v, want Total=2 Succeeded=1 Skipped=1 Failed=0", summary)
	}
	if want := []Status{StatusSkipped, StatusSuccess}; !reflect.DeepEqual(statuses(summary.Results), want) {
		t.Errorf("result statuses = %v, want %v", statuses(summary.Results), want)
	}
	// Only the not-installed package should be installed.
	if want := []string{"new"}; !reflect.DeepEqual(fb.installCalls, want) {
		t.Errorf("installCalls = %v, want %v", fb.installCalls, want)
	}
}

func TestInstall_SkipExistingDisabledInstallsAll(t *testing.T) {
	fb := newFakeBackend()
	fb.installed["already"] = true

	e := New(fb, Options{SkipExisting: false})
	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "already"},
	))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if summary.Succeeded != 1 {
		t.Errorf("Succeeded = %d, want 1", summary.Succeeded)
	}
	if !reflect.DeepEqual(fb.installCalls, []string{"already"}) {
		t.Errorf("installCalls = %v, want [already]", fb.installCalls)
	}
}

func TestInstall_DryRunMakesNoCalls(t *testing.T) {
	fb := newFakeBackend()
	fb.installed["already"] = true

	e := New(fb, Options{DryRun: true, SkipExisting: true})
	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "already"},
		manifest.Package{ID: "new"},
	))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if summary.Total != 2 || summary.Succeeded != 2 {
		t.Errorf("summary = %+v, want Total=2 Succeeded=2", summary)
	}
	if len(fb.installCalls) != 0 {
		t.Errorf("installCalls = %v, want none in dry-run", fb.installCalls)
	}
	if len(fb.isInstalledCalls) != 0 {
		t.Errorf("isInstalledCalls = %v, want none in dry-run", fb.isInstalledCalls)
	}
}

func TestInstall_RetrySucceedsAfterFailures(t *testing.T) {
	fb := newFakeBackend()
	fb.installErrs = []error{errors.New("fail 1"), errors.New("fail 2")}

	e := New(fb, Options{RetryCount: 2, RetryDelay: 0})
	summary, err := e.Install(context.Background(), manifestOf(manifest.Package{ID: "pkg"}))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if summary.Succeeded != 1 || summary.Failed != 0 {
		t.Errorf("summary = %+v, want Succeeded=1 Failed=0", summary)
	}
	if len(fb.installCalls) != 3 {
		t.Errorf("install attempted %d times, want 3 (1 try + 2 retries)", len(fb.installCalls))
	}
}

func TestInstall_RetryExhausted(t *testing.T) {
	fb := newFakeBackend()
	boom := errors.New("always fails")
	fb.installErrs = []error{boom, boom, boom}

	e := New(fb, Options{RetryCount: 2, RetryDelay: 0})
	summary, err := e.Install(context.Background(), manifestOf(manifest.Package{ID: "pkg"}))
	if err != nil {
		t.Fatalf("Install: unexpected top-level error: %v", err)
	}
	if summary.Failed != 1 || summary.Succeeded != 0 {
		t.Errorf("summary = %+v, want Failed=1 Succeeded=0", summary)
	}
	if len(fb.installCalls) != 3 {
		t.Errorf("install attempted %d times, want 3 (RetryCount+1)", len(fb.installCalls))
	}
	if summary.Results[0].Error == "" {
		t.Error("result.Error is empty, want failure message")
	}
}

func TestInstall_RetryCountZeroSingleAttempt(t *testing.T) {
	fb := newFakeBackend()
	fb.installErrs = []error{errors.New("fail")}

	e := New(fb, Options{RetryCount: 0})
	summary, _ := e.Install(context.Background(), manifestOf(manifest.Package{ID: "pkg"}))
	if summary.Failed != 1 {
		t.Errorf("summary = %+v, want Failed=1", summary)
	}
	if len(fb.installCalls) != 1 {
		t.Errorf("install attempted %d times, want 1 (no retries)", len(fb.installCalls))
	}
}

func TestInstall_OptionalFailureBecomesSkipped(t *testing.T) {
	fb := newFakeBackend()
	fb.installErrs = []error{errors.New("optional package missing")}

	e := New(fb, Options{RetryCount: 0})
	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "opt", Optional: true},
	))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if got := summary.Results[0].Status; got != StatusOptionalFailed {
		t.Errorf("status = %q, want %q", got, StatusOptionalFailed)
	}
	if summary.Skipped != 1 || summary.Failed != 0 {
		t.Errorf("summary = %+v, want Skipped=1 Failed=0 (optional failure counts as skipped)", summary)
	}
}

func TestInstall_KindPropagatesToInstallOptions(t *testing.T) {
	fb := newFakeBackend()

	e := New(fb, Options{})
	_, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "Figma", Kind: "cask"},
	))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if len(fb.installKinds) != 1 {
		t.Fatalf("installKinds = %v, want exactly 1 entry", fb.installKinds)
	}
	if got := fb.installKinds[0]; got != "cask" {
		t.Errorf("InstallOptions.Kind = %q, want cask", got)
	}
}

func TestInstall_ProxyPropagates(t *testing.T) {
	fb := newFakeBackend()
	var seenProxies []string
	// Wrap by asserting through a second install after recording opts via kind slice
	// (proxy is not recorded by fake; use a dedicated backend here).
	proxyBackend := &proxyRecorder{fakeBackend: newFakeBackend(), proxies: &seenProxies}

	e := New(proxyBackend, Options{Proxy: "http://127.0.0.1:8080"})
	_, err := e.Install(context.Background(), manifestOf(manifest.Package{ID: "pkg"}))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if len(seenProxies) != 1 || seenProxies[0] != "http://127.0.0.1:8080" {
		t.Errorf("seen proxies = %v, want [http://127.0.0.1:8080]", seenProxies)
	}
	_ = fb
}

// proxyRecorder embeds fakeBackend and additionally records InstallOptions.Proxy.
type proxyRecorder struct {
	*fakeBackend
	proxies *[]string
}

func (p *proxyRecorder) Install(ctx context.Context, id string, opts backend.InstallOptions) (*backend.Output, error) {
	*p.proxies = append(*p.proxies, opts.Proxy)
	return p.fakeBackend.Install(ctx, id, opts)
}

func TestUninstall_SkipsNotInstalledSucceedsInstalled(t *testing.T) {
	fb := newFakeBackend()
	fb.installed["present"] = true // "absent" stays false

	e := New(fb, Options{})
	summary, err := e.Uninstall(context.Background(), manifestOf(
		manifest.Package{ID: "absent"},
		manifest.Package{ID: "present"},
	))
	if err != nil {
		t.Fatalf("Uninstall: unexpected error: %v", err)
	}
	if want := []Status{StatusSkipped, StatusSuccess}; !reflect.DeepEqual(statuses(summary.Results), want) {
		t.Errorf("statuses = %v, want %v", statuses(summary.Results), want)
	}
	if summary.Succeeded != 1 || summary.Skipped != 1 || summary.Failed != 0 {
		t.Errorf("summary = %+v, want Succeeded=1 Skipped=1 Failed=0", summary)
	}
	// Only installed package should be uninstalled.
	if want := []string{"present"}; !reflect.DeepEqual(fb.uninstallCalls, want) {
		t.Errorf("uninstallCalls = %v, want %v", fb.uninstallCalls, want)
	}
}

func TestUninstall_DryRunMakesNoCalls(t *testing.T) {
	fb := newFakeBackend()
	fb.installed["present"] = true

	e := New(fb, Options{DryRun: true})
	summary, err := e.Uninstall(context.Background(), manifestOf(manifest.Package{ID: "present"}))
	if err != nil {
		t.Fatalf("Uninstall: unexpected error: %v", err)
	}
	if summary.Succeeded != 1 {
		t.Errorf("Succeeded = %d, want 1", summary.Succeeded)
	}
	if len(fb.uninstallCalls) != 0 {
		t.Errorf("uninstallCalls = %v, want none in dry-run", fb.uninstallCalls)
	}
}

func TestInstall_ContextCancelledStopsLoop(t *testing.T) {
	fb := newFakeBackend()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // already cancelled before Install starts

	e := New(fb, Options{})
	summary, err := e.Install(ctx, manifestOf(
		manifest.Package{ID: "a"},
		manifest.Package{ID: "b"},
		manifest.Package{ID: "c"},
	))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Install error = %v, want context.Canceled", err)
	}
	if summary.Total != 3 {
		t.Errorf("Total = %d, want 3", summary.Total)
	}
	if len(summary.Results) != 0 {
		t.Errorf("got %d results, want 0 (loop should stop before processing)", len(summary.Results))
	}
	if len(fb.installCalls) != 0 {
		t.Errorf("installCalls = %v, want none", fb.installCalls)
	}
}

func TestInstall_ProgressCallback(t *testing.T) {
	fb := newFakeBackend()

	var (
		indices []int
		totals  []int
	)
	e := New(fb, Options{})
	e.OnProgress(func(index, total int, result Result) {
		indices = append(indices, index)
		totals = append(totals, total)
	})
	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "a"},
		manifest.Package{ID: "b"},
	))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if summary.Total != 2 {
		t.Fatalf("Total = %d, want 2", summary.Total)
	}
	if !reflect.DeepEqual(indices, []int{0, 1}) {
		t.Errorf("progress indices = %v, want [0 1]", indices)
	}
	if !reflect.DeepEqual(totals, []int{2, 2}) {
		t.Errorf("progress totals = %v, want [2 2]", totals)
	}
}

func TestInstall_DeduplicatesPackages(t *testing.T) {
	fb := newFakeBackend()

	e := New(fb, Options{})
	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "dup"},
		manifest.Package{ID: "dup"},
		manifest.Package{ID: "other"},
	))
	if err != nil {
		t.Fatalf("Install: unexpected error: %v", err)
	}
	if summary.Total != 2 {
		t.Errorf("Total = %d, want 2 (duplicates collapsed)", summary.Total)
	}
	if want := []string{"dup", "other"}; !reflect.DeepEqual(fb.installCalls, want) {
		t.Errorf("installCalls = %v, want %v", fb.installCalls, want)
	}
}

// TestRebootRequiredIsNotAFailure locks in the classification that is easiest to
// get wrong: a package that installed and needs a restart must not be counted as
// failed, and must not be retried (trying again fails identically).
func TestRebootRequiredIsNotAFailure(t *testing.T) {
	fb := newFakeBackend()
	fb.installErrs = []error{&backend.RebootRequiredError{Code: 3010, Detail: "安装已完成，需要重启才能生效"}}

	eng := New(fb, Options{RetryCount: 3, RetryDelay: 0})
	m := &manifest.Manifest{Packages: []manifest.Package{{ID: "needs-restart"}}}
	summary, err := eng.Install(context.Background(), m)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if summary.NeedsReboot != 1 {
		t.Errorf("NeedsReboot = %d, want 1", summary.NeedsReboot)
	}
	if summary.Failed != 0 {
		t.Errorf("Failed = %d, want 0 (a restart is not a failure)", summary.Failed)
	}
	if summary.Succeeded != 0 {
		t.Errorf("Succeeded = %d, want 0 (not usable until the restart)", summary.Succeeded)
	}
	if len(fb.installCalls) != 1 {
		t.Errorf("install attempted %d times, want 1 (reboot must not be retried)", len(fb.installCalls))
	}
	if r := summary.Results[0]; r.Status != StatusNeedsReboot || r.Error == "" {
		t.Errorf("result = %+v, want status %q with a message", r, StatusNeedsReboot)
	}
}

// TestFailedIDsExcludesRebootAndOptional keeps "retry only what failed" from
// re-running packages that cannot improve by being retried.
func TestFailedIDsExcludesRebootAndOptional(t *testing.T) {
	s := &Summary{Results: []Result{
		{Package: manifest.Package{ID: "a"}, Status: StatusFailed},
		{Package: manifest.Package{ID: "b"}, Status: StatusNeedsReboot},
		{Package: manifest.Package{ID: "c"}, Status: StatusOptionalFailed},
		{Package: manifest.Package{ID: "d"}, Status: StatusSuccess},
	}}
	ids := s.FailedIDs()
	if len(ids) != 1 || ids[0] != "a" {
		t.Errorf("FailedIDs = %v, want [a]", ids)
	}
	if got := (*Summary)(nil).FailedIDs(); got != nil {
		t.Errorf("FailedIDs on nil = %v", got)
	}
}

// 没有包管理器时不该重试：winget 不会在几秒内被装上，重试三次只会让用户
// 对着转圈多等十几秒，最后看到还是同一句话。
func TestInstallDoesNotRetryWhenBackendUnavailable(t *testing.T) {
	e := New(backend.Unsupported{Reason: "没有找到 winget"}, Options{
		SkipExisting: true,
		RetryCount:   2,
		RetryDelay:   1,
	})
	start := time.Now()
	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "git"},
	))
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Install 不应返回错误（失败记在 summary 里）: %v", err)
	}
	if summary.Failed != 1 {
		t.Errorf("failed = %d, want 1", summary.Failed)
	}
	if elapsed > 1500*time.Millisecond {
		t.Errorf("耗时 %v，说明重试没被跳过（RetryCount=2、RetryDelay=1s 应当立即返回）", elapsed)
	}
}

// 「源里没有这个包」重试多少次都是同一句话。
//
// 以前引擎只对「没有包管理器」和「需重启」跳过重试，「包不存在」照常重试：
// 清单里几个不存在的包，每个都白等 RetryCount × RetryDelay 秒，最后还是
// 同一句「找不到」。
func TestInstallDoesNotRetryPermanentFailures(t *testing.T) {
	fb := newFakeBackend()
	fb.installErrs = []error{errors.New(`Error: No available formula with the name "nope".`)}
	e := New(fb, Options{
		SkipExisting: true,
		RetryCount:   2,
		RetryDelay:   1,
	})

	start := time.Now()
	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "nope"},
	))
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Install 不应返回错误（失败记在 summary 里）: %v", err)
	}
	if summary.Failed != 1 {
		t.Errorf("failed = %d, want 1", summary.Failed)
	}
	if len(fb.installCalls) != 1 {
		t.Errorf("Install 被调了 %d 次，want 1（永久性失败不该重试）", len(fb.installCalls))
	}
	if elapsed > 1500*time.Millisecond {
		t.Errorf("耗时 %v，说明重试没被跳过（RetryCount=2、RetryDelay=1s 应当立即返回）", elapsed)
	}
}

// 对照组：普通失败仍然要重试，别把 IsPermanent 判宽了。
func TestInstallStillRetriesTransientFailures(t *testing.T) {
	fb := newFakeBackend()
	fb.installErrs = []error{errors.New("Failed to connect to the server")}
	e := New(fb, Options{
		SkipExisting: true,
		RetryCount:   1,
		RetryDelay:   0,
	})

	summary, err := e.Install(context.Background(), manifestOf(
		manifest.Package{ID: "git"},
	))
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if summary.Succeeded != 1 {
		t.Errorf("succeeded = %d, want 1（第一次失败、第二次成功）", summary.Succeeded)
	}
	if len(fb.installCalls) != 2 {
		t.Errorf("Install 被调了 %d 次，want 2", len(fb.installCalls))
	}
}
