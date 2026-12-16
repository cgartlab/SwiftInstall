package ui

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/cgartlab/SwiftInstall/internal/pkgmeta"
	"github.com/mattn/go-runewidth"
)

// Color codes for terminal output
const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorCyan   = "\033[36m"
	colorDim    = "\033[2m"
	colorBold   = "\033[1m"
)

// maxPlanRows caps how many packages the plan spells out: past this the list is
// noise, and the counts above it already say what is happening.
const maxPlanRows = 50

// TerminalRenderer outputs human-readable progress to stderr, in the product's
// own voice: Chinese, plain words, aligned columns.
type TerminalRenderer struct {
	color bool
	// w is where lines go. os.Stderr in practice; a buffer in tests, so the
	// layout can be asserted without a terminal.
	w io.Writer
	// mu serialises writes: activity lines arrive from the goroutine reading the
	// package manager's output while results come from the main loop, and an
	// unlocked write would splice one into the middle of the other.
	mu sync.Mutex
	// activity throttles the per-package "what is it doing" line, so a long
	// download cannot flood the terminal with redraws.
	activity map[string]activityState
}

type activityState struct {
	at   time.Time
	text string
}

// activityInterval is the minimum gap between two activity lines for the same
// package: often enough to see movement, rare enough to read.
const activityInterval = 900 * time.Millisecond

// NewTerminalRenderer creates a renderer with optional color support.
func NewTerminalRenderer(color bool) *TerminalRenderer {
	return NewTerminalRendererTo(os.Stderr, color)
}

// NewTerminalRendererTo renders into w, for tests and for capturing output.
func NewTerminalRendererTo(w io.Writer, color bool) *TerminalRenderer {
	return &TerminalRenderer{color: color, w: w, activity: map[string]activityState{}}
}

// printf writes one formatted line atomically with respect to other writers.
func (t *TerminalRenderer) printf(format string, args ...any) {
	t.mu.Lock()
	defer t.mu.Unlock()
	fmt.Fprintf(t.w, format, args...)
}

// println writes one line atomically with respect to other writers.
func (t *TerminalRenderer) println(args ...any) {
	t.mu.Lock()
	defer t.mu.Unlock()
	fmt.Fprintln(t.w, args...)
}

// Activity reports what a package is doing right now, from the package manager's
// own output. Lines are filtered (only ones that look like progress or a phase)
// and throttled per package, so the terminal shows movement without becoming a
// log dump.
func (t *TerminalRenderer) Activity(pkg manifest.Package, line string) {
	line = strings.TrimSpace(line)
	if line == "" || !activityWorthShowing(line) {
		return
	}
	t.mu.Lock()
	prev, seen := t.activity[pkg.ID]
	if seen && time.Since(prev.at) < activityInterval && prev.text == line {
		t.mu.Unlock()
		return
	}
	t.activity[pkg.ID] = activityState{at: time.Now(), text: line}
	t.mu.Unlock()

	if runewidth.StringWidth(line) > 68 {
		line = runewidth.Truncate(line, 65, "…")
	}
	t.printf("            %s↳ %s%s\n", t.style(colorDim), line, t.style(colorReset))
}

// Patterns that mean a line carries progress rather than chatter. A bare
// substring test is not enough: "installer chatter" contains "install" but says
// nothing about progress.
var (
	activityPercent = regexp.MustCompile(`\d+\s*%`)
	activitySize    = regexp.MustCompile(`(?i)\d+(?:[.,]\d+)?\s*(?:[kmg]i?b|b)\b`)
	// Phase words, matched as words so "installer" does not qualify while
	// "Installing..." does.
	activityPhase = regexp.MustCompile(`(?i)\b(downloading|installing|extracting|verifying|fetching|unpacking|resolving|starting|progress)\b`)
	activityCJK   = regexp.MustCompile(`下载|安装中|正在安装|解压|校验|获取|进度`)
)

// activityWorthShowing keeps the terminal to lines that say something: a
// percentage, a size, or a named phase. Anything else is noise from the
// installer's own console output.
func activityWorthShowing(line string) bool {
	return activityPercent.MatchString(line) ||
		activitySize.MatchString(line) ||
		activityPhase.MatchString(line) ||
		activityCJK.MatchString(line)
}

