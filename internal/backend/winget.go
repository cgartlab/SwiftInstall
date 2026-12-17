package backend

import (
	"context"
	"errors"
	"fmt"
	"github.com/cgartlab/SwiftInstall/internal/execx"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

// WingetBackend implements Backend using Windows Package Manager (winget).
type WingetBackend struct {
	execPath string
	ready    bool

	// runFn executes a winget invocation. It is injectable so unit tests never
	// touch the real winget binary. NewWingetBackend wires execWinget; Detect
	// and every command route through runWinget, which falls back to the
	// package-level default when runFn is nil.
	runFn wingetRunner
	// lookPath locates the winget executable. Injectable for the same reason;
	// Detect falls back to exec.LookPath when nil.
	lookPath func(string) (string, error)
}

// wingetInvocation is a single, fully-resolved winget command line.
type wingetInvocation struct {
	ExecPath string
	Args     []string
	OnLine   LineSink
}

// wingetRunner runs a wingetInvocation and captures its result. Tests replace
// this via WingetBackend.run.
type wingetRunner func(ctx context.Context, inv wingetInvocation) (*Output, error)

// wingetExitError is returned when winget runs to completion but exits
// non-zero. A non-zero exit is the normal "package not found" signal for
// `winget list`, so callers such as IsInstalled can detect it and treat it as
// "not installed" rather than a genuine failure.
type wingetExitError struct {
	ExitCode int
	Stderr   string
}

func (e *wingetExitError) Error() string {
	msg := strings.TrimSpace(e.Stderr)
	if msg == "" {
		return fmt.Sprintf("winget exited with code %d", e.ExitCode)
	}
	return fmt.Sprintf("winget exited with code %d: %s", e.ExitCode, msg)
}

// NewWingetBackend creates a new winget backend instance.
// Call Detect() before using any other methods.
func NewWingetBackend() *WingetBackend {
	return &WingetBackend{
		runFn:    execWinget,
		lookPath: exec.LookPath,
	}
}

func (w *WingetBackend) Name() string { return "winget" }

// Detect locates the winget executable and verifies it's usable.
func (w *WingetBackend) Detect() error {
	lookPath := w.lookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	path, err := lookPath("winget.exe")
	if err != nil {
		// Try common locations as fallback
		path, err = lookPath("winget")
		if err != nil {
			// One line on purpose: callers print this inside an aligned
			// key/value row, and a second line would break the column.
			return fmt.Errorf("没有找到 winget；Win11 与多数 Win10 已内置，缺失时可从 https://aka.ms/getwinget 安装")
		}
	}
	w.execPath = path
	w.ready = true
	return nil
}

// IsInstalled checks if a package is installed using `winget list --id <id> --exact`.
func (w *WingetBackend) IsInstalled(ctx context.Context, id string) (bool, error) {
	if !w.ready {
		return false, fmt.Errorf("winget backend not initialized: call Detect() first")
	}

	out, err := w.runWinget(ctx,
		"list", "--id", id, "--exact", "--accept-source-agreements")
	if err != nil {
		// winget 在找不到时返回非零。但 `--id ... --exact` 是**大小写敏感**的，
		// 而清单里的写法常和 winget 记的不一样（清单 Filosottile.Mkcert、
		// winget FiloSottile.mkcert）。直接返回 false 会让 status / plan / run
		// 对一个装着的包报「未安装」——用户看到「明明装着却说没装」。
		// 查不到时按 winget list 里的真实写法再确认一次。
		if isWingetEmptyResult(err, out) {
			return w.canonicalInstalledID(ctx, id) != "", nil
		}
		return false, fmt.Errorf("check installed status: %w", err)
	}

	// 输出里的 ID 大小写可能与传入的不同：按大小写不敏感比对。
	// （以前是 strings.Contains(out.Stdout, id)，同样对不上。）
	want := strings.ToLower(strings.TrimSpace(id))
	for _, got := range ParseWingetList(out.Stdout) {
		if strings.ToLower(got) == want {
			return true, nil
		}
	}
	return false, nil
}

// InstalledSet reports every installed package identifier in a single
// `winget list` call, keyed by identifier. It is what makes `sis status` usable
// on Windows: without it the CLI probes each manifest entry with its own
// `winget list --id <id>`, which took ~200s for a 53-package manifest, while one
// full listing costs a couple of seconds.
//
// A listing that yields no rows is not an error — it returns an empty set with a
// nil error, so callers simply see "nothing installed". Only a genuine failure
// (winget could not be started, or exited non-zero for a reason other than
// "no matching package") is returned as an error, which lets callers fall back
// to per-package probing.
func (w *WingetBackend) InstalledSet(ctx context.Context) (map[string]bool, error) {
	if !w.ready {
		return nil, fmt.Errorf("winget backend not initialized: call Detect() first")
	}

	out, err := w.runWinget(ctx,
		"list", "--accept-source-agreements", "--disable-interactivity")
	if err != nil {
		if isWingetEmptyResult(err, out) {
			return map[string]bool{}, nil
		}
		return nil, fmt.Errorf("list installed packages: %w", err)
	}
	if out == nil {
		return map[string]bool{}, nil
	}
	set := parseWingetList(out.Stdout)
	// 有些包在 winget list 里的条目标识与清单 ID 完全不同（如 Office 的 ARP 记录），
	// 按 ID 匹配永远看不到，这里用别名补上。
	applyInstalledAliases(set)
	return set, nil
}

// wingetColumnGap splits a `winget list` table row into cells. winget separates
// columns with two or more spaces, while a single space belongs to the cell
// itself (package names such as "Microsoft Visual Studio Code" contain them), so
// strings.Fields would shred the Name column and shift the Id column.
var wingetColumnGap = regexp.MustCompile(`[ \t]{2,}`)

// wingetVersionLike matches a cell that can only be a version or winget's version
// placeholder, never a package identifier: "9.0.30729.6161", "Unknown".
var wingetVersionLike = regexp.MustCompile(`^(?i:unknown|[0-9][0-9.]*)$`)

// wingetEmptyResultCodes are the exit codes winget uses for "no matching
// package": 0x8A150014 on current releases (observed on 1.29.380), 0x8A15002B on
// others. The message that comes with them is localized ("No installed package
// found matching input criteria." on English Windows,
// "找不到与输入条件匹配的已安装程序包。" on Chinese Windows), so the exit code is
// the locale-independent signal; the English text is a second chance for a
// release that reports a different code.
var wingetEmptyResultCodes = map[int]bool{0x8A150014: true, 0x8A15002B: true}

// isWingetEmptyResult reports whether a failed `winget list` actually means "no
// installed packages found", which is an empty set rather than a failure.
func isWingetEmptyResult(err error, out *Output) bool {
	var exitErr *wingetExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	if wingetEmptyResultCodes[exitErr.ExitCode] {
		return true
	}
	text := strings.ToLower(exitErr.Stderr)
	if out != nil {
		text += strings.ToLower(out.Stdout)
	}
	return strings.Contains(text, "no installed package found")
}

// parseWingetList extracts the Id column of `winget list` output into a set.
//
// Robustness notes, all of them taken from real output:
//   - Columns are separated by two or more spaces, while a single space belongs
//     to the cell ("Microsoft Visual Studio Code", "ARP\Machine\X64\Steam App
//     312520"), so strings.Fields would shred the Name column and shift the Id
//     column; the row is split on runs of two-or-more spaces instead.
//   - The header is localized ("名称 / ID / 版本 / 可用 / 源" on Chinese Windows,
//     "Name / Id / Version / Available / Source" on English), so the Id column is
//     located by its Id/ID cell rather than by position, and both the header row
//     and the dashed rule under it are skipped.
//   - The Id column is taken by cell index rather than by byte offset: winget
//     pads columns by *display* width, so a CJK header ("名称" is 4 columns but 6
//     bytes) makes header-derived byte offsets wrong on every data row. Splitting
//     is width-agnostic, and it parsed all 248 rows of a real listing exactly.
//   - Both the original and the lower-case identifier are inserted: winget
//     matches ids case-insensitively, so a caller may look up either the manifest
//     spelling or its lower-case form.
//
// Outdated 用 `winget upgrade` 列出这台机器上可升级的包。
//
// Windows 以前没有实现这个能力，界面上的「检查更新」永远返回 400
// 「当前后端不支持检查更新」——按钮点了只弹一句失败，等于摆设。
// --include-unknown 让版本号认不出来的包也列出来（它们同样能升级）。
func (w *WingetBackend) Outdated(ctx context.Context) ([]string, error) {
	out, err := w.runWinget(ctx, "upgrade", "--include-unknown",
		"--accept-source-agreements", "--disable-interactivity")
	if err != nil {
		return nil, err
	}
	return parseWingetUpgrade(out.Stdout), nil
}

// parseWingetUpgrade 从 `winget upgrade` 的表格里取出一列包 ID。
//
// 表格列与 `winget list` 相同（名称 / ID / 版本 / 可用 / 源），所以复用同一套
// 列定位与溢出处理；尾部的中文统计行（"N 个升级可用"）没有 ID 单元格，自然被跳过。
// parseWingetUpgrade 从 `winget upgrade` 的表格里取出包 ID。
//
// 只保留这一份实现。以前这里和 parseWingetUpgradeDetailed 是两套独立解析，
// 第 42 轮修了前者的列溢出、后者没跟着修，于是界面「更新」列表一直吐出
// 空版本号——同一个命令两份解析，修一份等于没修。
func parseWingetUpgrade(stdout string) []string {
	entries := parseWingetUpgradeDetailed(stdout)
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.ID)
	}
	return ids
}

