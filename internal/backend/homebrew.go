package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cgartlab/SwiftInstall/internal/execx"
	"github.com/cgartlab/SwiftInstall/internal/mirror"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// HomebrewBackend implements Backend using Homebrew on macOS.
//
// Homebrew ships two channels with distinct namespaces: "formula" (CLI tools,
// libraries, languages) and "cask" (primarily GUI apps and fonts). Installs and
// uninstalls must therefore know which channel to use. When the caller does not
// specify one (InstallOptions.Kind == ""), the backend probes both channels and
// falls back from formula to cask for installs.
type HomebrewBackend struct {
	execPath string
	ready    bool

	// run executes a brew invocation. It is injectable so unit tests never
	// touch the real Homebrew binary. NewHomebrewBackend wires execBrew.
	run brewRunner
	// lookPath / stat locate the brew executable. Injectable for the same
	// reason; Detect falls back to the package-level defaults when nil.
	lookPath func(string) (string, error)
	stat     func(string) (os.FileInfo, error)
}

// brewInvocation is a single, fully-resolved brew command line.
type brewInvocation struct {
	ExecPath string
	Env      []string
	Args     []string
	// OnLine 非空时，brew 每输出一行就回调一次（winget 后端早就是这么做的）。
	// 没有它，macOS 上的安装要等 brew 跑完才一次性刷出结果。
	OnLine LineSink
}

// brewRunner runs a brewInvocation and captures its result. Tests replace this
// via HomebrewBackend.run.
type brewRunner func(ctx context.Context, inv brewInvocation) (*Output, error)

// brewExitError is returned when brew runs to completion but exits non-zero.
// A non-zero exit is the normal "package not found" signal for `brew list`, so
// callers such as IsInstalled can detect it and treat it as "not installed"
// rather than a genuine failure.
type brewExitError struct {
	ExitCode int
	Stderr   string
}

func (e *brewExitError) Error() string {
	msg := strings.TrimSpace(e.Stderr)
	if msg == "" {
		return fmt.Sprintf("brew exited with code %d", e.ExitCode)
	}
	// .pkg 类 cask（sfm 之类）内部要 sudo，而子进程没有终端可以问密码。
	// sudo 的英文报错对用户没有任何可操作性，这里换成能照做的说法。
	if sudoProblem(msg) {
		return fmt.Sprintf("这个包需要管理员密码才能装（.pkg 安装器）：%s\n\n"+
			"下一步：在终端里运行 sis install（能输入密码），或在 Finder 里双击那个安装包。", msg)
	}
	return fmt.Sprintf("brew exited with code %d: %s", e.ExitCode, msg)
}

// sudoProblem 认出「卡在管理员密码上」的输出。
func sudoProblem(msg string) bool {
	low := strings.ToLower(msg)
	for _, needle := range []string{
		"a terminal is required",
		"a password is required",
		"no tty present",
		"no askpass program specified",
		"sudo:",
	} {
		if strings.Contains(low, needle) {
			return true
		}
	}
	return false
}

// homebrewFallbackPaths are the conventional install locations checked when
// `brew` is not on PATH (Apple Silicon and Intel prefixes respectively).
var homebrewFallbackPaths = []string{
	"/opt/homebrew/bin/brew",
	"/usr/local/bin/brew",
}

// errHomebrewNotReady is returned when a method is called before Detect.
var errHomebrewNotReady = errors.New("homebrew backend not initialized: call Detect() first")

// NewHomebrewBackend creates a new Homebrew backend instance.
// Call Detect() before using any other methods.
func NewHomebrewBackend() *HomebrewBackend {
	return &HomebrewBackend{
		run:      execBrew,
		lookPath: exec.LookPath,
		stat:     os.Stat,
	}
}

func (h *HomebrewBackend) Name() string { return "homebrew" }

// Detect locates the brew executable. It first asks PATH, then falls back to the
// standard Apple Silicon / Intel prefixes. Returns a user-friendly Chinese error
// pointing at https://brew.sh when Homebrew cannot be found.
func (h *HomebrewBackend) Detect() error {
	lookPath := h.lookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	stat := h.stat
	if stat == nil {
		stat = os.Stat
	}

	var candidates []string
	if p, err := lookPath("brew"); err == nil && p != "" {
		candidates = append(candidates, p)
	}
	candidates = append(candidates, homebrewFallbackPaths...)

	for _, p := range candidates {
		if _, err := stat(p); err == nil {
			h.execPath = p
			h.ready = true
			return nil
		}
	}

	return fmt.Errorf("未找到 Homebrew (brew)。请先安装 Homebrew：https://brew.sh ，" +
		"安装后确保 brew 位于 PATH，或存在于 /opt/homebrew/bin/brew 或 /usr/local/bin/brew")
}

