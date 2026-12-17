package backend

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// wingetCall records one invocation captured by a fake winget runner.
type wingetCall = wingetInvocation

// scriptedWingetRunner returns a wingetRunner that records every invocation and
// lets a test decide each result by call index. It never touches the real
// winget binary, so the tests run on any OS (including the ubuntu CI job).
func scriptedWingetRunner(calls *[]wingetCall, fn func(idx int, inv wingetCall) (*Output, error)) wingetRunner {
	return func(_ context.Context, inv wingetCall) (*Output, error) {
		*calls = append(*calls, inv)
		return fn(len(*calls)-1, inv)
	}
}

// newTestWingetBackend returns a ready WingetBackend wired to a fake runner.
func newTestWingetBackend(run wingetRunner) *WingetBackend {
	w := NewWingetBackend()
	w.execPath = `C:\Users\test\AppData\Local\Microsoft\WindowsApps\winget.exe`
	w.ready = true
	w.runFn = run
	return w
}

// wingetOK is a successful (exit 0) winget result.
func wingetOK(stdout string) (*Output, error) {
	return &Output{ExitCode: 0, Stdout: stdout}, nil
}

// wingetExit is a completed-but-non-zero winget result.
func wingetExit(code int, stderr string) (*Output, error) {
	return &Output{ExitCode: code, Stderr: stderr},
		&wingetExitError{ExitCode: code, Stderr: stderr}
}

func TestWingetName(t *testing.T) {
	if got := NewWingetBackend().Name(); got != "winget" {
		t.Fatalf("Name() = %q, want %q", got, "winget")
	}
}

func TestWingetDetectSuccess(t *testing.T) {
	w := NewWingetBackend()
	w.lookPath = func(name string) (string, error) {
		if name == "winget.exe" {
			return `C:\WindowsApps\winget.exe`, nil
		}
		return "", errors.New("not found")
	}

	if err := w.Detect(); err != nil {
		t.Fatalf("Detect() error = %v, want nil", err)
	}
	if !w.ready {
		t.Fatal("ready = false, want true")
	}
	if w.execPath != `C:\WindowsApps\winget.exe` {
		t.Fatalf("execPath = %q, want C:\\WindowsApps\\winget.exe", w.execPath)
	}
}

// TestWingetDetectFallsBackToBareName covers the second LookPath("winget")
// probe used when "winget.exe" is not found.
func TestWingetDetectFallsBackToBareName(t *testing.T) {
	w := NewWingetBackend()
	w.lookPath = func(name string) (string, error) {
		if name == "winget" {
			return `/usr/local/bin/winget`, nil
		}
		return "", errors.New("not found")
	}

	if err := w.Detect(); err != nil {
		t.Fatalf("Detect() error = %v, want nil", err)
	}
	if w.execPath != `/usr/local/bin/winget` {
		t.Fatalf("execPath = %q, want /usr/local/bin/winget", w.execPath)
	}
}

func TestWingetDetectFailure(t *testing.T) {
	w := NewWingetBackend()
	w.lookPath = func(string) (string, error) { return "", errors.New("not found in PATH") }

	err := w.Detect()
	if err == nil {
		t.Fatal("Detect() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "aka.ms/getwinget") {
		t.Fatalf("Detect() error = %q, want it to mention aka.ms/getwinget", err.Error())
	}
	if w.ready {
		t.Fatal("ready = true after failed Detect(), want false")
	}
}

func TestWingetNotReady(t *testing.T) {
	w := NewWingetBackend() // ready == false
	if _, err := w.IsInstalled(context.Background(), "git"); err == nil {
		t.Fatal("IsInstalled() before Detect() = nil error, want error")
	}
	if _, err := w.Install(context.Background(), "git", InstallOptions{}); err == nil {
		t.Fatal("Install() before Detect() = nil error, want error")
	}
	if _, err := w.Uninstall(context.Background(), "git"); err == nil {
		t.Fatal("Uninstall() before Detect() = nil error, want error")
	}
}

func TestWingetIsInstalledTrue(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("名称  ID       版本\n----  -------  ------\nGit   Git.Git  2.45.0\n")
	}))

	installed, err := w.IsInstalled(context.Background(), "Git.Git")
	if err != nil {
		t.Fatalf("IsInstalled() error = %v", err)
	}
	if !installed {
		t.Fatal("IsInstalled() = false, want true")
	}
	if len(calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(calls))
	}
	if got := strings.Join(calls[0].Args, " "); got != "list --id Git.Git --exact --accept-source-agreements" {
		t.Fatalf("args = %q", got)
	}
}