var _ OutdatedProvider = (*WingetBackend)(nil)

// Search 用 `winget search` 搜仓库里的包。
//
// 以前 Windows 上这条命令只会回「当前后端 (winget) 不支持仓库搜索」——winget
// 明明支持搜索，是后端没实现，报错却把责任推给后端，用户在 Windows 上等于没这条命令。
//
// SearchHit 没有单独的 ID 字段：Name 放的就是可安装的包 ID（与 brew 把 formula
// 名放 Name 一致），人类可读的显示名放进 Desc。
func (w *WingetBackend) Search(ctx context.Context, query string) ([]SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	out, err := w.runWinget(ctx, "search", "--query", query,
		"--accept-source-agreements", "--disable-interactivity")
	if err != nil {
		// winget 找不到匹配项时返回非零退出码：那是"没有结果"，不是失败。
		if out != nil && (strings.Contains(out.Stdout, "找不到与输入条件匹配") ||
			strings.Contains(strings.ToLower(out.Stderr), "no package found")) {
			return nil, nil
		}
		return nil, err
	}
	return parseWingetSearch(out.Stdout), nil
}

// parseWingetSearch 解析 `winget search` 的表格：名称 / ID / 版本 / 源。
// plausibleWingetID 判断一个单元格是否可能是包 ID。
//
// 除了 isWingetID 的基本过滤，还要求它是**单个词**：winget 的「匹配」列长这样——
// `Tag: 7zip`、`Moniker: git`，带空格和冒号。行宽不够时名称列会把 ID 与版本挤进
// 前一格，此时按列取到的正是这一列，直接当 ID 输出就会得到装不了的假包。
func plausibleWingetID(s string) bool {
	if s == "" || strings.ContainsAny(s, " \t:") {
		return false
	}
	return isWingetID(s)
}