// IsInstalled reports whether id is installed as either a formula or a cask.
// A non-zero exit from `brew list` means "not installed" (not an error); only
// genuine failures (e.g. brew cannot be executed) surface as errors.
func (h *HomebrewBackend) IsInstalled(ctx context.Context, id string) (bool, error) {
	if !h.ready {
		return false, errHomebrewNotReady
	}

	formula, err := h.installedInChannel(ctx, "formula", id)
	if err != nil {
		return false, err
	}
	if formula {
		return true, nil
	}
	return h.installedInChannel(ctx, "cask", id)
}

// installedInChannel runs `brew list --<channel> <id>`. Exit code 0 means the
// package is present in that channel; a non-zero exit means it is absent.
func (h *HomebrewBackend) installedInChannel(ctx context.Context, channel, id string) (bool, error) {
	out, err := h.runBrew(ctx, h.env(""), "list", "--"+channel, id)
	if err != nil {
		var exitErr *brewExitError
		if errors.As(err, &exitErr) {
			return false, nil
		}
		return false, fmt.Errorf("检查 %s %q 是否已安装失败: %w", channel, id, err)
	}
	_ = out
	return true, nil
}

// InstalledSet reports every installed formula name and cask token in one pass,
// using `brew list --formula -1` and `brew list --cask -1`. This powers a fast
// (sub-second) status load in the GUI instead of two `brew` calls per package.
// A non-zero exit from either listing means "none installed in that channel",
// not an error.
func (h *HomebrewBackend) InstalledSet(ctx context.Context) (map[string]bool, error) {
	if !h.ready {
		return nil, errHomebrewNotReady
	}

	set := make(map[string]bool)
	for _, channel := range []string{"formula", "cask"} {
		out, err := h.runBrew(ctx, h.env(""), "list", "--"+channel, "-1")
		if err != nil {
			var exitErr *brewExitError
			if errors.As(err, &exitErr) {
				continue // nothing installed in this channel
			}
			return nil, fmt.Errorf("获取已安装的 %s 包失败: %w", channel, err)
		}
		for _, name := range parseBrewList(out.Stdout) {
			set[name] = true
		}
	}
	return set, nil
}

// Outdated lists installed packages that have updates available, via
// `brew outdated --quiet` (one name per line). A non-zero exit is reported
// as an error, unlike IsInstalled where non-zero means "not found".
func (h *HomebrewBackend) Outdated(ctx context.Context) ([]string, error) {
	if !h.ready {
		return nil, errHomebrewNotReady
	}
	out, err := h.runBrew(ctx, h.env(""), "outdated", "--quiet")
	if err != nil {
		return nil, fmt.Errorf("检查可更新版本失败: %w", err)
	}
	return parseBrewOutdated(out.Stdout), nil
}

// Search queries the full Homebrew repository (all taps, formulae and casks)
// via `brew search <query>`. Modern `brew search` prints results in two
// sections — `==> Formulae` and `==> Casks` — with names laid out in columns;
// this parser splits columns and tags each hit with its channel. A non-zero
// exit means "no matches", not an error. Results are capped to keep the UI fast.
func (h *HomebrewBackend) Search(ctx context.Context, query string) ([]SearchHit, error) {
	if !h.ready {
		return nil, errHomebrewNotReady
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}

	out, err := h.runBrew(ctx, h.env(""), "search", query)
	if err != nil {
		var exitErr *brewExitError
		if errors.As(err, &exitErr) {
			return nil, nil // no matches
		}
		return nil, fmt.Errorf("搜索 Homebrew 失败: %w", err)
	}

	return parseBrewSearch(out.Stdout), nil
}

// brew 输出的解析都抽成纯函数：macOS 上真实的 `brew` 在 Windows 的 CI 里跑不了，
// 但「这段文本怎么变成一个名字」是纯逻辑，可以在任何平台测。