// Plan prints what the run will do, before it does it.
func (t *TerminalRenderer) Plan(p *engine.Plan) {
	if p == nil || p.Total() == 0 {
		return
	}
	verb, skipLabel := "安装", "跳过·已装"
	if p.Op == "uninstall" {
		verb, skipLabel = "卸载", "跳过·未装"
	}

	t.printf("\n  %s%s%s计划 · %s%s\n", t.style(colorBold), verb, t.style(colorReset), p.Source, "")
	t.printf("  %s────────────────────────────────────────────────────────%s\n", t.style(colorDim), t.style(colorReset))

	todo, skipped := p.ToDo(), p.Skipped()
	line := fmt.Sprintf("   将%s %s%d%s 项", verb, t.style(colorBold), todo, t.style(colorReset))
	if skipped > 0 {
		line += fmt.Sprintf("    %s%s %d 项%s", t.style(colorDim), skipLabel, skipped, t.style(colorReset))
	}
	line += fmt.Sprintf("    %s共 %d 项%s", t.style(colorDim), p.Total(), t.style(colorReset))
	t.println(line)
	t.println()

	// Column widths come from the actual content, so the table lines up whether
	// the IDs are short (`git`) or long (`Microsoft.VisualStudioCode`), and
	// whether the text is Chinese (double width) or not.
	idxW := len(fmt.Sprint(p.Total()))
	nameW := 4
	for _, it := range p.Items {
		if w := runewidth.StringWidth(displayName(it.Package)); w > nameW {
			nameW = w
		}
	}
	if nameW > 46 {
		nameW = 46
	}

	t.printf("   %s  %s  %s%s\n",
		pad("#", idxW), padRight("软件", nameW), "动作", t.style(colorReset))
	for i, it := range p.Items {
		if i == maxPlanRows {
			t.printf("     %s…其余 %d 项略（用 --format json 查看完整清单）%s\n",
				t.style(colorDim), p.Total()-maxPlanRows, t.style(colorReset))
			break
		}
		action, color := it.Label(), colorGreen
		switch it.Action {
		case engine.ActionSkip, engine.ActionAbsent:
			color = colorDim
		}
		name := displayName(it.Package)
		if runewidth.StringWidth(name) > nameW {
			name = runewidth.Truncate(name, nameW-1, "…")
		}
		line := fmt.Sprintf("   %s  %s  %s%s%s",
			pad(fmt.Sprint(i+1), idxW),
			padRight(name, nameW),
			t.style(color), action, t.style(colorReset))
		if it.Package.Optional {
			line += t.style(colorDim) + "  （可选）" + t.style(colorReset)
		}
		t.println(line)
	}
	t.println()
}

func (t *TerminalRenderer) Header(total int, source string, action string) {
	t.printf("  %s%s%s\n\n", t.style(colorBold), action, t.style(colorReset))
}

func (t *TerminalRenderer) Progress(index int, total int, pkg manifest.Package, result engine.Result) {
	counter := fmt.Sprintf("%d/%d", index+1, total)
	icon, color := t.statusIcon(result.Status)

	line := fmt.Sprintf("  %s%s%s %s%s%s  %s",
		t.style(colorDim), pad(counter, 7), t.style(colorReset),
		t.style(color), icon, t.style(colorReset), displayName(pkg))

	if pkg.Category != "" {
		line += t.style(colorDim) + "  " + pkg.Category + t.style(colorReset)
	}
	if result.Error != "" {
		errMsg := strings.Split(result.Error, "\n")[0]
		if runewidth.StringWidth(errMsg) > 60 {
			errMsg = runewidth.Truncate(errMsg, 57, "…")
		}
		line += t.style(colorDim) + " — " + errMsg + t.style(colorReset)
	}
	t.println(line)
}

