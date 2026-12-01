package update

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// fakeReleaseServer stands in for api.github.com: it serves a release payload
// whose asset URLs point back at itself, plus the asset bytes under
// /download/<name>. Every test that checks or upgrades uses this, so no test
// ever reaches the real GitHub.
func fakeReleaseServer(t *testing.T, tag, body string, files map[string][]byte) *httptest.Server {
	t.Helper()

	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	type jsonAsset struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	}

	var ts *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			http.Error(w, "missing user agent", http.StatusBadRequest)
			return
		}
		out := struct {
			TagName     string      `json:"tag_name"`
			Body        string      `json:"body"`
			HTMLURL     string      `json:"html_url"`
			PublishedAt time.Time   `json:"published_at"`
			Assets      []jsonAsset `json:"assets"`
		}{
			TagName:     tag,
			Body:        body,
			HTMLURL:     ts.URL + "/releases/" + tag,
			PublishedAt: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
		}
		for _, name := range names {
			out.Assets = append(out.Assets, jsonAsset{
				Name:               name,
				BrowserDownloadURL: ts.URL + "/download/" + url.PathEscape(name),
				Size:               int64(len(files[name])),
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/download/", func(w http.ResponseWriter, r *http.Request) {
		name, err := url.PathUnescape(strings.TrimPrefix(r.URL.Path, "/download/"))
		if err != nil {
			http.Error(w, "bad name", http.StatusBadRequest)
			return
		}
		data, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(data)))
		_, _ = w.Write(data)
	})

	ts = httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func apiURLOf(ts *httptest.Server) string {
	return ts.URL + "/releases/latest"
}

// withChecksums adds a SHA256SUMS entry covering every other file, exactly like
// the release workflow's `sha256sum *`.
func withChecksums(files map[string][]byte) map[string][]byte {
	names := make([]string, 0, len(files))
	for name := range files {
		if name == ChecksumAssetName {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, name := range names {
		sum := sha256.Sum256(files[name])
		fmt.Fprintf(&b, "%x  %s\n", sum, name)
	}
	files[ChecksumAssetName] = []byte(b.String())
	return files
}

// exeContent builds a byte string that passes the Windows executable magic
// check. Tests only need the first two bytes to look like a PE file.
func exeContent(tag string) []byte {
	return []byte("MZ" + tag)
}

// writeFile writes content under dir/name and returns the full path.
func writeFile(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, content, 0o755); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

// readFile reads a file or fails the test.
func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(b)
}

// listDir returns the base names in dir, sorted.
func listDir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}
