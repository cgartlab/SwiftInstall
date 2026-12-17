package gui

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/update"
)

// fakeUpdateReleaseServer serves a GitHub-shaped release plus its executable and
// SHA256SUMS, all from memory. The apply route test points updateOptions here
// with a temporary executable, so the real program is never touched.
func fakeUpdateReleaseServer(t *testing.T, tag string, exe []byte) *httptest.Server {
	t.Helper()
	asset := fakeGUIAssetName()
	sum := sha256.Sum256(exe)

	var ts *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/release", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": tag,
			"body":     "## 更新\n- 界面升级测试",
			"assets": []map[string]any{
				{"name": asset, "browser_download_url": ts.URL + "/exe", "size": len(exe)},
				{"name": update.ChecksumAssetName, "browser_download_url": ts.URL + "/sums", "size": 0},
			},
		})
	})
	mux.HandleFunc("/exe", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(exe)
	})
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%x  %s\n", sum, asset)
	})
	ts = httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

// fakeGUIAssetName mirrors the release workflow's artifact naming.
func fakeGUIAssetName() string {
	if runtime.GOOS == "windows" {
		return "sis-windows-" + runtime.GOARCH + ".exe"
	}
	return "sis-" + runtime.GOOS + "-" + runtime.GOARCH
}

// fakeGUIExeBytes carries the executable signature of the test platform, so the
// update package's format check accepts it.
func fakeGUIExeBytes(tag string) []byte {
	switch runtime.GOOS {
	case "windows":
		return []byte("MZ" + tag)
	case "darwin":
		return append([]byte{0xCF, 0xFA, 0xED, 0xFE}, []byte(tag)...)
	default:
		return append([]byte{0x7F, 'E', 'L', 'F'}, []byte(tag)...)
	}
}

// fakeReleaseAPI serves a fixed release payload. Tests point updateOptions at
// it so no test ever reaches api.github.com.
func fakeReleaseAPI(t *testing.T, payload string) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, payload)
	}))
	t.Cleanup(ts.Close)
	return ts
}