// recoverWingetID 从被压扁的单元格里把 ID 捞出来：从右往左找第一个像 ID 的词，
// 跳过版本号（`Elcomsoft.ArchivePassword 4.66.266.6965` → 前者）。
func recoverWingetID(cell string) string {
	fields := strings.Fields(cell)
	for i := len(fields) - 1; i >= 0; i-- {
		f := fields[i]
		if wingetVersionLike.MatchString(f) {
			continue
		}
		if likelyID(f) {
			return f
		}
	}
	return ""
}

// likelyID 是 recoverWingetID 的内层判断：带点或反斜杠的（Git.Git、ARP\Machine\…）
// 或足够长的纯字母数字（商店 ID 9NBLGGH4R32NV）。
func likelyID(s string) bool {
	if !plausibleWingetID(s) {
		return false
	}
	return strings.ContainsAny(s, ".\\") || len(s) >= 8
}
func parseWingetSearch(stdout string) []SearchHit {
	lines := strings.Split(stdout, "\n")
	idIdx, headerLine := wingetIDColumn(lines)
	var hits []SearchHit
	seen := map[string]bool{}
	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if i == headerLine || strings.TrimSpace(line) == "" || isWingetRule(line) {
			continue
		}
		cells := wingetColumnGap.Split(line, -1)
		if len(cells) <= idIdx {
			continue
		}
		id := strings.TrimSpace(cells[idIdx])
		if !plausibleWingetID(id) {
			// 名称过长时 ID 与版本被挤进前一格；也可能取到的是「匹配」列。
			if idIdx > 0 {
				id = recoverWingetID(cells[idIdx-1])
			}
		}
		if !plausibleWingetID(id) || seen[strings.ToLower(id)] {
			continue
		}
		seen[strings.ToLower(id)] = true
		name := strings.TrimSpace(cells[idIdx-1])
		// 名称列宽不够时 winget 会把 ID 挤进同一格，去掉尾巴上的 ID 才是名字。
		if strings.HasSuffix(name, id) {
			name = strings.TrimSpace(strings.TrimSuffix(name, id))
		}
		hits = append(hits, SearchHit{Name: id, Source: "winget", Desc: name})
	}
	return hits
}

