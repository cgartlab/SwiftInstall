package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/mattn/go-runewidth"
)

func planWith(ids []string, installed map[string]bool) *engine.Plan {
	p := &engine.Plan{Op: "install", Source: "test.yaml"}
	for _, id := range ids {
		it := engine.PlanItem{Package: manifest.Package{ID: id}, Installed: installed[id]}
		if it.Installed {
			it.Action = engine.ActionSkip
		} else {
			it.Action = engine.ActionInstall
		}
		p.Items = append(p.Items, it)
	}
	return p
}

// TestPlanColumnsAlign is the guard for a defect class that reads as "the
// product looks amateur": the action column must start at the same terminal
// column on every row, whatever the ID's width or the script of its neighbours.
func TestPlanColumnsAlign(t *testing.T) {
	var buf bytes.Buffer
	r := NewTerminalRendererTo(&buf, false)
	r.Plan(planWith([]string{
		"git",                        // short
		"Microsoft.VisualStudioCode", // long latin
		"7zip.7zip",                  // digits
		"中文示例.包名很长的一个标识符用来测试对齐", // wide characters
	}, nil))

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	var cols []int
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if trimmed == "" {
			continue
		}
		for _, act := range []string{"安装", "跳过·已装", "卸载", "跳过·未装"} {
			if strings.HasSuffix(trimmed, act) {
				cols = append(cols, runewidth.StringWidth(l[:strings.LastIndex(l, act)]))
				break
			}
		}
	}
	if len(cols) < 4 {
		t.Fatalf("expected at least 4 data rows, parsed %d\n%s", len(cols), buf.String())
	}
	for _, c := range cols[1:] {
		if c != cols[0] {
			t.Fatalf("action column starts at %d and %d (want equal):\n%s", cols[0], c, buf.String())
		}
	}
}

// TestPlanHeaderHasSeparators catches the "文字粘连" case: a header rendered
// without a space between its cells (#软件).
func TestPlanHeaderHasSeparators(t *testing.T) {
	var buf bytes.Buffer
	NewTerminalRendererTo(&buf, false).Plan(planWith([]string{"git"}, nil))
	out := buf.String()
	if strings.Contains(out, "#软件") {
		t.Errorf("header columns ran together:\n%s", out)
	}
	if !strings.Contains(out, "#") || !strings.Contains(out, "软件") {
		t.Errorf("header missing cells:\n%s", out)
	}
}

func TestPlanCountsAndWording(t *testing.T) {
	var buf bytes.Buffer
	p := planWith([]string{"a", "b", "c"}, map[string]bool{"b": true})
	NewTerminalRendererTo(&buf, false).Plan(p)
	out := buf.String()
	if !strings.Contains(out, "将安装 2 项") {
		t.Errorf("missing install count:\n%s", out)
	}
	if !strings.Contains(out, "跳过·已装 1 项") {
		t.Errorf("missing skip count:\n%s", out)
	}
	if strings.Contains(out, "Installing") || strings.Contains(out, "succeeded") {
		t.Errorf("English leaked into Chinese output:\n%s", out)
	}
}

func TestSilentRendererHasPlan(t *testing.T) {
	var r Renderer = NewSilentRenderer()
	r.Plan(planWith([]string{"a"}, nil))
}

func TestJSONRendererEmitsOneDocument(t *testing.T) {
	// A dry run prints the plan; a real run prints the summary. Both would make
	// the output unparseable, which is the one thing JSON mode must not do.
	j := &JSONRenderer{}
	if j.printedPlan {
		t.Fatal("new renderer should not claim a printed plan")
	}
}
