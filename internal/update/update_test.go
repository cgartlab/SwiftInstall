package update

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

// fakeGitHub serves a canned GitHub API response and records the request it saw.
func fakeGitHub(t *testing.T, status int, body string, seen *http.Request) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = *r.Clone(r.Context())
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(ts.Close)
	return ts
}

func TestCheckHasUpdate(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "")
	longNotes := strings.Repeat("新", notesLimit+200)
	var seen http.Request
	ts := fakeGitHub(t, http.StatusOK, `{
		"tag_name": "v0.4.1",
		"html_url": "https://github.com/cgartlab/SwiftInstall/releases/tag/v0.4.1",
		"published_at": "2026-11-01T08:00:00Z",
		"body": "`+longNotes+`"
	}`, &seen)

	info, err := Check(context.Background(), ts.URL, DefaultRepo, "0.4.0")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !info.HasUpdate {
		t.Errorf("HasUpdate = false, want true (%+v)", info)
	}
	if info.Current != "0.4.0" || info.Latest != "v0.4.1" {
		t.Errorf("versions = %q/%q", info.Current, info.Latest)
	}
	if info.URL != "https://github.com/cgartlab/SwiftInstall/releases/tag/v0.4.1" {
		t.Errorf("URL = %q", info.URL)
	}
	if info.Published != "2026-11-01T08:00:00Z" {
		t.Errorf("Published = %q", info.Published)
	}
	if n := utf8.RuneCountInString(info.Notes); n != notesLimit {
		t.Errorf("Notes runes = %d, want %d", n, notesLimit)
	}
	if want := "/repos/" + DefaultRepo + "/releases/latest"; seen.URL.Path != want {
		t.Errorf("request path = %q, want %q", seen.URL.Path, want)
	}
	if got := seen.Header.Get("Accept"); got != "application/vnd.github+json" {
		t.Errorf("Accept = %q", got)
	}
	if got := seen.Header.Get("Authorization"); got != "" {
		t.Errorf("Authorization = %q, want empty without GITHUB_TOKEN", got)
	}
}

func TestCheckUpToDate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		latest  string
		current string
	}{
		{"same with v prefix", "v0.4.0", "0.4.0"},
		{"same without v prefix", "0.4.0", "v0.4.0"},
		{"current is newer (no downgrade)", "v0.3.9", "0.4.0"},
		{"current dev build ahead", "v0.4.0", "0.5.0-rc1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := fakeGitHub(t, http.StatusOK, `{"tag_name":"`+tc.latest+`","html_url":"u"}`, nil)
			info, err := Check(context.Background(), ts.URL, DefaultRepo, tc.current)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if info.HasUpdate {
				t.Errorf("HasUpdate = true for latest %s / current %s", tc.latest, tc.current)
			}
		})
	}
}

func TestCheckPrerelease(t *testing.T) {
	// A pre-release tag is newer than the matching stable one only when the
	// stable version is not already installed.
	ts := fakeGitHub(t, http.StatusOK, `{"tag_name":"v0.4.0-rc2"}`, nil)
	info, err := Check(context.Background(), ts.URL, DefaultRepo, "0.4.0-rc1")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !info.HasUpdate {
		t.Errorf("rc1 -> rc2 should report an update, got %+v", info)
	}

	ts2 := fakeGitHub(t, http.StatusOK, `{"tag_name":"v0.4.0-rc1"}`, nil)
	info, err = Check(context.Background(), ts2.URL, DefaultRepo, "0.4.0")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if info.HasUpdate {
		t.Errorf("stable 0.4.0 must not downgrade to 0.4.0-rc1: %+v", info)
	}
}

func TestCheckInvalidJSON(t *testing.T) {
	ts := fakeGitHub(t, http.StatusOK, `{not json`, nil)
	if _, err := Check(context.Background(), ts.URL, DefaultRepo, "0.4.0"); err == nil {
		t.Fatal("want error for malformed JSON, got nil")
	} else if !strings.Contains(err.Error(), "解析") {
		t.Errorf("error = %v, want a readable parse error", err)
	}
}

func TestCheckNotFound(t *testing.T) {
	ts := fakeGitHub(t, http.StatusNotFound, `{"message":"Not Found"}`, nil)
	_, err := Check(context.Background(), ts.URL, DefaultRepo, "0.4.0")
	if err == nil {
		t.Fatal("want error for 404, got nil")
	}
	if !strings.Contains(err.Error(), "404") && !strings.Contains(err.Error(), "没有已发布") {
		t.Errorf("error = %v, want a readable 404 message", err)
	}
}

