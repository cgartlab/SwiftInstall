package gui

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/update"
)

// newFakeGitHub starts an httptest server that answers every request with body.
func newFakeGitHub(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(ts.Close)
	return ts
}

func TestUpdateRoute(t *testing.T) {
	gh := newFakeGitHub(t, http.StatusOK, `{
		"tag_name": "v0.4.1",
		"html_url": "https://github.com/cgartlab/SwiftInstall/releases/tag/v0.4.1",
		"published_at": "2026-11-01T08:00:00Z",
		"body": "修复若干问题"
	}`)

	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatal(err)
	}
	srv := testServer()
	srv.opts.Version = "0.4.0"
	srv.opts.UpdateAPIBase = gh.URL
	ts := httptest.NewServer(srv.routes(sub))
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/update")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/api/update = %d, want 200", resp.StatusCode)
	}
	var info update.Info
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !info.HasUpdate || info.Latest != "v0.4.1" || info.Current != "0.4.0" {
		t.Errorf("info = %+v", info)
	}
	if info.URL == "" || info.Notes == "" {
		t.Errorf("missing url/notes: %+v", info)
	}

	// Method guard matches the other read-only handlers.
	postResp, err := http.Post(ts.URL+"/api/update", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer postResp.Body.Close()
	if postResp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/update = %d, want 405", postResp.StatusCode)
	}
}

func TestUpdateRouteUpstreamError(t *testing.T) {
	gh := newFakeGitHub(t, http.StatusInternalServerError, `{"message":"boom"}`)

	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatal(err)
	}
	srv := testServer()
	srv.opts.Version = "0.4.0"
	srv.opts.UpdateAPIBase = gh.URL
	ts := httptest.NewServer(srv.routes(sub))
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/update")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("/api/update = %d, want 502", resp.StatusCode)
	}
	var out struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Error == "" {
		t.Error("502 response must carry an error message")
	}
}