// TestWingetIsInstalledExitErrorIsNotInstalled asserts the important semantic:
// a non-zero exit from `winget list` means "not installed" and must NOT be
// surfaced as an error.
func TestWingetIsInstalledExitErrorIsNotInstalled(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetExit(0x8A15002B, "No installed package found matching input criteria.")
	}))

	installed, err := w.IsInstalled(context.Background(), "Git.Git")
	if err != nil {
		t.Fatalf("IsInstalled() error = %v, want nil (not-installed is not an error)", err)
	}
	if installed {
		t.Fatal("IsInstalled() = true, want false")
	}
}

func TestWingetIsInstalledOutputWithoutID(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		// Exit 0 but the id never appears in the listing → not installed.
		return wingetOK("Name    Id      Version\n----    --      -------\n")
	}))

	installed, err := w.IsInstalled(context.Background(), "Git.Git")
	if err != nil {
		t.Fatalf("IsInstalled() error = %v", err)
	}
	if installed {
		t.Fatal("IsInstalled() = true, want false")
	}
}

func TestWingetIsInstalledGenuineError(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return nil, errors.New("fork/exec: permission denied")
	}))

	if _, err := w.IsInstalled(context.Background(), "Git.Git"); err == nil {
		t.Fatal("IsInstalled() error = nil, want genuine error surfaced")
	}
}

// IsInstalled 以前用 `strings.Contains(out.Stdout, id)` 判断，整个输出做子串
// 匹配：查 "git" 会被 "git-lfs" 那一行命中，报「已安装」。
// 这条测试以前是「记录已知缺陷」，现在改成断言缺陷已修——比对方式换成了
// 解析 winget list 的表格、按 ID 列做大小写不敏感的全等匹配。
func TestWingetIsInstalledNoSubstringFalsePositive(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		// 只有 git-lfs，没有 git。
		return wingetOK("名称     ID       版本\n------   ------   ------\nGit LFS  git-lfs  3.5.0\n")
	}))

	installed, err := w.IsInstalled(context.Background(), "git")
	if err != nil {
		t.Fatalf("IsInstalled() error = %v", err)
	}
	if installed {
		t.Fatal("IsInstalled() = true；ID 比对应当是全等匹配，不该被 git-lfs 命中")
	}
}

func TestWingetInstallArgs(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("")
	}))

	if _, err := w.Install(context.Background(), "Git.Git", InstallOptions{}); err != nil {
		t.Fatalf("Install() error = %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(calls))
	}
	want := "install --id Git.Git --exact --silent --accept-package-agreements --accept-source-agreements"
	if got := strings.Join(calls[0].Args, " "); got != want {
		t.Fatalf("args = %q, want %q", got, want)
	}
}

// TestWingetInstallProxyArg asserts that a non-empty opts.Proxy appends
// `--proxy <proxy>` to the install command line.
func TestWingetInstallProxyArg(t *testing.T) {
	const proxy = "http://127.0.0.1:7890"
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("")
	}))

	if _, err := w.Install(context.Background(), "Git.Git", InstallOptions{Proxy: proxy}); err != nil {
		t.Fatalf("Install() error = %v", err)
	}
	want := "install --id Git.Git --exact --silent --accept-package-agreements --accept-source-agreements --proxy " + proxy
	if got := strings.Join(calls[0].Args, " "); got != want {
		t.Fatalf("args = %q, want %q", got, want)
	}
}