func (t *TerminalRenderer) Summary(summary *engine.Summary) {
	if summary == nil {
		return
	}
	t.printf("\n  %s────────────────────────────────────────────────────────%s\n",
		t.style(colorDim), t.style(colorReset))

	parts := []string{fmt.Sprintf("共 %d 项", summary.Total)}
	if summary.Succeeded > 0 {
		parts = append(parts, fmt.Sprintf("%s成功 %d%s", t.style(colorGreen), summary.Succeeded, t.style(colorReset)))
	}
	if summary.Skipped > 0 {
		parts = append(parts, fmt.Sprintf("%s跳过 %d%s", t.style(colorYellow), summary.Skipped, t.style(colorReset)))
	}
	if summary.NeedsReboot > 0 {
		parts = append(parts, fmt.Sprintf("%s需重启 %d%s", t.style(colorCyan), summary.NeedsReboot, t.style(colorReset)))
	}
	if summary.Failed > 0 {
		parts = append(parts, fmt.Sprintf("%s%s失败 %d%s", t.style(colorRed), t.style(colorBold), summary.Failed, t.style(colorReset)))
	}
	t.printf("   %s  %s用时 %s%s\n",
		strings.Join(parts, " · "), t.style(colorDim), formatDuration(summary.Duration), t.style(colorReset))

	if summary.NeedsReboot > 0 {
		t.printf("\n   %s需要重启才能生效%s\n", t.style(colorCyan), t.style(colorReset))
		for _, r := range summary.Results {
			if r.Status != engine.StatusNeedsReboot {
				continue
			}
			t.printf("     %s↻%s %s  %s\n", t.style(colorCyan), t.style(colorReset),
				nameWithID(r.Package), t.style(colorDim)+firstLineOf(r.Error)+t.style(colorReset))
		}
		t.printf("   %s重启电脑后即完成，不需要重装。%s\n", t.style(colorDim), t.style(colorReset))
	}

	if summary.Failed > 0 {
		t.printf("\n   %s失败明细%s\n", t.style(colorRed), t.style(colorReset))
		for _, r := range summary.Results {
			if r.Status != engine.StatusFailed {
				continue
			}
			errMsg := strings.Split(r.Error, "\n")[0]
			if runewidth.StringWidth(errMsg) > 80 {
				errMsg = runewidth.Truncate(errMsg, 77, "…")
			}
			t.printf("     %s✗%s %s — %s\n",
				t.style(colorRed), t.style(colorReset), nameWithID(r.Package), errMsg)
		}
		t.printf("\n   %s用 `sis logs` 查看完整日志。%s\n", t.style(colorDim), t.style(colorReset))
	}
	t.println()
}

// firstLineOf keeps a backend's message to one line so a list stays a list.
func firstLineOf(s string) string {
	line := strings.TrimSpace(strings.Split(s, "\n")[0])
	if runewidth.StringWidth(line) > 70 {
		line = runewidth.Truncate(line, 67, "…")
	}
	return line
}

// statusIcon returns the icon and color for a given status.
func (t *TerminalRenderer) statusIcon(status engine.Status) (string, string) {
	switch status {
	case engine.StatusSuccess:
		return "✓", colorGreen
	case engine.StatusSkipped:
		return "○", colorYellow
	case engine.StatusOptionalFailed:
		return "⚠", colorYellow
	case engine.StatusNeedsReboot:
		return "↻", colorCyan
	case engine.StatusFailed:
		return "✗", colorRed
	default:
		return "?", colorReset
	}
}

// style returns the ANSI escape code if color is enabled, empty string otherwise.
func (t *TerminalRenderer) style(code string) string {
	if t.color {
		return code
	}
	return ""
}

// pad right-aligns s in a field of w terminal columns.
func pad(s string, w int) string {
	gap := w - runewidth.StringWidth(s)
	if gap <= 0 {
		return s
	}
	return strings.Repeat(" ", gap) + s
}

// padRight left-aligns s in a field of w terminal columns, so Chinese text and
// Latin IDs share one right edge.
func padRight(s string, w int) string {
	gap := w - runewidth.StringWidth(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat(" ", gap)
}

// formatDuration formats a duration in a human-friendly way.
func formatDuration(d time.Duration) string {
	secs := d.Seconds()
	if secs < 1 {
		return "<1 秒"
	}
	if secs < 60 {
		return fmt.Sprintf("%.1f 秒", secs)
	}
	mins := int(secs) / 60
	remainSecs := int(secs) % 60
	return fmt.Sprintf("%d 分 %d 秒", mins, remainSecs)
}

// displayName 决定渲染什么名字：清单里用户写的 name 优先，其次内置中文表
// （pkgmeta），最后退回包 ID。
//
// 与 CLI 的 displayName 是同一套优先级。以前这里直接打 ID：进度行里是
// 9pktq5699m62、Gyan.FFmpeg，而窗口里显示的是「iCloud」「FFmpeg」——
// 同一个清单在三个地方三种样子。
func displayName(pkg manifest.Package) string {
	if n := strings.TrimSpace(pkg.Name); n != "" {
		return n
	}
	if n := pkgmeta.Display(pkg.ID); n != "" {
		return n
	}
	return pkg.ID
}

// nameWithID 给「失败 / 需重启」这类需要排查的条目用：名字在前，ID 跟在括号里。
//
// 进度行只显示名字（那时用户只是在看进度）；但出错时要能拿 ID 去手动重试，
// 所以把 ID 留在同一行。
func nameWithID(pkg manifest.Package) string {
	n := displayName(pkg)
	if n == pkg.ID || n == "" {
		return pkg.ID
	}
	return n + " (" + pkg.ID + ")"
}
