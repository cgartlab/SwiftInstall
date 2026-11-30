package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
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
}

// NewTerminalRenderer creates a renderer with optional color support.
func NewTerminalRenderer(color bool) *TerminalRenderer {
	return &TerminalRenderer{color: color, w: os.Stderr}
}

// NewTerminalRendererTo renders into w, for tests and for capturing output.
func NewTerminalRendererTo(w io.Writer, color bool) *TerminalRenderer {
	return &TerminalRenderer{color: color, w: w}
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

	fmt.Fprintf(t.w, "\n  %s%s%s计划 · %s%s\n", t.style(colorBold), verb, t.style(colorReset), p.Source, "")
	fmt.Fprintf(t.w, "  %s────────────────────────────────────────────────────────%s\n", t.style(colorDim), t.style(colorReset))

	todo, skipped := p.ToDo(), p.Skipped()
	line := fmt.Sprintf("   将%s %s%d%s 项", verb, t.style(colorBold), todo, t.style(colorReset))
	if skipped > 0 {
		line += fmt.Sprintf("    %s%s %d 项%s", t.style(colorDim), skipLabel, skipped, t.style(colorReset))
	}
	line += fmt.Sprintf("    %s共 %d 项%s", t.style(colorDim), p.Total(), t.style(colorReset))
	fmt.Fprintln(t.w, line)
	fmt.Fprintln(t.w)

	// Column widths come from the actual content, so the table lines up whether
	// the IDs are short (`git`) or long (`Microsoft.VisualStudioCode`), and
	// whether the text is Chinese (double width) or not.
	idxW := len(fmt.Sprint(p.Total()))
	nameW := 4
	for _, it := range p.Items {
		if w := runewidth.StringWidth(it.Package.ID); w > nameW {
			nameW = w
		}
	}
	if nameW > 46 {
		nameW = 46
	}

	fmt.Fprintf(t.w, "   %s  %s  %s%s\n",
		pad("#", idxW), padRight("软件", nameW), "动作", t.style(colorReset))
	for i, it := range p.Items {
		if i == maxPlanRows {
			fmt.Fprintf(t.w, "     %s…其余 %d 项略（用 --format json 查看完整清单）%s\n",
				t.style(colorDim), p.Total()-maxPlanRows, t.style(colorReset))
			break
		}
		action, color := it.Action.Label(), colorGreen
		switch it.Action {
		case engine.ActionSkip, engine.ActionAbsent:
			color = colorDim
		}
		name := it.Package.ID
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
		fmt.Fprintln(t.w, line)
	}
	fmt.Fprintln(t.w)
}

func (t *TerminalRenderer) Header(total int, source string, action string) {
	fmt.Fprintf(t.w, "  %s%s%s\n\n", t.style(colorBold), action, t.style(colorReset))
}

func (t *TerminalRenderer) Progress(index int, total int, pkg manifest.Package, result engine.Result) {
	counter := fmt.Sprintf("%d/%d", index+1, total)
	icon, color := t.statusIcon(result.Status)

	line := fmt.Sprintf("  %s%s%s %s%s%s  %s",
		t.style(colorDim), pad(counter, 7), t.style(colorReset),
		t.style(color), icon, t.style(colorReset), pkg.ID)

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
	fmt.Fprintln(t.w, line)
}

func (t *TerminalRenderer) Summary(summary *engine.Summary) {
	if summary == nil {
		return
	}
	fmt.Fprintf(t.w, "\n  %s────────────────────────────────────────────────────────%s\n",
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
	fmt.Fprintf(t.w, "   %s  %s用时 %s%s\n",
		strings.Join(parts, " · "), t.style(colorDim), formatDuration(summary.Duration), t.style(colorReset))

	if summary.NeedsReboot > 0 {
		fmt.Fprintf(t.w, "\n   %s需要重启才能生效%s\n", t.style(colorCyan), t.style(colorReset))
		for _, r := range summary.Results {
			if r.Status != engine.StatusNeedsReboot {
				continue
			}
			fmt.Fprintf(t.w, "     %s↻%s %s  %s\n", t.style(colorCyan), t.style(colorReset),
				r.Package.ID, t.style(colorDim)+firstLineOf(r.Error)+t.style(colorReset))
		}
		fmt.Fprintf(t.w, "   %s重启电脑后即完成，不需要重装。%s\n", t.style(colorDim), t.style(colorReset))
	}

	if summary.Failed > 0 {
		fmt.Fprintf(t.w, "\n   %s失败明细%s\n", t.style(colorRed), t.style(colorReset))
		for _, r := range summary.Results {
			if r.Status != engine.StatusFailed {
				continue
			}
			errMsg := strings.Split(r.Error, "\n")[0]
			if runewidth.StringWidth(errMsg) > 80 {
				errMsg = runewidth.Truncate(errMsg, 77, "…")
			}
			fmt.Fprintf(t.w, "     %s✗%s %s — %s\n",
				t.style(colorRed), t.style(colorReset), r.Package.ID, errMsg)
		}
		fmt.Fprintf(t.w, "\n   %s用 `sis logs` 查看完整日志。%s\n", t.style(colorDim), t.style(colorReset))
	}
	fmt.Fprintln(t.w)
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
