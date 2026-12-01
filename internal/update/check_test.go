package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func checkOpts(apiURL, current string) Options {
	return Options{
		CurrentVersion: current,
		APIURL:         apiURL,
		Timeout:        5 * time.Second,
		DownloadTimeout: 5 * time.Second,
		GOOS:           "windows",
		GOARCH:         "amd64",
	}
}

func TestCheckFindsNewVersion(t *testing.T) {
	files := withChecksums(map[string][]byte{
		"sis-windows-amd64.exe": exeContent("new"),
	})
	ts := fakeReleaseServer(t, "v0.6.0", "## 更新\n- 修复了安装卡住的问题", files)

	res, err := Check(context.Background(), checkOpts(apiURLOf(ts), "v0.5.0"))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if res == nil {
		t.Fatal("Check returned nil result")
	}
	if !res.HasUpdate {
		t.Error("HasUpdate = false, want true")
	}
	if res.Current != "v0.5.0" || res.Latest != "v0.6.0" {
		t.Errorf("current/latest = %q/%q", res.Current, res.Latest)
	}
	if !strings.Contains(res.Notes, "修复了安装卡住的问题") {
		t.Errorf("notes = %q", res.Notes)
	}
	if !res.Comparable {
		t.Error("Comparable = false, want true")
	}
	if res.Warning != "" {
		t.Errorf("warning = %q, want empty", res.Warning)
	}
	if len(res.Assets) != 2 {
		t.Fatalf("assets = %d, want 2 (exe + SHA256SUMS)", len(res.Assets))
	}
	exe, ok := findAsset(res.Assets, "sis-windows-amd64.exe")
	if !ok {
		t.Fatal("exe asset missing from result")
	}
	if !strings.HasPrefix(exe.URL, ts.URL+"/download/") {
		t.Errorf("asset url = %q", exe.URL)
	}
	if exe.Size != int64(len(exeContent("new"))) {
		t.Errorf("asset size = %d, want %d", exe.Size, len(exeContent("new")))
	}
	if res.PublishedAt == "" || res.HTMLURL == "" {
		t.Errorf("publishedAt/htmlUrl not carried: %+v", res)
	}
}

func TestCheckNoUpdate(t *testing.T) {
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": exeContent("same")})
	ts := fakeReleaseServer(t, "v0.5.0", "", files)

	res, err := Check(context.Background(), checkOpts(apiURLOf(ts), "v0.5.0"))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if res.HasUpdate {
		t.Error("HasUpdate = true for equal versions, want false")
	}
	if res.Warning != "" {
		t.Errorf("warning = %q, want empty", res.Warning)
	}
}

func TestCheckTagPrefixDoesNotMatter(t *testing.T) {
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": exeContent("same")})
	ts := fakeReleaseServer(t, "v0.5.0", "", files)

	// The ldflags version has no v prefix; the tag does.
	res, err := Check(context.Background(), checkOpts(apiURLOf(ts), "0.5.0"))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if res.HasUpdate {
		t.Error("0.5.0 vs v0.5.0 reported an update")
	}
}

func TestCheckNumericSegments(t *testing.T) {
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": exeContent("new")})
	ts := fakeReleaseServer(t, "v0.10.0", "", files)

	res, err := Check(context.Background(), checkOpts(apiURLOf(ts), "v0.9.0"))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !res.HasUpdate {
		t.Error("0.10.0 vs 0.9.0 must be an update (numeric, not lexical)")
	}
}

func TestCheckPrereleaseUpgrade(t *testing.T) {
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": exeContent("new")})
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	res, err := Check(context.Background(), checkOpts(apiURLOf(ts), "v0.6.0-rc.1"))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !res.HasUpdate {
		t.Error("release must outrank its own pre-release")
	}
}