func TestWingetUninstallArgs(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("")
	}))

	if _, err := w.Uninstall(context.Background(), "Git.Git"); err != nil {
		t.Fatalf("Uninstall() error = %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(calls))
	}
	want := "uninstall --id Git.Git --exact --silent"
	if got := strings.Join(calls[0].Args, " "); got != want {
		t.Fatalf("args = %q, want %q", got, want)
	}
}

// TestWingetRunCapturesOutput exercises run() directly: a successful invocation
// returns the captured stdout and a zero exit code.
func TestWingetRunCapturesOutput(t *testing.T) {
	const stdout = "installed Git.Git"
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK(stdout)
	}))

	out, err := w.run(context.Background(), "install", "--id", "Git.Git")
	if err != nil {
		t.Fatalf("run() error = %v, want nil", err)
	}
	if out.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, want 0", out.ExitCode)
	}
	if out.Stdout != stdout {
		t.Fatalf("Stdout = %q, want %q", out.Stdout, stdout)
	}
}

// TestWingetRunNonZeroWrapsStderrAndExitCode asserts a non-zero exit is wrapped
// into an error that carries both the exit code and the trimmed stderr.
func TestWingetRunNonZeroWrapsStderrAndExitCode(t *testing.T) {
	const stderr = "  0x8a15002b: deployment failed  \n"
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetExit(1, stderr)
	}))

	out, err := w.run(context.Background(), "install", "--id", "Git.Git")
	if err == nil {
		t.Fatal("run() error = nil, want non-nil on non-zero exit")
	}
	if out == nil {
		t.Fatal("run() Output = nil, want populated even on error")
	}
	if out.ExitCode != 1 {
		t.Fatalf("ExitCode = %d, want 1", out.ExitCode)
	}
	if !strings.Contains(err.Error(), "1") {
		t.Fatalf("error %q should mention exit code 1", err.Error())
	}
	if !strings.Contains(err.Error(), "deployment failed") {
		t.Fatalf("error %q should carry trimmed stderr", err.Error())
	}
}

// wingetTable renders a `winget list` style table the way winget does: every
// column padded to the widest cell and separated by at least two spaces, with a
// dashed rule under the header. Building fixtures this way keeps the tests about
// the parser rather than about hand-counted spaces.
func wingetTable(header []string, rows [][]string) string {
	widths := make([]int, len(header))
	measure := func(cells []string) {
		for i, c := range cells {
			if i < len(widths) && len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	measure(header)
	for _, row := range rows {
		measure(row)
	}

	var b strings.Builder
	write := func(cells []string) {
		for i, c := range cells {
			b.WriteString(c)
			if i < len(cells)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-len(c)+2))
			}
		}
		b.WriteString("\r\n")
	}
	write(header)
	for i := range widths {
		if i > 0 {
			b.WriteString("  ")
		}
		b.WriteString(strings.Repeat("-", widths[i]))
	}
	b.WriteString("\r\n")
	for _, row := range rows {
		write(row)
	}
	return b.String()
}

// assertWingetSet compares an InstalledSet against the exact expected keys,
// including the lower-case mirrors.
func assertWingetSet(t *testing.T, got, want map[string]bool) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("set has %d keys, want %d\ngot:  %v\nwant: %v", len(got), len(want), got, want)
	}
	for k := range want {
		if !got[k] {
			t.Fatalf("set missing %q\ngot: %v", k, got)
		}
	}
}

// TestWingetInstalledSetEnglishTable covers the English header
// ("Name / Id / Version / Available / Source"), a Name column containing single
// spaces, and the single-call contract.
func TestWingetInstalledSetEnglishTable(t *testing.T) {
	stdout := wingetTable(
		[]string{"Name", "Id", "Version", "Available", "Source"},
		[][]string{
			{"7-Zip 26.03 (x64 edition)", "7zip.7zip", "26.03.00.0", "26.06", "winget"},
			{"Git", "Git.Git", "2.45.1", "", "winget"},
			{"Microsoft Visual Studio Code", "Microsoft.VisualStudioCode", "1.90.0", "1.91.1", "winget"},
		},
	)

	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK(stdout)
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v", err)
	}

	assertWingetSet(t, set, map[string]bool{
		"7zip.7zip":                  true, // already lower-case: one key only
		"Git.Git":                    true,
		"git.git":                    true,
		"Microsoft.VisualStudioCode": true,
		"microsoft.visualstudiocode": true,
	})
	if !set["Microsoft.VisualStudioCode"] {
		t.Fatal("Name column with spaces must not shift the Id column")
	}

	if len(calls) != 1 {
		t.Fatalf("winget calls = %d, want exactly 1 (one bulk listing)", len(calls))
	}
	want := "list --accept-source-agreements --disable-interactivity"
	if got := strings.Join(calls[0].Args, " "); got != want {
		t.Fatalf("args = %q, want %q", got, want)
	}
}

