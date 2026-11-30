package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

func TestSummaryShowsFourCategories(t *testing.T) {
	var buf bytes.Buffer
	r := NewTerminalRendererTo(&buf, false)
	r.Summary(&engine.Summary{
		Total:       6,
		Succeeded:   3,
		Skipped:     1,
		NeedsReboot: 1,
		Failed:      1,
		Duration:    2 * time.Second,
		Results: []engine.Result{
			{Package: manifest.Package{ID: "Git.Git"}, Status: engine.StatusSuccess},
			{Package: manifest.Package{ID: "Valve.Steam"}, Status: engine.StatusNeedsReboot,
				Error: "安装已完成，需要重启才能生效（退出码 3010）"},
			{Package: manifest.Package{ID: "OBS.OBSStudio"}, Status: engine.StatusFailed,
				Error: "程序正在运行，请先退出该程序再重试（退出码 -1978334975）"},
		},
	})
	out := buf.String()

	for _, want := range []string{"成功 3", "跳过 1", "需重启 1", "失败 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("summary missing %q:\n%s", want, out)
		}
	}
	// The restart case is listed apart from failures, with its reason.
	if !strings.Contains(out, "需要重启才能生效") {
		t.Errorf("no restart section:\n%s", out)
	}
	if !strings.Contains(out, "Valve.Steam") {
		t.Errorf("restart section does not name the package:\n%s", out)
	}
	if !strings.Contains(out, "不需要重装") {
		t.Errorf("restart section should tell the user not to reinstall:\n%s", out)
	}
	// The failure keeps its actionable message.
	if !strings.Contains(out, "程序正在运行") {
		t.Errorf("failure reason lost:\n%s", out)
	}
	if strings.Contains(out, "succeeded") || strings.Contains(out, "Failed packages") {
		t.Errorf("English leaked into Chinese output:\n%s", out)
	}
}

func TestSummaryOmitsEmptyCategories(t *testing.T) {
	var buf bytes.Buffer
	NewTerminalRendererTo(&buf, false).Summary(&engine.Summary{Total: 2, Succeeded: 2})
	out := buf.String()
	if strings.Contains(out, "失败") || strings.Contains(out, "需重启") {
		t.Errorf("zero categories should not be printed:\n%s", out)
	}
	if !strings.Contains(out, "成功 2") {
		t.Errorf("success count missing:\n%s", out)
	}
}
