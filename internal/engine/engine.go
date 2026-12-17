package engine

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// Status represents the outcome of a single package operation.
type Status string

const (
	StatusSuccess Status = "success"
	StatusSkipped Status = "skipped"
	StatusFailed  Status = "failed"
	// StatusOptionalFailed is a failure the manifest marked as tolerable: it is
	// reported, but it does not fail the run.
	StatusOptionalFailed Status = "optional_failed"
	// StatusNeedsReboot is a success that is not finished: the package manager
	// installed it and the machine must restart. Filing it under "failed" is
	// wrong (nothing went wrong) and filing it under "succeeded" is also wrong
	// (it is not usable yet).
	StatusNeedsReboot Status = "needs_reboot"
)

// Result holds the outcome of a single package operation.
type Result struct {
	Package  manifest.Package `json:"package"`
	Status   Status           `json:"status"`
	Error    string           `json:"error,omitempty"`
	Duration time.Duration    `json:"duration_ms,omitempty"`
}

// Summary holds the aggregated outcome of a batch operation.
type Summary struct {
	Total       int           `json:"total"`
	Succeeded   int           `json:"succeeded"`
	Skipped     int           `json:"skipped"`
	Failed      int           `json:"failed"`
	NeedsReboot int           `json:"needs_reboot"`
	Results     []Result      `json:"results"`
	Duration    time.Duration `json:"duration"`
}

// FailedIDs returns the packages that may be worth retrying: real failures, not
// optional ones (those are allowed to stay broken) and not reboot-pending ones
// (retrying cannot help until the machine restarts).
func (s *Summary) FailedIDs() []string {
	if s == nil {
		return nil
	}
	ids := make([]string, 0, s.Failed)
	for _, r := range s.Results {
		if r.Status == StatusFailed {
			ids = append(ids, r.Package.ID)
		}
	}
	return ids
}

// Options controls the behavior of an engine run.
type Options struct {
	DryRun       bool
	SkipExisting bool
	Proxy        string
	RetryCount   int // number of retries (0 = no retry, only 1 attempt)
	RetryDelay   int // seconds between retries
	// OnActivity receives the package manager's own output while a package is
	// installing, so a slow download can say what it is doing. Optional.
	OnActivity func(pkg manifest.Package, line string)
}

// ProgressFunc is called after each package is processed.
// index is 0-based position in the batch.
type ProgressFunc func(index int, total int, result Result)

// Engine orchestrates batch install/uninstall operations.
type Engine struct {
	backend    backend.Backend            // default backend (source "" or "brew")
	backends   map[string]backend.Backend // optional per-source backends (npm, github)
	opts       Options
	onProgress ProgressFunc

	// installedSets 缓存每个后端「一次性取回来的已装清单」，installedTried 记录
	// 哪些后端已经试过（失败也记，避免每个包都重试一次整表扫描）。
	//
	// 为什么要有：plan 走批量判定、run 走逐包判定，两套材料在别名上会得出相反
	// 结论（winget 的 `list` 能认出 Microsoft.Office，`list --id` 认不出）。
	// 结果就是弹层写着「另有 N 项未安装，将跳过」，确认后它们又被装了一遍。
	installedMu    sync.Mutex
	installedSets  map[string]map[string]bool
	installedTried map[string]bool
}

// New creates an Engine with the given default backend and options.
// Per-source backends (npm, github) can be added with SetBackends.
func New(be backend.Backend, opts Options) *Engine {
	return &Engine{
		backend: be,
		opts:    opts,
	}
}

// SetBackends registers non-default backends keyed by source ("npm", "github").
func (e *Engine) SetBackends(bs map[string]backend.Backend) {
	e.backends = bs
}

// isInstalledFor 判定某个包是否已安装，优先用后端的批量结果。
//
// 与 plan 的 installedLookup 用同一套材料（见 installedSets 的注释）。
// 批量结果拿不到时退回逐包探测，行为与以前一致。
func (e *Engine) isInstalledFor(ctx context.Context, be backend.Backend, id string) (bool, error) {
	if set := e.installedSetFor(ctx, be); set != nil {
		return backend.IsInstalledIn(set, id), nil
	}
	return be.IsInstalled(ctx, id)
}

// installedSetFor 取（并缓存）某个后端的已装清单；不支持或失败时返回 nil。
func (e *Engine) installedSetFor(ctx context.Context, be backend.Backend) map[string]bool {
	provider, ok := be.(backend.InstalledSetProvider)
	if !ok {
		return nil
	}
	name := be.Name()
	e.installedMu.Lock()
	defer e.installedMu.Unlock()
	if e.installedTried[name] {
		return e.installedSets[name]
	}
	if e.installedTried == nil {
		e.installedTried = map[string]bool{}
		e.installedSets = map[string]map[string]bool{}
	}
	e.installedTried[name] = true
	set, err := provider.InstalledSet(ctx)
	if err != nil {
		logger.Warn("已装清单获取失败，将逐项检查", "backend", name, "error", err)
		return nil
	}
	e.installedSets[name] = set
	logger.Debug("已装清单已获取", "backend", name, "count", len(set))
	return set
}