// TestWingetInstalledSetChineseHeader covers the localized header
// ("名称 / ID / 版本 / 可用 / 源") on Chinese Windows, where the Id label is
// upper-case and the column labels are not ASCII.
func TestWingetInstalledSetChineseHeader(t *testing.T) {
	stdout := wingetTable(
		[]string{"名称", "ID", "版本", "可用", "源"},
		[][]string{
			{"7-Zip 26.03 (x64 edition)", "7zip.7zip", "26.03.00.0", "26.06", "winget"},
			{"适用于 Linux 的 Windows 子系统", "Microsoft.WSL", "2.3.11.0", "", "winget"},
			{"雨世界", "ARP\\Machine\\X64\\Steam App 312520", "Unknown", "", ""},
		},
	)

	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK(stdout)
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v", err)
	}

	assertWingetSet(t, set, map[string]bool{
		"7zip.7zip":                           true,
		"Microsoft.WSL":                       true,
		"microsoft.wsl":                       true,
		"ARP\\Machine\\X64\\Steam App 312520": true,
		"arp\\machine\\x64\\steam app 312520": true,
	})
	if len(calls) != 1 {
		t.Fatalf("winget calls = %d, want exactly 1", len(calls))
	}
}

// TestWingetInstalledSetNameWithDoubleSpaces documents a KNOWN limitation of
// parsing winget's table as text: columns are separated by two or more spaces, so
// a Name that itself contains two consecutive spaces shifts the Id column. Real
// listings do not contain such names (248 rows checked), and the alternative —
// slicing rows at byte offsets measured on the header — is worse: winget pads by
// display width, so the CJK header "名称" (4 columns, 6 bytes) offsets every row
// by two bytes. We record the behaviour here WITHOUT pretending to solve it, so a
// future fix is a conscious decision.
func TestWingetInstalledSetNameWithDoubleSpaces(t *testing.T) {
	stdout := wingetTable(
		[]string{"Name", "Id", "Version"},
		[][]string{
			{"Adobe  Premiere Pro", "Adobe.PremierePro", "23.6"},
			{"Git", "Git.Git", "2.45.1"},
		},
	)

	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK(stdout)
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v", err)
	}
	// The single-space row is parsed exactly; the double-space row is shifted by
	// one cell, so its real id is missed and the shifted fragment is recorded as a
	// junk key. Junk keys are harmless (no manifest uses "Premiere Pro" as an id),
	// but a real id is lost — that is the limitation being documented.
	if !set["Git.Git"] {
		t.Fatal("set missing Git.Git")
	}
	if set["Adobe.PremierePro"] {
		t.Fatal("double-space Name parsed correctly; the limitation is gone — update this test")
	}
	if !set["Premiere Pro"] {
		t.Fatal("expected the shifted fragment to be recorded as a junk key")
	}
}