// splitBrewLines 把 brew 的一行一个名字的输出拆开，丢掉空行与首尾空白。
func splitBrewLines(out string) []string {
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// parseBrewList 解析 `brew list --formula -1` / `--cask -1`。
func parseBrewList(out string) []string { return splitBrewLines(out) }

// parseBrewOutdated 解析 `brew outdated --quiet`。
func parseBrewOutdated(out string) []string { return splitBrewLines(out) }

// brewSearchCap 限制搜索结果条数，避免界面被几百个候选撑爆。
const brewSearchCap = 60

// parseBrewSearch 解析 `brew search <q>`：现代输出分成
// `==> Formulae` 与 `==> Casks` 两节，节内是列对齐的名字。
// 出现在任何节之前的名字 kind 留空（后端会按 formula 兜底）。
func parseBrewSearch(out string) []SearchHit {
	var hits []SearchHit
	kind := ""
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "==>") {
			switch {
			case strings.Contains(line, "Cask"):
				kind = "cask"
			case strings.Contains(line, "Formula"):
				kind = "formula"
			}
			continue
		}
		// 结果行是列对齐的："git    git-absorb    git-annex"。
		for _, name := range strings.Fields(line) {
			if name == "" {
				continue
			}
			hits = append(hits, SearchHit{Name: name, Kind: kind, Source: "brew"})
		}
	}
	if len(hits) > brewSearchCap {
		hits = hits[:brewSearchCap]
	}
	return hits
}

// brewInfoJSON 是 `brew info --json=v2` 的返回结构，只取我们用到的字段。
//
// formulae 与 casks 是两条互斥的通道：同名包只会出现在其中一条里，
// 判断顺序就是「先 formula 后 cask」。
type brewInfoJSON struct {
	Formulae []struct {
		Name      string `json:"name"`
		Desc      string `json:"desc"`
		Homepage  string `json:"homepage"`
		SourceURL struct {
			Stable struct {
				URL string `json:"url"`
			} `json:"stable"`
		} `json:"urls"`
		Versions struct {
			Stable string `json:"stable"`
		} `json:"versions"`
	} `json:"formulae"`
	Casks []struct {
		Token    string `json:"token"`
		Desc     string `json:"desc"`
		Homepage string `json:"homepage"`
		URL      string `json:"url"`
		Version  string `json:"version"`
	} `json:"casks"`
}

// parseBrewInfo 把 `brew info --json=v2` 的输出解析成 PackageInfo，
// 并返回更新历史要用的仓库名与公式目录（Formula / Casks）。
//
// 抽成纯函数是为了能在任何平台测：真实 brew 只在 macOS 上有。
func parseBrewInfo(stdout, name string) (info *PackageInfo, repo, fileSubdir string, err error) {
	var raw brewInfoJSON
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		return nil, "", "", fmt.Errorf("解析 brew info: %w", err)
	}

	info = &PackageInfo{Name: name}
	switch {
	case len(raw.Formulae) > 0:
		f := raw.Formulae[0]
		info.Kind = "formula"
		info.Desc = f.Desc
		info.Homepage = f.Homepage
		info.Version = f.Versions.Stable
		info.SourceURL = f.SourceURL.Stable.URL
		return info, "Homebrew/homebrew-core", "Formula", nil
	case len(raw.Casks) > 0:
		c := raw.Casks[0]
		info.Kind = "cask"
		info.Desc = c.Desc
		info.Homepage = c.Homepage
		info.Version = c.Version
		info.SourceURL = c.URL
		return info, "Homebrew/homebrew-cask", "Casks", nil
	default:
		return nil, "", "", fmt.Errorf("未找到包 %s", name)
	}
}

// Info returns detailed metadata for a package: description, version, homepage
// from `brew info --json=v2`, plus recent update history fetched from the
// Homebrew/homebrew-core (formula) or homebrew-cask (cask) GitHub history for
// that formula/cask file. The GitHub call is best-effort — offline it is
// skipped without failing the whole call.
func (h *HomebrewBackend) Info(ctx context.Context, name string) (*PackageInfo, error) {
	if !h.ready {
		return nil, errHomebrewNotReady
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("包名为空")
	}

	out, err := h.runBrew(ctx, h.env(""), "info", "--json=v2", name)
	if err != nil {
		return nil, fmt.Errorf("获取 %s 的包信息失败: %w", name, err)
	}

	info, repo, fileSubdir, err := parseBrewInfo(out.Stdout, name)
	if err != nil {
		return nil, err
	}

	// Update history from GitHub: file lives at <fileSubdir>/<first-letter>/<name>.rb
	first := strings.ToLower(string([]rune(name)[0]))
	path := fmt.Sprintf("%s/%s/%s.rb", fileSubdir, first, name)
	info.HistoryURL = fmt.Sprintf("https://github.com/%s/commits/HEAD/%s", repo, path)

	entries := fetchGitHubCommits(ctx, repo, path, 5)
	if len(entries) > 0 {
		info.Updates = entries
		info.Updated = entries[0].Date
	}
	return info, nil
}

