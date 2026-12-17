//go:build packedassets

package gui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// TestPackedAssetsServesCSS guards a bug that only the packed form can have:
// the file server picks a Content-Type from the file's name, and a Name() that
// came back empty made styles.css and app.js arrive as text/plain. Browsers
// then apply no styles and run no scripts, so the window rendered bare HTML
// while every test still passed.
func TestPackedAssetsServesCSS(t *testing.T) {
	h, err := NewHandler(Options{Manifest: &manifest.Manifest{}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	for _, tc := range []struct{ path, wantType string }{
		{"/styles.css", "text/css"},
		{"/app.js", "text/javascript"},
		{"/safe.js", "text/javascript"},
		{"/index.html", "text/html"},
	} {
		resp, err := http.Get(ts.URL + tc.path)
		if err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d, want 200", tc.path, resp.StatusCode)
			continue
		}
		if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, tc.wantType) {
			t.Errorf("%s: Content-Type %q, want %q", tc.path, got, tc.wantType)
		}
	}
}

// TestPackedAssetsKeepsNames checks that a packed entry still reports its own
// name and extension, which is what the Content-Type depends on.
func TestPackedAssetsKeepsNames(t *testing.T) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatal(err)
	}
	f, err := sub.Open("styles.css")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if got := path.Ext(st.Name()); got != ".css" {
		t.Fatalf("stat name %q has extension %q, want .css", st.Name(), got)
	}
}

// TestPackedAssetsRootIsADirectory checks that "/" can be read as a directory
// even though the zip stores no directory records: http.FileServer opens it to
// find index.html, and a failing Open there is a 500 on the home page.
func TestPackedAssetsRootIsADirectory(t *testing.T) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatal(err)
	}
	f, err := sub.Open(".")
	if err != nil {
		t.Fatalf("open root: %v", err)
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.IsDir() {
		t.Fatalf("root is not a directory: stat=%v err=%v", st, err)
	}
}