// TestUpdateRoutesCheckAndApplyNoop covers the wiring plus the "already latest"
// path. The apply route deliberately must not swap anything here: it re-checks
// first, finds the same tag, and answers applied:false instead of replacing the
// running test binary.
func TestUpdateRoutesCheckAndApplyNoop(t *testing.T) {
	api := fakeReleaseAPI(t, `{"tag_name":"v0.5.0","body":"","assets":[]}`)

	savedVersion := update.CurrentVersion()
	update.SetCurrentVersion("v0.5.0")
	t.Cleanup(func() { update.SetCurrentVersion(savedVersion) })

	orig := updateOptions
	updateOptions = func(s *server) update.Options {
		return update.Options{CurrentVersion: update.CurrentVersion(), APIURL: api.URL}
	}
	t.Cleanup(func() { updateOptions = orig })

	mux := http.NewServeMux()
	registerUpdateRoutes(mux, testServer())
	ts := httptest.NewServer(mux)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/update-check")
	if err != nil {
		t.Fatalf("GET /api/update-check: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("check status = %d, want 200", resp.StatusCode)
	}
	var check struct {
		Current   string `json:"current"`
		Latest    string `json:"latest"`
		HasUpdate bool   `json:"hasUpdate"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&check); err != nil {
		t.Fatalf("decode check response: %v", err)
	}
	if check.Current != "v0.5.0" || check.Latest != "v0.5.0" || check.HasUpdate {
		t.Errorf("check response = %+v", check)
	}

	applyResp, err := http.Post(ts.URL+"/api/update/apply", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/update/apply: %v", err)
	}
	defer applyResp.Body.Close()
	if applyResp.StatusCode != http.StatusOK {
		t.Fatalf("apply status = %d, want 200", applyResp.StatusCode)
	}
	var applied struct {
		OK      bool   `json:"ok"`
		Applied bool   `json:"applied"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(applyResp.Body).Decode(&applied); err != nil {
		t.Fatalf("decode apply response: %v", err)
	}
	if !applied.OK || applied.Applied {
		t.Errorf("apply response = %+v, want ok with applied:false", applied)
	}
	if !strings.Contains(applied.Message, "已是最新") {
		t.Errorf("message = %q", applied.Message)
	}

	// Method guards: check is read-only, apply must be a deliberate POST.
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodPost, "/api/update-check", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/update/apply", http.StatusMethodNotAllowed},
	} {
		req, err := http.NewRequest(tc.method, ts.URL+tc.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != tc.want {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, r.StatusCode, tc.want)
		}
	}
}

// TestUpdateCheckReportsFailureAsError: an unreachable GitHub must be a 502 with
// a reason, never a 200 that says "no update".
func TestUpdateCheckReportsFailureAsError(t *testing.T) {
	api := fakeReleaseAPI(t, "{}")
	api.Close()

	orig := updateOptions
	updateOptions = func(s *server) update.Options {
		return update.Options{CurrentVersion: "v0.5.0", APIURL: api.URL}
	}
	t.Cleanup(func() { updateOptions = orig })

	mux := http.NewServeMux()
	registerUpdateRoutes(mux, testServer())
	ts := httptest.NewServer(mux)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/update-check")
	if err != nil {
		t.Fatalf("GET /api/update-check: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 when the check fails", resp.StatusCode)
	}
	var out struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if !strings.Contains(out.Error, "无法连接") {
		t.Errorf("error = %q, want a readable connection failure", out.Error)
	}
}

// TestUpdateApplyRouteSwapsTheProgram drives POST /api/update/apply end to end
// against a fake release and a stand-in executable: check, download, SHA256
// verification and the rename-based swap. The real installed program is not
// involved. A second POST must not replace the same build twice (the process
// still reports its old version until it restarts).
func TestUpdateApplyRouteSwapsTheProgram(t *testing.T) {
	// 下载地址校验只放行 https + GitHub 域名，而这里的端到端测试用的是
	// httptest 服务器（http://127.0.0.1:PORT）。临时放开，测完还原。
	prevAllow := update.AssetURLAllowed
	update.AssetURLAllowed = func(string) bool { return true }
	defer func() { update.AssetURLAllowed = prevAllow }()
	work := t.TempDir()
	target := filepath.Join(work, fakeGUIAssetName())
	if err := os.WriteFile(target, fakeGUIExeBytes("old-build"), 0o755); err != nil {
		t.Fatal(err)
	}
	newExe := fakeGUIExeBytes("new-build")
	api := fakeUpdateReleaseServer(t, "v0.6.0", newExe)

	savedVersion := update.CurrentVersion()
	update.SetCurrentVersion("v0.5.0")
	updateApplyMu.Lock()
	savedApplied := updateAppliedVersion
	updateAppliedVersion = ""
	updateApplyMu.Unlock()
	t.Cleanup(func() {
		update.SetCurrentVersion(savedVersion)
		updateApplyMu.Lock()
		updateAppliedVersion = savedApplied
		updateApplyMu.Unlock()
	})

	orig := updateOptions
	updateOptions = func(s *server) update.Options {
		return update.Options{
			CurrentVersion:  update.CurrentVersion(),
			APIURL:          api.URL + "/release",
			ExecutablePath:  target,
			DownloadDir:     filepath.Join(work, "updates"),
			Timeout:         5 * time.Second,
			DownloadTimeout: 10 * time.Second,
		}
	}
	t.Cleanup(func() { updateOptions = orig })

	mux := http.NewServeMux()
	registerUpdateRoutes(mux, testServer())
	ts := httptest.NewServer(mux)
	defer ts.Close()

	checkResp, err := http.Get(ts.URL + "/api/update-check")
	if err != nil {
		t.Fatal(err)
	}
	var check struct {
		HasUpdate bool `json:"hasUpdate"`
	}
	_ = json.NewDecoder(checkResp.Body).Decode(&check)
	checkResp.Body.Close()
	if !check.HasUpdate {
		t.Fatal("check route reported no update for a newer fake release")
	}

	applyOnce := func() map[string]any {
		t.Helper()
		resp, err := http.Post(ts.URL+"/api/update/apply", "application/json", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			t.Fatalf("apply status = %d: %s", resp.StatusCode, body)
		}
		var out map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("decode apply: %v", err)
		}
		return out
	}

	first := applyOnce()
	if first["applied"] != true || first["ok"] != true {
		t.Fatalf("first apply response = %+v", first)
	}
	if first["latest"] != "v0.6.0" {
		t.Errorf("latest = %v", first["latest"])
	}
	installed, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(installed) != string(newExe) {
		t.Errorf("installed content = %q, want the fake new build", installed)
	}
	oldFiles := 0
	for _, name := range mustListDir(t, work) {
		if strings.Contains(name, ".old-") {
			oldFiles++
		}
	}
	if oldFiles != 1 {
		t.Fatalf("backup count = %d, want exactly 1", oldFiles)
	}

	second := applyOnce()
	if second["applied"] != true || second["alreadyApplied"] != true {
		t.Errorf("second apply response = %+v, want alreadyApplied", second)
	}
	after, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(newExe) {
		t.Errorf("second apply changed the installed file: %q", after)
	}
	oldFiles = 0
	for _, name := range mustListDir(t, work) {
		if strings.Contains(name, ".old-") {
			oldFiles++
		}
	}
	if oldFiles != 1 {
		t.Errorf("a second apply created another backup: %d", oldFiles)
	}
}

func mustListDir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}