// TestCheckDoesNotClaimUpToDateWhenNetworkFails is the core honesty rule: a
// failed check must be an error, never HasUpdate=false.
func TestCheckDoesNotClaimUpToDateWhenNetworkFails(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := ts.URL + "/releases/latest"
	ts.Close() // connection refused from here on

	res, err := Check(context.Background(), checkOpts(url, "v0.5.0"))
	if err == nil {
		t.Fatalf("Check returned %+v, want error when GitHub is unreachable", res)
	}
	if res != nil {
		t.Errorf("result = %+v, want nil on failure", res)
	}
	if !strings.Contains(err.Error(), "无法连接") {
		t.Errorf("error = %q, want it to say the connection failed", err)
	}
}

func TestCheckHTTPErrors(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		headers    map[string]string
		body       string
		wantInErr  string
	}{
		{"not found", http.StatusNotFound, nil, "", "404"},
		{"server error", http.StatusInternalServerError, nil, "", "HTTP 500"},
		{"rate limited", http.StatusForbidden, map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": "1999999999"}, "", "上限"},
		{"forbidden without limit", http.StatusForbidden, nil, "", "拒绝"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for k, v := range tc.headers {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer ts.Close()

			res, err := Check(context.Background(), checkOpts(ts.URL, "v0.5.0"))
			if err == nil {
				t.Fatalf("Check = %+v, want error for HTTP %d", res, tc.status)
			}
			if !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("error = %q, want it to contain %q", err, tc.wantInErr)
			}
		})
	}
}

func TestCheckMalformedPayloads(t *testing.T) {
	cases := []struct{ name, body, wantInErr string }{
		{"not json", "<html>oops</html>", "无法解析"},
		{"missing tag", `{"assets":[]}`, "tag_name"},
		{"unparseable tag", `{"tag_name":"nightly"}`, "无法解析"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer ts.Close()

			if res, err := Check(context.Background(), checkOpts(ts.URL, "v0.5.0")); err == nil {
				t.Fatalf("Check = %+v, want error", res)
			} else if !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("error = %q, want it to contain %q", err, tc.wantInErr)
			}
		})
	}
}

func TestCheckTimeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer ts.Close()

	opts := checkOpts(ts.URL, "v0.5.0")
	opts.Timeout = 50 * time.Millisecond
	if _, err := Check(context.Background(), opts); err == nil {
		t.Fatal("Check succeeded, want timeout error")
	} else if !strings.Contains(err.Error(), "超时") {
		t.Errorf("error = %q, want a timeout explanation", err)
	}
}

func TestCheckDevBuildIsNotCompared(t *testing.T) {
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": exeContent("new")})
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	res, err := Check(context.Background(), checkOpts(apiURLOf(ts), "dev"))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if res.Comparable {
		t.Error("Comparable = true for a dev build")
	}
	if res.HasUpdate {
		t.Error("HasUpdate = true for a dev build")
	}
	if !strings.Contains(res.Warning, "本地构建") {
		t.Errorf("warning = %q, want an explanation about local builds", res.Warning)
	}
	if res.Latest != "v0.6.0" {
		t.Errorf("latest = %q, want the real latest tag", res.Latest)
	}
}

func TestCheckNewerThanLatest(t *testing.T) {
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": exeContent("old")})
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	res, err := Check(context.Background(), checkOpts(apiURLOf(ts), "v0.9.0"))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if res.HasUpdate {
		t.Error("HasUpdate = true when the running version is newer")
	}
	if !strings.Contains(res.Warning, "高于") {
		t.Errorf("warning = %q, want it to mention the running version is ahead", res.Warning)
	}
}

func TestNewHTTPClientRejectsBadProxy(t *testing.T) {
	if _, err := newHTTPClient("://bad"); err == nil {
		t.Fatal("newHTTPClient accepted an invalid proxy URL")
	}
	if _, err := newHTTPClient("http://127.0.0.1:10809"); err != nil {
		t.Fatalf("newHTTPClient rejected a valid proxy: %v", err)
	}
	if _, err := newHTTPClient(""); err != nil {
		t.Fatalf("newHTTPClient rejected empty proxy: %v", err)
	}
}