// ParseWingetList 导出给 internal/audit 用：同一个 `winget list` 只该有一份解析。
//
// 以前 audit 自己写了一份「按两个以上空格切列」的解析，没有表头/分隔线判断，
// 也没有版本号与列溢出的处理，于是体检的「已安装程序」里混进了 9.0.30729.6161
// 这种版本号，以及 AMD 这种被截断的名字——用户看到的是明显坏掉的数据。
func ParseWingetList(stdout string) []string {
	set := parseWingetList(stdout)
	// parseWingetList 每个 ID 存了原样与小写两份（供 IsInstalled 按任意大小写查）。
	// 这里每个包只留一份，且优先保留原样写法（Git.Git 而不是 git.git）。
	seen := map[string]bool{}
	ids := make([]string, 0, len(set)/2)
	for id := range set {
		if id != strings.ToLower(id) {
			seen[strings.ToLower(id)] = true
			ids = append(ids, id)
		}
	}
	for id := range set {
		if id == strings.ToLower(id) && !seen[id] {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

var _ Searcher = (*WingetBackend)(nil)

func parseWingetList(stdout string) map[string]bool {
	set := make(map[string]bool)
	lines := strings.Split(stdout, "\n")

	idIdx, headerLine := wingetIDColumn(lines)
	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if i == headerLine || strings.TrimSpace(line) == "" || isWingetRule(line) {
			continue
		}

		// A row without an Id cell is prose ("No installed package found
		// matching input criteria."), not a package.
		cells := wingetColumnGap.Split(line, -1)
		if len(cells) <= idIdx {
			continue
		}
		id := strings.TrimSpace(cells[idIdx])
		if wingetVersionLike.MatchString(id) && idIdx > 0 {
			// The Id column holds a version: winget let the Name overflow its
			// column, so the Name and Id merged into the previous cell.
			if merged := wingetOverflowedID(cells[idIdx-1]); merged != "" {
				id = merged
			}
		}
		if !isWingetID(id) {
			continue
		}
		set[id] = true
		set[strings.ToLower(id)] = true
	}
	return set
}

// wingetIDColumn finds the index of the Id column in the header row of a
// `winget list` table, and the header's line number (so it can be skipped). It
// falls back to winget's usual layout — Id as the second column — when no header
// is present.
func wingetIDColumn(lines []string) (idIdx, headerLine int) {
	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" || isWingetRule(line) {
			continue
		}
		for c, cell := range wingetColumnGap.Split(line, -1) {
			if strings.EqualFold(strings.TrimSpace(cell), "id") {
				return c, i
			}
		}
	}
	return 1, -1
}

// wingetOverflowedID recovers the identifier from a cell that holds a Name and an
// Id merged by a single space. winget sizes the Name column by display width, so a
// Name that is one character too wide is printed without padding and the Id follows
// after one space — real example from winget 1.29.380:
//
//	Microsoft Visual C++ 2008 Redistributable - x64 9.0.30729.6161 Microsoft.VCRedist.2008.x64   9.0.30729.6161   winget
//
// The merged cell ends in the Id, so the Id is its last token. It is only accepted
// when it looks like one (a dot or a backslash, as in "Git.Git" or "ARP\Machine\…")
// rather than a bare version, so a plain Name cell yields "".
func wingetOverflowedID(cell string) string {
	fields := strings.Fields(cell)
	if len(fields) == 0 {
		return ""
	}
	last := fields[len(fields)-1]
	if !strings.ContainsAny(last, ".\\") || wingetVersionLike.MatchString(last) {
		// 名称太长会把「名称 + ID + 已装版本」挤成一个单元格，此时最后一个
		// token 是版本号，ID 在它左边。从右往左找第一个像 ID 的 token。
		// 实测：Microsoft Visual C++ Redistributable 这两行就是这样，
		// 不这样找回，它们的更新会被静默漏掉（39 条只认出 37 条）。
		for i := len(fields) - 2; i >= 0; i-- {
			f := fields[i]
			if strings.ContainsAny(f, ".\\") && !wingetVersionLike.MatchString(f) {
				return f
			}
		}
		return ""
	}
	return last
}