// TestWingetInstalledSetOverflowedName covers a real winget 1.29.380 quirk: a Name
// one character too wide for its column is printed without padding, so the single
// space before the Id merges Name and Id into one cell and the Id column then holds
// the Version. The Id must be recovered from the tail of the merged cell, and the
// version must never be stored as an id.
func TestWingetInstalledSetOverflowedName(t *testing.T) {
	// Verbatim rows from `winget list` on this machine (columns are real widths).
	const stdout = "名称                                                                               ID                                                                                      版本               可用          源\r\n" +
		"----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\r\n" +
		"Microsoft Visual C++ 2008 Redistributable - x64 9.0.30729.17                       ARP\\Machine\\X64\\{8220EEFE-38CD-377E-8595-13398D740ACE}                                  9.0.30729                        \r\n" +
		"Microsoft Visual C++ 2008 Redistributable - x64 9.0.30729.6161 Microsoft.VCRedist.2008.x64                                                             9.0.30729.6161                   winget\r\n"

	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK(stdout)
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v", err)
	}

	if !set["Microsoft.VCRedist.2008.x64"] {
		t.Fatal("overflowed row: Id was not recovered from the merged Name+Id cell")
	}
	if !set["ARP\\Machine\\X64\\{8220EEFE-38CD-377E-8595-13398D740ACE}"] {
		t.Fatal("normal ARP row was not parsed")
	}
	for _, junk := range []string{"9.0.30729.6161", "9.0.30729", "winget", "ID"} {
		if set[junk] {
			t.Fatalf("set contains non-id %q", junk)
		}
	}
}

// TestWingetInstalledSetHeaderOnly covers a listing that parses to zero rows: the
// header and its rule alone must yield an empty set, not a bogus entry.
func TestWingetInstalledSetHeaderOnly(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK(wingetTable([]string{"Name", "Id", "Version"}, nil))
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v, want nil for an empty listing", err)
	}
	if len(set) != 0 {
		t.Fatalf("set = %v, want empty", set)
	}
}

// TestWingetInstalledSetEmptyOutput covers an exit-0 run that printed nothing.
func TestWingetInstalledSetEmptyOutput(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("")
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v, want nil", err)
	}
	if len(set) != 0 {
		t.Fatalf("set = %v, want empty", set)
	}
}

// TestWingetInstalledSetNoPackageMessage covers the exit-0 variant of winget's
// "nothing installed" message: it is prose, not a table row.
func TestWingetInstalledSetNoPackageMessage(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetOK("No installed package found matching input criteria.\r\n")
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v, want nil", err)
	}
	if len(set) != 0 {
		t.Fatalf("set = %v, want empty", set)
	}
}

// TestWingetInstalledSetNonZeroEnglishNoMatch: a non-zero exit whose stderr is
// winget's English "no installed package found" means an empty machine, not a
// failure.
func TestWingetInstalledSetNonZeroEnglishNoMatch(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetExit(0x8A15002B, "No installed package found matching input criteria.")
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v, want nil (no packages is not a failure)", err)
	}
	if len(set) != 0 {
		t.Fatalf("set = %v, want empty", set)
	}
}

// TestWingetInstalledSetNonZeroLocalizedNoMatch covers Chinese Windows, where the
// message is localized and only the exit code identifies the empty result.
func TestWingetInstalledSetNonZeroLocalizedNoMatch(t *testing.T) {
	const msg = "找不到与输入条件匹配的已安装程序包。\r\n"
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return &Output{ExitCode: 0x8A150014, Stdout: msg},
			&wingetExitError{ExitCode: 0x8A150014}
	}))

	set, err := w.InstalledSet(context.Background())
	if err != nil {
		t.Fatalf("InstalledSet() error = %v, want nil for the localized empty result", err)
	}
	if len(set) != 0 {
		t.Fatalf("set = %v, want empty", set)
	}
}

// TestWingetInstalledSetGenuineFailure: any other non-zero exit is a real failure
// and must be surfaced so callers can fall back to per-package probing.
func TestWingetInstalledSetGenuineFailure(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return wingetExit(0x8A150001, "0x8a150001: Unable to open the source; try again.")
	}))

	if _, err := w.InstalledSet(context.Background()); err == nil {
		t.Fatal("InstalledSet() error = nil, want the genuine failure surfaced")
	}
}

// TestWingetInstalledSetSpawnFailure covers winget failing to start at all.
func TestWingetInstalledSetSpawnFailure(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(int, wingetCall) (*Output, error) {
		return nil, errors.New("fork/exec: permission denied")
	}))

	if _, err := w.InstalledSet(context.Background()); err == nil {
		t.Fatal("InstalledSet() error = nil, want a spawn failure surfaced")
	}
}