// backendFor returns the backend for a package's source, falling back to the
// default backend.
func (e *Engine) backendFor(pkg manifest.Package) backend.Backend {
	if e.backends != nil {
		if be, ok := e.backends[pkg.Source]; ok {
			return be
		}
	}
	return e.backend
}

// OnProgress sets the progress callback. Must be called before Install/Uninstall.
func (e *Engine) OnProgress(fn ProgressFunc) {
	e.onProgress = fn
}

// Install processes all packages in the manifest.
// It skips existing packages, honours dry-run, retries failures, and
// collapses duplicate IDs.
func (e *Engine) Install(ctx context.Context, m *manifest.Manifest) (*Summary, error) {
	packages := manifest.Dedupe(m.Packages)
	start := time.Now()
	summary := &Summary{Total: len(packages)}
	logger.Info("开始安装", "total", len(packages), "dryRun", e.opts.DryRun,
		"skipExisting", e.opts.SkipExisting, "retry", e.opts.RetryCount)

	for i, pkg := range packages {
		select {
		case <-ctx.Done():
			summary.Duration = time.Since(start)
			logger.Warn("安装被取消", "done", i, "total", len(packages))
			return summary, ctx.Err()
		default:
		}

		result := e.installOne(ctx, pkg)
		summary.Results = append(summary.Results, result)
		e.logResult("install", i, len(packages), result)

		switch result.Status {
		case StatusSuccess:
			summary.Succeeded++
		case StatusSkipped:
			summary.Skipped++
		case StatusOptionalFailed:
			summary.Skipped++
		case StatusNeedsReboot:
			summary.NeedsReboot++
		case StatusFailed:
			summary.Failed++
		}

		if e.onProgress != nil {
			e.onProgress(i, len(packages), result)
		}
	}

	summary.Duration = time.Since(start)
	logger.Info("安装结束", "total", summary.Total, "ok", summary.Succeeded,
		"skipped", summary.Skipped, "failed", summary.Failed, "ms", summary.Duration.Milliseconds())
	return summary, nil
}

// Uninstall removes all packages listed in the manifest.
func (e *Engine) Uninstall(ctx context.Context, m *manifest.Manifest) (*Summary, error) {
	packages := manifest.Dedupe(m.Packages)
	start := time.Now()
	summary := &Summary{Total: len(packages)}
	logger.Info("开始卸载", "total", len(packages), "dryRun", e.opts.DryRun, "retry", e.opts.RetryCount)

	for i, pkg := range packages {
		select {
		case <-ctx.Done():
			summary.Duration = time.Since(start)
			logger.Warn("卸载被取消", "done", i, "total", len(packages))
			return summary, ctx.Err()
		default:
		}

		result := e.uninstallOne(ctx, pkg)
		summary.Results = append(summary.Results, result)
		e.logResult("uninstall", i, len(packages), result)

		switch result.Status {
		case StatusSuccess:
			summary.Succeeded++
		case StatusSkipped:
			summary.Skipped++
		case StatusNeedsReboot:
			summary.NeedsReboot++
		case StatusFailed:
			summary.Failed++
		}

		if e.onProgress != nil {
			e.onProgress(i, len(packages), result)
		}
	}

	summary.Duration = time.Since(start)
	logger.Info("卸载结束", "total", summary.Total, "ok", summary.Succeeded,
		"skipped", summary.Skipped, "failed", summary.Failed, "ms", summary.Duration.Milliseconds())
	return summary, nil
}

// logResult records what happened to one package, at a level that matches how
// much the operator needs to care: failures are errors, optional failures are
// warnings, skips are debug (there are many of them and they are not news).
//
// This is the line that answers "it did not work" after the fact: which package,
// which operation, how long, and the backend's own words.
func (e *Engine) logResult(op string, index, total int, r Result) {
	label := "安装"
	if op == "uninstall" {
		label = "卸载"
	}
	kv := []any{
		"op", op,
		"id", r.Package.ID,
		"status", string(r.Status),
		"at", fmt.Sprintf("%d/%d", index+1, total),
		"ms", r.Duration.Milliseconds(),
	}
	if r.Package.Kind != "" {
		kv = append(kv, "kind", r.Package.Kind)
	}
	switch r.Status {
	case StatusFailed:
		kv = append(kv, "error", r.Error)
		logger.Error(label+"失败", kv...)
	case StatusOptionalFailed:
		kv = append(kv, "error", r.Error)
		logger.Warn(label+"失败（可选项，不计入失败数）", kv...)
	case StatusNeedsReboot:
		kv = append(kv, "detail", r.Error)
		logger.Warn(label+"完成，需重启才生效", kv...)
	case StatusSkipped:
		logger.Debug(label+"跳过", kv...)
	default:
		logger.Debug(label+"成功", kv...)
	}
}

