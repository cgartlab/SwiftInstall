package backend

import (
	"errors"
	"strings"
	"testing"
)

func TestWrapExitClassifiesRebootAsSuccess(t *testing.T) {
	// Every code that means "restart", including the unsigned form Go can hand
	// back for a 32-bit Windows status.
	for _, code := range []int{
		3010,        // MSI ERROR_SUCCESS_REBOOT_REQUIRED
		1641,        // MSI ERROR_SUCCESS_REBOOT_INITIATED
		-1978334967, // 0x8A150109 winget: restart to finish
		-1978334965, // 0x8A15010B winget: restart initiated
		2316632329,  // 0x8A150109 as an unsigned int
	} {
		err := wrapExit(code, "")
		if !IsRebootRequired(err) {
			t.Errorf("code %d: want reboot-required, got %v", code, err)
		}
	}
}

func TestWrapExitKeepsRealFailures(t *testing.T) {
	// "Restart first, then install" is a failure with a next step, not a success.
	for _, code := range []int{
		-1978334966, // 0x8A15010A restart required for install
		350,         // pending reboot, nothing attempted
		-1978334975, // 0x8A150101 package in use
		1603,        // a generic installer failure
	} {
		err := wrapExit(code, "")
		if err == nil {
			t.Fatalf("code %d: want an error", code)
		}
		if IsRebootRequired(err) {
			t.Errorf("code %d: must not be reported as success-with-restart (%v)", code, err)
		}
	}
}

func TestExplainCodeGivesActionableText(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{-1978334975, "程序正在运行"},
		{-1978334973, "被占用"},
		{-1978334969, "联网"},
		{-1978334966, "先重启"},
		{3010, "需要重启"},
	}
	for _, c := range cases {
		got := explainCode(c.code, "")
		if !strings.Contains(got, c.want) {
			t.Errorf("explainCode(%d) = %q, want it to mention %q", c.code, got, c.want)
		}
	}
}

func TestExplainCodeFallsBackToBackendOutput(t *testing.T) {
	got := explainCode(999999, "  something went wrong\nsecond line")
	if got != "something went wrong" {
		t.Errorf("explainCode fallback = %q", got)
	}
	// A very long line is trimmed so it cannot swallow a summary.
	long := strings.Repeat("x", 400)
	if n := len([]rune(explainCode(999999, long))); n > 170 {
		t.Errorf("fallback not trimmed: %d chars", n)
	}
}

func TestNormalizeCode(t *testing.T) {
	if got := normalizeCode(2316632329); got != -1978334967 {
		t.Errorf("normalizeCode = %d", got)
	}
	if got := normalizeCode(3010); got != 3010 {
		t.Errorf("normalizeCode changed a small code: %d", got)
	}
}

func TestRebootErrorMessageMentionsRestart(t *testing.T) {
	err := error(&RebootRequiredError{Code: 3010})
	if !strings.Contains(err.Error(), "重启") {
		t.Errorf("message should say restart: %q", err.Error())
	}
	if errors.Unwrap(err) != nil {
		t.Errorf("unexpected unwrap")
	}
}

// TestIsInstalledInMatchesRegardlessOfCase pins the rule every surface shares:
// `Calibre.Calibre` and `calibre.calibre` are the same package. When each surface
// compared on its own, the terminal reported 35 installed and the window 25 for
// the same manifest.
func TestIsInstalledIn(t *testing.T) {
	set := map[string]bool{"git.git": true, "Valve.Steam": true}
	cases := []struct {
		id   string
		want bool
	}{
		{"git.git", true},      // exact
		{"Git.Git", true},      // case-only difference
		{"Valve.Steam", true},  // exact, already correct case
		{"valve.steam", true},  // lower-case form of a mixed-case set entry
		{"Missing.App", false}, // absent
		{"", false},            // empty id
	}
	for _, c := range cases {
		if got := IsInstalledIn(set, c.id); got != c.want {
			t.Errorf("IsInstalledIn(%q) = %v, want %v", c.id, got, c.want)
		}
	}
	if IsInstalledIn(nil, "anything") {
		t.Errorf("nil set must report not installed")
	}
}
