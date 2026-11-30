package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

func TestActivityShowsProgressAndSkipsNoise(t *testing.T) {
	var buf bytes.Buffer
	r := NewTerminalRendererTo(&buf, false)
	pkg := manifest.Package{ID: "Valve.Steam"}

	r.Activity(pkg, "Downloading 47% of 210 MB")
	out := buf.String()
	if !strings.Contains(out, "↳") || !strings.Contains(out, "Downloading 47%") {
		t.Errorf("progress line not shown:\n%s", out)
	}

	buf.Reset()
	r.Activity(pkg, "some installer chatter with no signal")
	if buf.Len() != 0 {
		t.Errorf("noise should be filtered:\n%s", buf.String())
	}
}

func TestActivityThrottlesRepeats(t *testing.T) {
	var buf bytes.Buffer
	r := NewTerminalRendererTo(&buf, false)
	pkg := manifest.Package{ID: "Git.Git"}

	r.Activity(pkg, "下载 10%")
	r.Activity(pkg, "下载 10%") // identical and immediate: suppressed
	if n := strings.Count(buf.String(), "↳"); n != 1 {
		t.Errorf("identical repeat shown %d times, want 1:\n%s", n, buf.String())
	}

	// A different line still gets through, since it carries new information.
	r.Activity(pkg, "安装中")
	if n := strings.Count(buf.String(), "↳"); n != 2 {
		t.Errorf("new information suppressed (%d lines):\n%s", n, buf.String())
	}
}

func TestActivityTruncatesLongLines(t *testing.T) {
	var buf bytes.Buffer
	r := NewTerminalRendererTo(&buf, false)
	r.Activity(manifest.Package{ID: "x"}, strings.Repeat("very long progress text 42% ", 10))
	for _, line := range strings.Split(buf.String(), "\n") {
		if w := len([]rune(line)); w > 90 {
			t.Errorf("activity line not truncated (%d runes): %q", w, line)
		}
	}
}