func TestCheckRateLimitHint(t *testing.T) {
	ts := fakeGitHub(t, http.StatusForbidden, `{"message":"API rate limit exceeded"}`, nil)
	_, err := Check(context.Background(), ts.URL, DefaultRepo, "0.4.0")
	if err == nil || !strings.Contains(err.Error(), "GITHUB_TOKEN") {
		t.Errorf("error = %v, want a rate-limit hint mentioning GITHUB_TOKEN", err)
	}
}

func TestCheckSendsToken(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "ghp_test")
	var seen http.Request
	ts := fakeGitHub(t, http.StatusOK, `{"tag_name":"v0.4.0"}`, &seen)
	if _, err := Check(context.Background(), ts.URL, DefaultRepo, "0.4.0"); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if got := seen.Header.Get("Authorization"); got != "Bearer ghp_test" {
		t.Errorf("Authorization = %q", got)
	}
}

func TestCheckMissingTag(t *testing.T) {
	ts := fakeGitHub(t, http.StatusOK, `{"body":"no tag"}`, nil)
	if _, err := Check(context.Background(), ts.URL, DefaultRepo, "0.4.0"); err == nil {
		t.Fatal("want error for a release without tag_name")
	}
}

func TestCheckInvalidLatestTag(t *testing.T) {
	ts := fakeGitHub(t, http.StatusOK, `{"tag_name":"nightly-abc"}`, nil)
	if _, err := Check(context.Background(), ts.URL, DefaultRepo, "0.4.0"); err == nil {
		t.Fatal("want error for an unparseable tag")
	}
}

func TestCheckInvalidCurrent(t *testing.T) {
	ts := fakeGitHub(t, http.StatusOK, `{"tag_name":"v0.4.0"}`, nil)
	for _, current := range []string{"", "dev", "unknown"} {
		if _, err := Check(context.Background(), ts.URL, DefaultRepo, current); err == nil {
			t.Errorf("current %q: want error, got nil", current)
		}
	}
}

func TestCheckBadRepo(t *testing.T) {
	if _, err := Check(context.Background(), "http://127.0.0.1:1", "no-slash", "0.4.0"); err == nil {
		t.Error("want error for repo without owner/name")
	}
}

// TestVersionCompare pins the comparison rules, including the cases that make
// GitHub tags awkward: leading "v", build metadata and pre-releases.
func TestVersionCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.4.0", "0.4.0", 0},
		{"0.4.0", "v0.4.0", 0},
		{"v0.4.0+build.7", "0.4.0", 0},
		{"v0.4.1", "v0.4.0", 1},
		{"v0.4.0", "v0.4.1", -1},
		{"1.10.0", "1.9.0", 1},
		{"v1.2", "v1.2.0", 0},
		{"v1.2", "v1.2.1", -1},
		{"v0.4.0-rc1", "v0.4.0", -1},
		{"v0.4.0", "v0.4.0-rc1", 1},
		{"v0.4.0-rc1", "v0.4.0-rc2", -1},
		{"v0.4.0-rc.9", "v0.4.0-rc.10", -1},
		{"v0.4.0-alpha", "v0.4.0-beta", -1},
		{"v0.4.0-1", "v0.4.0-alpha", -1},
		{"v0.4.0-rc.1", "v0.4.0-rc", 1},
	}
	for _, tc := range cases {
		a, err := parseVersion(tc.a)
		if err != nil {
			t.Errorf("parse(%q): %v", tc.a, err)
			continue
		}
		b, err := parseVersion(tc.b)
		if err != nil {
			t.Errorf("parse(%q): %v", tc.b, err)
			continue
		}
		if got := a.compare(b); got != tc.want {
			t.Errorf("compare(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestParseVersionRejectsGarbage(t *testing.T) {
	for _, s := range []string{"", "v", "v1.2.3.4", "1.x.0", "1..0", "v0.4.0-"} {
		if _, err := parseVersion(s); err == nil {
			t.Errorf("parseVersion(%q): want error, got nil", s)
		}
	}
}

func TestDefaultAPIBase(t *testing.T) {
	if DefaultAPIBase != "https://api.github.com" {
		t.Errorf("DefaultAPIBase = %q", DefaultAPIBase)
	}
}

// TestInfoJSONShape locks the wire contract shared by the CLI and /api/update.
func TestInfoJSONShape(t *testing.T) {
	b, err := json.Marshal(Info{Current: "0.4.0", Latest: "v0.4.1", HasUpdate: true})
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{`"current":"0.4.0"`, `"latest":"v0.4.1"`, `"has_update":true`} {
		if !strings.Contains(got, want) {
			t.Errorf("JSON %s missing %s", got, want)
		}
	}
	for _, omit := range []string{`"url"`, `"published"`, `"notes"`} {
		if strings.Contains(got, omit) {
			t.Errorf("JSON %s should omit empty %s", got, omit)
		}
	}
}