// installOne handles a single package: skip-existing check, dry-run, and retry loop.
func (e *Engine) installOne(ctx context.Context, pkg manifest.Package) Result {
	pkgStart := time.Now()
	be := e.backendFor(pkg)

	// Skip if already installed
	if e.opts.SkipExisting && !e.opts.DryRun {
		installed, err := e.isInstalledFor(ctx, be, pkg.ID)
		if err == nil && installed {
			logger.Debug("已安装，跳过", "id", pkg.ID)
			return Result{
				Package:  pkg,
				Status:   StatusSkipped,
				Duration: time.Since(pkgStart),
			}
		}
	}

	// Dry run: report success without doing anything
	if e.opts.DryRun {
		logger.Debug("试运行", "id", pkg.ID)
		return Result{
			Package:  pkg,
			Status:   StatusSuccess,
			Duration: time.Since(pkgStart),
		}
	}

	// Actual install with retry
	installOpts := backend.InstallOptions{
		Proxy: e.opts.Proxy,
		Kind:  pkg.Kind,
		Asset: pkg.Asset,
	}
	if e.opts.OnActivity != nil {
		pkg := pkg
		installOpts.OnLine = func(line string) { e.opts.OnActivity(pkg, line) }
	}

	err := e.retry(ctx, func() error {
		_, installErr := be.Install(ctx, pkg.ID, installOpts)
		return installErr
	})

	if err != nil {
		// A restart is not a failure: the package manager installed the package
		// and Windows needs to finish the job. Retrying would only fail again.
		if backend.IsRebootRequired(err) {
			return Result{
				Package:  pkg,
				Status:   StatusNeedsReboot,
				Error:    err.Error(),
				Duration: time.Since(pkgStart),
			}
		}
		status := StatusFailed
		if pkg.Optional {
			status = StatusOptionalFailed
		}
		return Result{
			Package:  pkg,
			Status:   status,
			Error:    err.Error(),
			Duration: time.Since(pkgStart),
		}
	}

	return Result{
		Package:  pkg,
		Status:   StatusSuccess,
		Duration: time.Since(pkgStart),
	}
}

// uninstallOne handles a single package uninstall with retry.
func (e *Engine) uninstallOne(ctx context.Context, pkg manifest.Package) Result {
	pkgStart := time.Now()
	be := e.backendFor(pkg)

	if e.opts.DryRun {
		return Result{
			Package:  pkg,
			Status:   StatusSuccess,
			Duration: time.Since(pkgStart),
		}
	}

	// Check if installed first — skip if not present
	installed, err := e.isInstalledFor(ctx, be, pkg.ID)
	if err == nil && !installed {
		return Result{
			Package:  pkg,
			Status:   StatusSkipped,
			Duration: time.Since(pkgStart),
		}
	}

	err = e.retry(ctx, func() error {
		_, uninstallErr := be.Uninstall(ctx, pkg.ID)
		return uninstallErr
	})

	if err != nil {
		if backend.IsRebootRequired(err) {
			return Result{
				Package:  pkg,
				Status:   StatusNeedsReboot,
				Error:    err.Error(),
				Duration: time.Since(pkgStart),
			}
		}
		return Result{
			Package:  pkg,
			Status:   StatusFailed,
			Error:    err.Error(),
			Duration: time.Since(pkgStart),
		}
	}

	return Result{
		Package:  pkg,
		Status:   StatusSuccess,
		Duration: time.Since(pkgStart),
	}
}

// retry executes fn up to (RetryCount + 1) times with delay between attempts.
func (e *Engine) retry(ctx context.Context, fn func() error) error {
	maxAttempts := e.opts.RetryCount + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 && e.opts.RetryDelay > 0 {
			delay := time.Duration(e.opts.RetryDelay) * time.Second
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		// "Restart first" cannot be retried away: trying again would fail the
		// same way and waste the user's time.
		if backend.IsRebootRequired(lastErr) {
			return lastErr
		}
		// 没有包管理器同样重试不掉：winget 不会在十秒内被装上。
		// 以前这里照常重试两次，用户对着转圈等满 10 秒才看到同一句话。
		if backend.IsUnavailable(lastErr) {
			return lastErr
		}
		// 「源里没有这个包」「同一个包有多个版本」也是重试不掉的一类。
		// 少了这一条，清单里几个不存在的包就能让用户白等
		// RetryCount × RetryDelay 秒 × 包数，最后还是同一句「找不到」。
		if backend.IsPermanent(lastErr) {
			return lastErr
		}
		// Each failed attempt is recorded: "failed after 3 tries" is only
		// diagnosable if the individual tries are in the log.
		logger.Debug("尝试失败", "attempt", attempt+1, "of", maxAttempts, "error", lastErr)

		// Check context between retries
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}
	return lastErr
}
