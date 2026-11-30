package gui

import (
	"io/fs"
	"strings"
	"testing"
)

// The window's confirmation dialog lives in three files that must agree: the
// markup in index.html, the styles in styles.css, and the handlers in app.js. A
// typo in any of them fails silently in the browser — the button simply does
// nothing — so the wiring is asserted here instead.

func readAsset(t *testing.T, name string) string {
	t.Helper()
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatalf("assets: %v", err)
	}
	b, err := fs.ReadFile(sub, name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

func TestConfirmDialogMarkupIsComplete(t *testing.T) {
	html := readAsset(t, "index.html")
	for _, id := range []string{
		`id="confirm"`, `id="cfTitle"`, `id="cfSub"`, `id="cfBody"`, `id="cfOk"`, `id="cfCancel"`,
	} {
		if !strings.Contains(html, id) {
			t.Errorf("index.html is missing %s — the dialog cannot open", id)
		}
	}
	// The dialog must start hidden, or it covers the app on every page load.
	if !strings.Contains(html, `id="confirm" class="overlay" hidden`) {
		t.Errorf("confirm dialog must be hidden by default")
	}
	// The progress panel's retry button must exist and start hidden: it is only
	// meaningful after a run that had failures.
	if !strings.Contains(html, `id="retryFailed" class="btn" hidden`) {
		t.Errorf("progress panel is missing a hidden retry button")
	}
}

func TestConfirmDialogHandlersAreWired(t *testing.T) {
	js := readAsset(t, "app.js")
	for _, want := range []string{
		"function askConfirm",
		"function settleConfirm",
		`$("cfOk")`,
		`$("cfCancel")`,
		"/api/plan",
		// Post-run check and retry: both are driven by fields of the done event.
		"function renderVerify",
		"d.failedIds",
		`$("retryFailed")`,
		// Focus handling: a dialog that lets Tab wander into the page behind it is
		// a modal for the eye only.
		"confirmFocusables",
		"cfReturnFocus",
		`e.key === "Tab"`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("app.js is missing %q — the confirmation would not work", want)
		}
	}
	// The install and uninstall buttons must go through the dialog, not straight
	// into a run: that was the original defect.
	if strings.Contains(js, `$("install").addEventListener("click", () => run("install"))`) {
		t.Errorf("install still runs without confirmation")
	}
	if !strings.Contains(js, "await askConfirm") {
		t.Errorf("no awaited confirmation before running")
	}
}

func TestConfirmDialogStylesExist(t *testing.T) {
	css := readAsset(t, "styles.css")
	for _, want := range []string{".panel.confirm", ".cf-body", ".cf-foot"} {
		if !strings.Contains(css, want) {
			t.Errorf("styles.css is missing %s", want)
		}
	}
}

// TestNoHardcodedPlatformWording guards a defect that shipped once: the audit page
// told Windows users they were on a Mac.
func TestNoHardcodedPlatformWording(t *testing.T) {
	for _, name := range []string{"index.html", "audit.html", "share.html", "swap.html", "toollists.html"} {
		body := readAsset(t, name)
		for _, bad := range []string{"你的 Mac", "这台 Mac", "Mac 工具"} {
			if strings.Contains(body, bad) {
				t.Errorf("%s still says %q", name, bad)
			}
		}
	}
}