// isWingetRule reports whether line is the dashed rule winget prints under the
// table header (only '-' and spaces).
func isWingetRule(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	for _, r := range trimmed {
		if r != '-' && r != ' ' {
			return false
		}
	}
	return true
}

// isWingetID filters out values that are not package identifiers: empty cells,
// the header label itself, a dashed rule, and a version cell that leaked into the
// Id column. winget's "no installed package found" message is prose without a
// column gap, so it yields no Id cell anyway.
func isWingetID(id string) bool {
	return id != "" &&
		!strings.EqualFold(id, "id") &&
		!isWingetRule(id) &&
		!wingetVersionLike.MatchString(id)
}

// Install installs a package using `winget install --id <id> --exact --silent`.
func (w *WingetBackend) Install(ctx context.Context, id string, opts InstallOptions) (*Output, error) {
	if !w.ready {
		return nil, fmt.Errorf("winget backend not initialized: call Detect() first")
	}

	buildArgs := func(useID string) []string {
		args := []string{
			"install", "--id", useID, "--exact", "--silent",
			"--accept-package-agreements", "--accept-source-agreements",
		}
		if opts.Proxy != "" {
			args = append(args, "--proxy", opts.Proxy)
		}
		return args
	}

	out, err := w.runWith(ctx, opts.OnLine, buildArgs(id)...)
	if err != nil && isWingetEmptyResult(err, out) {
		// 与 Uninstall 同一个根因：winget 的 --exact 大小写敏感。清单里写
		// Filosottile.Mkcert，而源目录里是 FiloSottile.mkcert —— 安装会报
		// 「找不到与输入条件匹配的包」。实测这两个包在源里用清单写法查不到、
		// 用真实写法查得到。
		// 失败时按源目录里的真实写法重试一次。
		if canon := w.canonicalCatalogID(ctx, id); canon != "" && canon != id {
			if out2, err2 := w.runWith(ctx, opts.OnLine, buildArgs(canon)...); err2 == nil {
				return out2, classifyWinget(out2, nil)
			}
		}
	}
	return out, classifyWinget(out, err)
}

// canonicalCatalogID 在源目录里找出与 id 大小写不同的真实写法。
//
// 用 `winget search --id <全小写>`（不带 --exact）——不带 --exact 时匹配是
// 大小写不敏感的，正好能把真实写法带回来。只在安装/卸载失败后调用一次。
func (w *WingetBackend) canonicalCatalogID(ctx context.Context, id string) string {
	want := strings.ToLower(strings.TrimSpace(id))
	if want == "" {
		return ""
	}
	out, err := w.run(ctx, "search", "--id", want, "--accept-source-agreements", "--disable-interactivity")
	if err != nil || out == nil {
		return ""
	}
	for _, h := range parseWingetSearch(out.Stdout) {
		if strings.ToLower(h.Name) == want {
			return h.Name
		}
	}
	return ""
}

// Uninstall removes a package using `winget uninstall --id <id> --exact --silent`.
func (w *WingetBackend) Uninstall(ctx context.Context, id string) (*Output, error) {
	if !w.ready {
		return nil, fmt.Errorf("winget backend not initialized: call Detect() first")
	}

	out, err := w.run(ctx, "uninstall", "--id", id, "--exact", "--silent")
	if err != nil && isWingetEmptyResult(err, out) {
		// winget 的 --exact 匹配是**大小写敏感**的，而清单里的写法常常和 winget
		// 自己记的不一样：清单写 Filosottile.Mkcert，winget 记 FiloSottile.mkcert。
		// 于是卸载报「找不到与输入条件匹配的已安装程序包」——用户看到的是
		// 「明明装着却说没装」。实测一台机器上 5 个包里 5 个都对不上。
		// 失败时按 winget list 里的真实写法重试一次，仍失败就把原错误抛回去。
		if canon := w.canonicalInstalledID(ctx, id); canon != "" && canon != id {
			if out2, err2 := w.run(ctx, "uninstall", "--id", canon, "--exact", "--silent"); err2 == nil {
				return out2, classifyWinget(out2, nil)
			}
		}
	}
	return out, classifyWinget(out, err)
}