// TestWingetInstalledSetNotReady mirrors TestWingetNotReady for the bulk path.
func TestWingetInstalledSetNotReady(t *testing.T) {
	if _, err := NewWingetBackend().InstalledSet(context.Background()); err == nil {
		t.Fatal("InstalledSet() before Detect() = nil error, want error")
	}
}

// TestWingetInstalledSetSatisfiesInterface pins the optional capability that
// internal/cli/status.go type-asserts, so the fast path cannot silently vanish.
func TestWingetInstalledSetSatisfiesInterface(t *testing.T) {
	var be Backend = NewWingetBackend()
	if _, ok := be.(InstalledSetProvider); !ok {
		t.Fatal("*WingetBackend does not implement backend.InstalledSetProvider")
	}
}

// 清单里的写法常和 winget 自己记的不一样：清单 Filosottile.Mkcert、winget 记
// FiloSottile.mkcert。--exact 是大小写敏感的，于是卸载报「找不到与输入条件
// 匹配的已安装程序包」——用户看到「明明装着却说没装」。
// 实测（一台机器）5 个包里 5 个都对不上大小写。
func TestUninstallRetriesWithCanonicalCasing(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(_ int, inv wingetCall) (*Output, error) {
		joined := strings.Join(inv.Args, " ")
		switch {
		case strings.HasPrefix(joined, "uninstall") && strings.Contains(joined, "Filosottile.Mkcert"):
			return wingetExit(0x8A150014, "找不到与输入条件匹配的已安装程序包。")
		case strings.HasPrefix(joined, "list"):
			return wingetOK("名称            ID                     版本\n" +
				"--------------  ---------------------  ------\n" +
				"mkcert          FiloSottile.mkcert     1.4.4\n")
		case strings.HasPrefix(joined, "uninstall") && strings.Contains(joined, "FiloSottile.mkcert"):
			return wingetOK("已成功卸载")
		}
		return wingetOK("")
	}))

	if _, err := w.Uninstall(context.Background(), "Filosottile.Mkcert"); err != nil {
		t.Fatalf("大小写不同也应当卸载成功，实际: %v", err)
	}
	if len(calls) != 3 {
		t.Fatalf("winget 调用次数 = %d，want 3（uninstall → list → uninstall 重试）", len(calls))
	}
}

// 重试也失败时必须把原错误抛回去，不能假装成功。
func TestUninstallRetryStillFailing(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(_ int, inv wingetCall) (*Output, error) {
		joined := strings.Join(inv.Args, " ")
		if strings.HasPrefix(joined, "list") {
			return wingetOK("名称  ID  版本\n----\nother  Other.Pkg  1.0\n")
		}
		return wingetExit(0x8A150014, "找不到与输入条件匹配的已安装程序包。")
	}))
	if _, err := w.Uninstall(context.Background(), "Filosottile.Mkcert"); err == nil {
		t.Fatal("找不到可用的真实写法时应当报错")
	}
}

// 大小写完全一致时不能多跑一次 winget list（正常路径不该变慢）。
func TestUninstallNoRetryWhenCasingMatches(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(_ int, _ wingetCall) (*Output, error) {
		return wingetOK("已成功卸载")
	}))
	if _, err := w.Uninstall(context.Background(), "Git.Git"); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("成功时只该调用 1 次，实际 %d", len(calls))
	}
}

// 安装与卸载是同一个根因：winget 的 --exact 大小写敏感，清单写法常和源目录
// 不一致。清单 Filosottile.Mkcert、源目录 FiloSottile.mkcert —— 用清单写法
// 安装会报「找不到与输入条件匹配的包」。
func TestInstallRetriesWithCanonicalCasing(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(_ int, inv wingetCall) (*Output, error) {
		joined := strings.Join(inv.Args, " ")
		switch {
		case strings.HasPrefix(joined, "install") && strings.Contains(joined, "Filosottile.Mkcert"):
			return wingetExit(0x8A150014, "找不到与输入条件匹配的包。")
		case strings.HasPrefix(joined, "search"):
			return wingetOK("名称    ID                 版本   源\n" +
				"------  -----------------  ------  ------\n" +
				"mkcert  FiloSottile.mkcert  1.4.4   winget\n")
		case strings.HasPrefix(joined, "install") && strings.Contains(joined, "FiloSottile.mkcert"):
			return wingetOK("已成功安装")
		}
		return wingetOK("")
	}))

	if _, err := w.Install(context.Background(), "Filosottile.Mkcert", InstallOptions{}); err != nil {
		t.Fatalf("大小写不同也应当安装成功，实际: %v", err)
	}
	if len(calls) != 3 {
		t.Fatalf("winget 调用次数 = %d，want 3（install → search → install 重试）", len(calls))
	}
}

