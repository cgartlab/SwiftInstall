package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// TestHandleStatusMatchesCaseInsensitively is the regression guard for a real
// disagreement: the CLI and the window answered "is this installed?" with their
// own comparisons, so the same 53-package manifest read 35 installed in the
// terminal and 25 in the window. The window was the one that was wrong.
func TestHandleStatusMatchesCaseInsensitively(t *testing.T) {
	st := &server{opts: Options{
		Manifest: &manifest.Manifest{Packages: []manifest.Package{
			{ID: "Calibre.Calibre"},    // manifest spelling
			{ID: "Filosottile.Mkcert"}, // manifest spelling
			{ID: "Absent.Package"},
		}},
		// The backend reports a different case, which is what winget does.
		Backend: fakeBackend{installed: map[string]bool{
			"calibre.calibre":    true,
			"Filosottile.Mkcert": true,
			"unrelated.package":  true,
		}},
	}}

	rec := httptest.NewRecorder()
	st.handleStatus(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var out struct {
		Installed map[string]bool `json:"installed"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !out.Installed["Calibre.Calibre"] {
		t.Errorf("case-only difference must count as installed: %v", out.Installed)
	}
	if !out.Installed["Filosottile.Mkcert"] {
		t.Errorf("exact match must count as installed: %v", out.Installed)
	}
	if out.Installed["Absent.Package"] {
		t.Errorf("absent package reported installed: %v", out.Installed)
	}
}