// canonicalInstalledID 从 `winget list` 里找出与 id 大小写不同的真实写法。
//
// 只在卸载失败后调用一次（一次 winget list 约 1–2 秒），正常路径不受影响。
func (w *WingetBackend) canonicalInstalledID(ctx context.Context, id string) string {
	out, err := w.run(ctx, "list", "--accept-source-agreements", "--disable-interactivity")
	if err != nil || out == nil {
		return ""
	}
	want := strings.ToLower(strings.TrimSpace(id))
	for _, got := range ParseWingetList(out.Stdout) {
		if strings.ToLower(got) == want {
			return got
		}
	}
	return ""
}

// classifyWinget turns a raw winget exit into the product's vocabulary: a
// restart is reported as a restart, and a known code says what to do about it.
// Anything unrecognised keeps winget's own words.
func classifyWinget(out *Output, err error) error {
	if err == nil {
		// winget 在 InstallFlow.cpp::ReportInstallerResult 里把 0x8A150109
		// （装完需重启）转成 S_OK，只打一行 warning。所以「需要重启」在成功
		// 路径上只能从输出里认——上游自己的 E2E 断言就是 ExitCode == S_OK
		// 且 stdout 含 "Restart your PC to finish installation."。
		// 不认这一条，needsReboot 永远是 0：命令行不提示重启，窗口里的
		// 「重启后生效」徽标也永不出现，随后复核还会把它列成「报告成功但查不到」。
		if out != nil && mentionsReboot(out.Stdout+"\n"+out.Stderr) {
			return &RebootRequiredError{Detail: "安装已完成，但需要重启才能生效"}
		}
		return nil
	}
	var exitErr *wingetExitError
	code := -1
	text := ""
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode
		text = exitErr.Stderr
	} else if out != nil && out.ExitCode != 0 {
		code = out.ExitCode
	}
	if out != nil {
		if text == "" {
			text = out.Stderr
		}
		text += "\n" + out.Stdout
	}
	if code >= 0 {
		return wrapExit(code, text)
	}
	return err
}

// rebootHints 是「装完了，但要重启」在输出里的样子。
//
// 中英文都要认：winget 的输出跟随系统语言，本机就是 zh-CN。
var rebootHints = []string{
	"restart your pc",
	"restart the computer",
	"restart is required",
	"a restart is required",
	"requires a restart",
	"reboot required",
	"restart to finish",
	"请重启",
	"需要重启",
	"重新启动",
	"重启电脑",
	"重启计算机",
}

// mentionsReboot reports whether winget's output says the machine has to restart.
func mentionsReboot(s string) bool {
	low := strings.ToLower(s)
	for _, h := range rebootHints {
		if strings.Contains(low, h) {
			return true
		}
	}
	return false
}

// run executes a winget command and captures output.
func (w *WingetBackend) run(ctx context.Context, args ...string) (*Output, error) {
	return w.runWinget(ctx, args...)
}

// runWith is run plus a sink for the command's output as it arrives.
func (w *WingetBackend) runWith(ctx context.Context, onLine LineSink, args ...string) (*Output, error) {
	run := w.runFn
	if run == nil {
		run = execWinget
	}
	return run(ctx, wingetInvocation{ExecPath: w.execPath, Args: args, OnLine: onLine})
}

// runWinget routes a command through the injectable runner.
func (w *WingetBackend) runWinget(ctx context.Context, args ...string) (*Output, error) {
	run := w.runFn
	if run == nil {
		run = execWinget
	}
	return run(ctx, wingetInvocation{ExecPath: w.execPath, Args: args})
}

// execWinget is the production runner: it executes winget with the given
// invocation, mirroring execBrew. A non-zero exit is surfaced as a
// *wingetExitError so IsInstalled can distinguish "not installed" from a
// genuine failure.
func execWinget(ctx context.Context, inv wingetInvocation) (*Output, error) {
	start := time.Now()
	cmd := execx.Command(ctx, inv.ExecPath, inv.Args...)

	// The buffer keeps the whole output for the exit-code classifiers; the sink,
	// when set, also receives each line as it arrives so a long download shows
	// progress instead of silence.
	stdout := newTeeWriter(inv.OnLine)
	stderr := newTeeWriter(inv.OnLine)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err := cmd.Run()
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
		return out, &wingetExitError{ExitCode: out.ExitCode, Stderr: stderr.String()}
	}

	return out, fmt.Errorf("execute winget: %w", err)
}