// 正常安装不能多跑一次 search。
func TestInstallNoRetryWhenCasingMatches(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(_ int, _ wingetCall) (*Output, error) {
		return wingetOK("已成功安装")
	}))
	if _, err := w.Install(context.Background(), "Git.Git", InstallOptions{}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("成功时只该调用 1 次，实际 %d", len(calls))
	}
}

// 重试也失败时把错误抛回去，不能假装装上了。
func TestInstallRetryStillFailing(t *testing.T) {
	var calls []wingetCall
	w := newTestWingetBackend(scriptedWingetRunner(&calls, func(_ int, inv wingetCall) (*Output, error) {
		if strings.HasPrefix(strings.Join(inv.Args, " "), "search") {
			return wingetOK("名称  ID  版本\n----\nother  Other.Pkg  1.0\n")
		}
		return wingetExit(0x8A150014, "找不到与输入条件匹配的包。")
	}))
	if _, err := w.Install(context.Background(), "Filosottile.Mkcert", InstallOptions{}); err == nil {
		t.Fatal("找不到可用的真实写法时应当报错")
	}
}

// IsInstalled 以前有两处大小写敏感：`list --id X --exact` 的查询，以及
// `strings.Contains(out.Stdout, id)` 的输出比对。清单写 Filosottile.Mkcert、
// winget 记 FiloSottile.mkcert 时，它会说「未安装」——而 sis status 用的是
// 大小写不敏感的批量清单，说「已安装」。同一个功能两个答案。
func TestIsInstalledCaseInsensitive(t *testing.T) {
	table := []struct {
		name    string
		id      string
		exactOK bool
		listOut string
		canon   string
		want    bool
	}{
		{"完全一致", "Git.Git", true, "名称  ID\n----\nGit  Git.Git\n", "", true},
		{"输出大小写不同", "Git.Git", true, "名称  ID\n----\ngit  GIT.GIT\n", "", true},
		{"查询大小写不同但能查回来", "Filosottile.Mkcert", false, "", "FiloSottile.mkcert", true},
		{"确实没装", "No.SuchPkg", false, "", "", false},
	}
	for _, tc := range table {
		t.Run(tc.name, func(t *testing.T) {
			var calls []wingetCall
			w := newTestWingetBackend(scriptedWingetRunner(&calls, func(_ int, inv wingetCall) (*Output, error) {
				joined := strings.Join(inv.Args, " ")
				if strings.HasPrefix(joined, "list") {
					if tc.exactOK && strings.Contains(joined, tc.id) {
						return wingetOK(tc.listOut)
					}
					if !tc.exactOK && strings.Contains(joined, "--exact") {
						return wingetExit(0x8A150014, "找不到与输入条件匹配的已安装程序包。")
					}
					// 完整 winget list（canonicalInstalledID 用）
					if tc.canon != "" {
						return wingetOK("名称  ID  版本\n----\napp  " + tc.canon + "  1.0\n")
					}
					return wingetOK("名称  ID  版本\n----\nother  Other.Pkg  1.0\n")
				}
				return wingetOK("")
			}))
			got, err := w.IsInstalled(context.Background(), tc.id)
			if err != nil {
				t.Fatalf("IsInstalled: %v", err)
			}
			if got != tc.want {
				t.Errorf("IsInstalled(%q) = %v，want %v", tc.id, got, tc.want)
			}
		})
	}
}