// fetchGitHubCommits returns up to `limit` recent commits for a path in a
// Homebrew tap repo. It silently returns nil on any error (offline / rate
// limit) so package info still works without network.
func fetchGitHubCommits(ctx context.Context, repo, path string, limit int) []UpdateEntry {
	url := fmt.Sprintf("https://api.github.com/repos/%s/commits?path=%s&per_page=%d", repo, path, limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var commits []struct {
		Commit struct {
			Message   string `json:"message"`
			Committer struct {
				Date string `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&commits); err != nil {
		return nil
	}
	out := make([]UpdateEntry, 0, len(commits))
	for _, c := range commits {
		date := c.Commit.Committer.Date
		if d, err := time.Parse(time.RFC3339, date); err == nil {
			date = d.Format("2006-01-02")
		}
		msg := strings.TrimSpace(c.Commit.Message)
		if i := strings.IndexByte(msg, '\n'); i > 0 {
			msg = msg[:i]
		}
		out = append(out, UpdateEntry{Date: date, Message: msg})
	}
	return out
}

// Install installs id honouring opts.Kind:
//   - "cask"    → brew install --cask <id>
//   - "formula" → brew install <id>
//   - ""        → try the formula channel first; if Homebrew reports that no
//     such formula exists, retry on the cask channel (auto-detect).
func (h *HomebrewBackend) Install(ctx context.Context, id string, opts InstallOptions) (*Output, error) {
	if !h.ready {
		return nil, errHomebrewNotReady
	}
	env := h.env(opts.Proxy)

	switch opts.Kind {
	case "cask":
		return h.runBrewWith(ctx, env, opts.OnLine, "install", "--cask", id)
	case "formula":
		return h.runBrewWith(ctx, env, opts.OnLine, "install", id)
	case "":
		out, err := h.runBrewWith(ctx, env, opts.OnLine, "install", id)
		if err == nil {
			return out, nil
		}
		if isFormulaUnavailable(out, err) {
			return h.runBrewWith(ctx, env, opts.OnLine, "install", "--cask", id)
		}
		return out, err
	default:
		return nil, fmt.Errorf("未知的 Homebrew kind %q（应为 \"formula\" 或 \"cask\"）", opts.Kind)
	}
}

// Uninstall removes id from whichever channel it is installed in. Casks are
// checked first; anything else falls back to the formula channel.
func (h *HomebrewBackend) Uninstall(ctx context.Context, id string) (*Output, error) {
	if !h.ready {
		return nil, errHomebrewNotReady
	}
	env := h.env("")

	cask, err := h.installedInChannel(ctx, "cask", id)
	if err != nil {
		return nil, err
	}
	if cask {
		return h.runBrew(ctx, env, "uninstall", "--cask", id)
	}
	return h.runBrew(ctx, env, "uninstall", id)
}

// env builds the process environment: the caller's environment plus the flags
// that keep brew non-interactive and quiet, and proxy variables when a proxy is
// configured.
func (h *HomebrewBackend) env(proxy string) []string {
	env := os.Environ()
	// 这四条也必须走 mergeEnv：CI 的 ubuntu runner 上本来就装着 Homebrew，
	// 环境里已经有 HOMEBREW_NO_AUTO_UPDATE，直接 append 会变成两条同名变量。
	env = mergeEnv(env, []string{
		"HOMEBREW_NO_AUTO_UPDATE=1",
		"HOMEBREW_NO_ENV_HINTS=1",
		"HOMEBREW_NO_INSTALL_CLEANUP=1",
		"HOMEBREW_NO_ANALYTICS=1",
	}, envKeysCaseInsensitive())
	// 让 `sis mirror` 配的镜像对 sis 自己调起的 brew 也生效：从 Finder /
	// 桌面图标启动时 shell rc 不会被 source，只有 mirror.env 还在。
	env = mergeEnv(env, mirror.EnvVars(), envKeysCaseInsensitive())
	if proxy != "" {
		vars := []string{
			"ALL_PROXY=" + proxy,
			"HTTPS_PROXY=" + proxy,
			"HTTP_PROXY=" + proxy,
		}
		if !envKeysCaseInsensitive() {
			// Unix 上大小写是两个不同的变量，curl / git 会读小写那套；
			// Windows 环境变量不区分大小写，加小写只会制造重复。
			vars = append(vars,
				"all_proxy="+proxy,
				"https_proxy="+proxy,
				"http_proxy="+proxy,
			)
		}
		env = mergeEnv(env, vars, envKeysCaseInsensitive())
	}
	return env
}

// runBrew routes a command through the injectable runner.
func (h *HomebrewBackend) runBrew(ctx context.Context, env []string, args ...string) (*Output, error) {
	return h.runBrewWith(ctx, env, nil, args...)
}

// runBrewWith 与 runBrew 相同，但把 brew 的输出逐行转给 onLine。
func (h *HomebrewBackend) runBrewWith(ctx context.Context, env []string, onLine LineSink, args ...string) (*Output, error) {
	run := h.run
	if run == nil {
		run = execBrew
	}
	return run(ctx, brewInvocation{ExecPath: h.execPath, Env: env, Args: args, OnLine: onLine})
}

// isFormulaUnavailable reports whether a failed `brew install <id>` failed
// specifically because the formula does not exist — the signal for the
// formula→cask auto-fallback.
func isFormulaUnavailable(out *Output, err error) bool {
	if err == nil {
		return false
	}
	var b strings.Builder
	if out != nil {
		b.WriteString(out.Stdout)
		b.WriteByte(' ')
		b.WriteString(out.Stderr)
	}
	b.WriteByte(' ')
	b.WriteString(err.Error())
	msg := strings.ToLower(b.String())

	for _, needle := range []string{
		"no available formula",
		"no formulae found",
		"no formula with",
	} {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
}

// execBrew is the production runner: it executes brew with the given invocation.
func execBrew(ctx context.Context, inv brewInvocation) (*Output, error) {
	start := time.Now()
	cmd := execx.Command(ctx, inv.ExecPath, inv.Args...)
	if inv.Env != nil {
		cmd.Env = inv.Env
	}

	// 用 teeWriter 而不是裸 Buffer：brew 每吐一行就回调一次，进度才能实时刷新。
	// 以前这里是 bytes.Buffer，装一个包要 5 秒却全程没有任何中间输出。
	stdout := newTeeWriter(inv.OnLine)
	stderr := newTeeWriter(inv.OnLine)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	// brew 装 .pkg 类 cask 时会调用 `sudo installer`，sudo 需要能从终端读密码。
	// 不接 stdin 的话子进程拿到的是空设备，sudo 直接失败——而且报的是英文。
	// 只有在真的有终端时才接：GUI 里没有终端，接了也没意义。
	if stdinIsTerminal() {
		cmd.Stdin = os.Stdin
	}

	err := cmd.Run()
	// 收尾：最后一行可能没有换行符，flush 一次再取全文。
	stdout.flush()
	stderr.flush()
	out := &Output{
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		DurationMs: time.Since(start).Milliseconds(),
	}

	if err == nil {
		out.ExitCode = 0
		return out, nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		out.ExitCode = exitErr.ExitCode()
		return out, &brewExitError{ExitCode: out.ExitCode, Stderr: stderr.String()}
	}

	return out, fmt.Errorf("执行 brew 失败: %w", err)
}

// stdinIsTerminal 判断当前进程有没有可交互的终端。
//
// 用来决定要不要把 os.Stdin 接给 brew：只有真有终端时接了才有意义，
// GUI 里（Windows 子系统、WebView2 窗口）接了也是空设备。
func stdinIsTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// mergeEnv 把 over 里的键覆盖到 base 上，同名只保留一份。
//
// 直接 append 会在 base 里已经有同名键时留下两份，而子进程拿到哪一份取决于
// 运行时实现——环境变量这种东西不能靠「后写的赢」去赌。
//
// foldKeys 表示比较键时忽略大小写：Windows 的环境变量本来就不区分大小写，
// 父进程里有 `https_proxy` 而我们追加 `HTTPS_PROXY` 时，系统看到的是两个
// 同名变量，取到哪个说不准。Unix 上必须区分——那里大小写是两个变量。
func mergeEnv(base, over []string, foldKeys bool) []string {
	if len(over) == 0 {
		return base
	}
	keyOf := func(k string) string {
		if foldKeys {
			return strings.ToUpper(k)
		}
		return k
	}
	idx := make(map[string]int, len(base))
	for i, kv := range base {
		if k, _, ok := strings.Cut(kv, "="); ok {
			idx[keyOf(k)] = i
		}
	}
	for _, kv := range over {
		k, _, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		key := keyOf(k)
		if i, exists := idx[key]; exists {
			base[i] = kv
			continue
		}
		idx[key] = len(base)
		base = append(base, kv)
	}
	return base
}

// envKeysCaseInsensitive 说明这个平台的环境变量是否区分大小写。
func envKeysCaseInsensitive() bool { return runtime.GOOS == "windows" }