// OutdatedDetailed 返回可升级项，带上「当前版本 → 可用版本」。
//
// 界面上只写「36 个软件有更新」对用户没有用：他要知道是哪一个、从什么版本到
// 什么版本，才可能决定升不升。
func (w *WingetBackend) OutdatedDetailed(ctx context.Context) ([]OutdatedEntry, error) {
	out, err := w.runWinget(ctx, "upgrade", "--include-unknown",
		"--accept-source-agreements", "--disable-interactivity")
	if err != nil {
		if out != nil && (strings.Contains(out.Stdout, "没有可用的升级") ||
			strings.Contains(strings.ToLower(out.Stdout), "no applicable upgrade")) {
			return nil, nil
		}
		if isWingetEmptyResult(err, out) {
			return nil, nil
		}
		return nil, err
	}
	if out == nil {
		return nil, nil
	}
	return parseWingetUpgradeDetailed(out.Stdout), nil
}

// parseWingetUpgradeDetailed 解析 `winget upgrade`：名称 / ID / 版本 / 可用 / 源。
// parseWingetUpgradeDetailed 解析 `winget upgrade` 的表格。
//
// 不能按列位置取。winget 的列宽按显示宽度算，中文名或超长名会把相邻列挤到
// 只剩一个空格，真实输出里有两种畸形行：
//
//	名称 + ID + 当前版本 挤进一格：
//	  Microsoft Visual C++ v14 Redistributable (x64) - 14.51.36247 Microsoft.VCRedist.2015+.x64 14.51.36247.0   14.52.37029.0   winget
//	版本 + 可用 + 源 挤进一格：
//	  Outlook for Windows            Microsoft.Outlook            1.2026.1103.200 1.2026.1201.200 winget
//
// 两种的共同点是**右端永远是「源」列**。所以从右往左剥：源 → 可用版本 →
// 当前版本；剩下的 token 里最后一个像 ID 的就是 ID，再往前是名称。
func parseWingetUpgradeDetailed(stdout string) []OutdatedEntry {
	var out []OutdatedEntry
	seen := map[string]bool{}
	for _, raw := range strings.Split(stdout, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" || isWingetRule(line) {
			continue
		}
		tokens := strings.Fields(line)
		// 至少要凑出：名称 + ID + 版本 + 可用 + 源
		if len(tokens) < 5 {
			continue
		}
		// 表头（名称/ID/版本/可用/源）和统计行（"39 升级可用。"）都不以源列结尾，
		// 用这一点把它们挡掉，不必依赖表头行号。
		if !isWingetSource(tokens[len(tokens)-1]) {
			continue
		}
		available := tokens[len(tokens)-2]
		version := tokens[len(tokens)-3]
		rest := tokens[:len(tokens)-3]

		id := ""
		for i := len(rest) - 1; i >= 0; i-- {
			if isWingetID(rest[i]) && !wingetVersionLike.MatchString(rest[i]) {
				id = rest[i]
				rest = rest[:i]
				break
			}
		}
		if id == "" || seen[strings.ToLower(id)] {
			continue
		}
		seen[strings.ToLower(id)] = true
		out = append(out, OutdatedEntry{
			ID:        id,
			Name:      strings.Join(rest, " "),
			Version:   version,
			Available: available,
		})
	}
	return out
}

// isWingetSource 判断一个 token 是不是 winget 表格的「源」列取值。
func isWingetSource(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "winget", "msstore":
		return true
	}
	return false
}

// Upgrade 把一个已装软件升到最新版。
//
// 与安装是两条不同的命令：对已装软件再跑 install，winget 会直接判为「已安装」
// 然后跳过，看起来什么都没发生。
func (w *WingetBackend) Upgrade(ctx context.Context, id string) (*Output, error) {
	if !w.ready {
		return nil, fmt.Errorf("winget backend not initialized: call Detect() first")
	}
	return w.runWinget(ctx, "upgrade", "--id", id, "--exact", "--silent",
		"--accept-package-agreements", "--accept-source-agreements")
}

var _ OutdatedDetailProvider = (*WingetBackend)(nil)
var _ Upgrader = (*WingetBackend)(nil)
