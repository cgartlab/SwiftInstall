package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/update"
	"github.com/spf13/cobra"
)

// updateTestRoot builds a minimal parent so `format` is a persistent flag, the
// way the real root command provides it. Without it the update command cannot
// read --format outside newRootCmd.
func updateTestRoot(cmd *cobra.Command) *cobra.Command {
	root := &cobra.Command{Use: "sis", SilenceErrors: true, SilenceUsage: true}
	root.PersistentFlags().String("format", "table", "输出格式")
	root.AddCommand(cmd)
	return root
}

// fakeExeBytes returns a byte string that passes the executable-format check for
// the platform the tests run on.
func fakeExeBytes(tag string) []byte {
	switch runtime.GOOS {
	case "windows":
		return []byte("MZ" + tag)
	case "darwin":
		return append([]byte{0xCF, 0xFA, 0xED, 0xFE}, []byte(tag)...)
	default:
		return append([]byte{0x7F, 'E', 'L', 'F'}, []byte(tag)...)
	}
}

// releaseAssetName mirrors the release workflow's naming for this platform.
func releaseAssetName() string {
	if runtime.GOOS == "windows" {
		return "sis-windows-" + runtime.GOARCH + ".exe"
	}
	return "sis-" + runtime.GOOS + "-" + runtime.GOARCH
}

// fakeUpdateServer serves a GitHub-shaped release and its asset + SHA256SUMS,
// all from memory, so these tests never touch the network.
func fakeUpdateServer(t *testing.T, tag string, exe []byte) *httptest.Server {
	t.Helper()
	asset := releaseAssetName()
	sum := sha256.Sum256(exe)

	var ts *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/release", func(w http.ResponseWriter, r *http.Request) {
		payload := map[string]any{
			"tag_name": tag,
			"body":     "## 更新\n- 测试用发行说明",
			"assets": []map[string]any{
				{"name": asset, "browser_download_url": ts.URL + "/exe", "size": len(exe)},
				{"name": update.ChecksumAssetName, "browser_download_url": ts.URL + "/sums", "size": 0},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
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

// stubUpdateOptions points the command at the fake server and, when given, at a
// stand-in executable instead of the running test binary.
func stubUpdateOptions(t *testing.T, ts *httptest.Server, target, downloadDir string) {
	t.Helper()
	saved := updateOptionsFrom
	updateOptionsFrom = func(version, proxy string) update.Options {
		return update.Options{
			CurrentVersion:  version,
			Proxy:           proxy,
			APIURL:          ts.URL + "/release",
			ExecutablePath:  target,
			DownloadDir:     downloadDir,
			Timeout:         5 * time.Second,
			DownloadTimeout: 10 * time.Second,
		}
	}
	t.Cleanup(func() { updateOptionsFrom = saved })
}

// withoutTerminal makes os.Stdin a pipe, so canAsk() reports "nobody can answer"
// exactly as in CI or a piped invocation.
func withoutTerminal(t *testing.T) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	saved := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = saved
		_ = r.Close()
		_ = w.Close()
	})
}

func runUpdateCmd(t *testing.T, version string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := newUpdateCmd(version)
	root := updateTestRoot(cmd)
	var out, errBuf bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errBuf)
	root.SetArgs(append([]string{"update"}, args...))
	err = root.Execute()
	return out.String(), errBuf.String(), err
}

// TestRunUpdateCheckJSON: `sis update --check --format json` must answer with the
// documented fields and leave the program alone.
func TestRunUpdateCheckJSON(t *testing.T) {
	ts := fakeUpdateServer(t, "v0.6.0", fakeExeBytes("new-build"))
	stubUpdateOptions(t, ts, "", "")

	stdout, _, err := runUpdateCmd(t, "v0.5.0", "--check", "--format", "json")
	if err != nil {
		t.Fatalf("update --check: %v", err)
	}
	var got struct {
		Current   string `json:"current"`
		Latest    string `json:"latest"`
		HasUpdate bool   `json:"hasUpdate"`
		Notes     string `json:"notes"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, stdout)
	}
	if got.Current != "v0.5.0" || got.Latest != "v0.6.0" || !got.HasUpdate {
		t.Errorf("check result = %+v", got)
	}
	if !strings.Contains(got.Notes, "测试用发行说明") {
		t.Errorf("notes = %q", got.Notes)
	}
}

// TestRunUpdateRefusesWithoutYes: no terminal and no --yes must be a refusal
// with exit code 1 (a returned error), and the executable must stay untouched.
func TestRunUpdateRefusesWithoutYes(t *testing.T) {
	withoutTerminal(t)

	work := t.TempDir()
	target := filepath.Join(work, releaseAssetName())
	old := fakeExeBytes("old-build")
	if err := os.WriteFile(target, old, 0o755); err != nil {
		t.Fatal(err)
	}

	ts := fakeUpdateServer(t, "v0.6.0", fakeExeBytes("new-build"))
	stubUpdateOptions(t, ts, target, filepath.Join(work, "updates"))

	_, _, err := runUpdateCmd(t, "v0.5.0", "--format", "silent")
	if err == nil {
		t.Fatal("update without --yes succeeded in a non-interactive environment")
	}
	if !strings.Contains(err.Error(), "--yes") {
		t.Errorf("error = %q, want it to point at --yes", err)
	}
	got, readErr := os.ReadFile(target)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !bytes.Equal(got, old) {
		t.Error("the executable was changed despite the refusal")
	}
	if _, err := os.Stat(filepath.Join(work, "updates")); !os.IsNotExist(err) {
		t.Errorf("a download directory was created before consent (err=%v)", err)
	}
}

// TestRunUpdateAppliesWithYes runs the whole CLI path with --yes against the
// fake release: check, download, SHA256 verify and replace of a stand-in
// executable. This is the end-to-end the task asks for, without ever touching
// the real installed program.
func TestRunUpdateAppliesWithYes(t *testing.T) {
	// 下载地址校验只放行 https + GitHub 域名，而这里的端到端测试用的是
	// httptest 服务器（http://127.0.0.1:PORT）。临时放开，测完还原。
	prevAllow := update.AssetURLAllowed
	update.AssetURLAllowed = func(string) bool { return true }
	defer func() { update.AssetURLAllowed = prevAllow }()
	work := t.TempDir()
	target := filepath.Join(work, releaseAssetName())
	if err := os.WriteFile(target, fakeExeBytes("old-build"), 0o755); err != nil {
		t.Fatal(err)
	}

	newExe := fakeExeBytes("new-build")
	ts := fakeUpdateServer(t, "v0.6.0", newExe)
	stubUpdateOptions(t, ts, target, filepath.Join(work, "updates"))

	stdout, _, err := runUpdateCmd(t, "v0.5.0", "--yes", "--format", "json")
	if err != nil {
		t.Fatalf("update --yes: %v", err)
	}

	var applied struct {
		OK              bool   `json:"ok"`
		Applied         bool   `json:"applied"`
		Previous        string `json:"previous"`
		Latest          string `json:"latest"`
		Target          string `json:"target"`
		Backup          string `json:"backup"`
		RestartRequired bool   `json:"restartRequired"`
	}
	if err := json.Unmarshal([]byte(stdout), &applied); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, stdout)
	}
	if !applied.OK || !applied.Applied || !applied.RestartRequired {
		t.Errorf("apply result = %+v", applied)
	}
	if applied.Previous != "v0.5.0" || applied.Latest != "v0.6.0" {
		t.Errorf("versions = %+v", applied)
	}
	// update 内部会把路径解析成真实文件（换文件要换真正那个文件，不是链接）；
	// t.TempDir() 在有些环境（%TEMP% 是 junction）给的是链接路径。
	wantTarget := target
	if real, e := filepath.EvalSymlinks(target); e == nil {
		wantTarget = real
	}
	if applied.Target != wantTarget {
		t.Errorf("target = %q, want %q", applied.Target, wantTarget)
	}

	installed, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(installed, newExe) {
		t.Errorf("installed bytes = %q, want the downloaded build", installed)
	}
	if applied.Backup == "" {
		t.Fatal("no backup path reported")
	}
	backup, err := os.ReadFile(applied.Backup)
	if err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	if !bytes.Equal(backup, fakeExeBytes("old-build")) {
		t.Errorf("backup content = %q", backup)
	}
	// The verified download stays in the updates directory.
	entries, err := os.ReadDir(filepath.Join(work, "updates"))
	if err != nil {
		t.Fatalf("updates dir: %v", err)
	}
	if len(entries) == 0 {
		t.Error("updates directory is empty after a successful upgrade")
	}
}

// TestRunUpdateCheckFailureIsNotUpToDate: an unreachable server must exit
// non-zero instead of printing "已是最新版本".
func TestRunUpdateCheckFailureIsNotUpToDate(t *testing.T) {
	ts := fakeUpdateServer(t, "v0.6.0", fakeExeBytes("new"))
	apiURL := ts.URL
	ts.Close()

	saved := updateOptionsFrom
	updateOptionsFrom = func(version, proxy string) update.Options {
		return update.Options{CurrentVersion: version, Proxy: proxy, APIURL: apiURL + "/release", Timeout: time.Second}
	}
	t.Cleanup(func() { updateOptionsFrom = saved })

	stdout, _, err := runUpdateCmd(t, "v0.5.0", "--check", "--format", "json")
	if err == nil {
		t.Fatalf("check succeeded against a closed server; stdout=%s", stdout)
	}
	if !strings.Contains(err.Error(), "无法连接") {
		t.Errorf("error = %q, want a connection failure", err)
	}
	if strings.Contains(stdout, "已是最新") {
		t.Errorf("failure was rendered as up-to-date: %s", stdout)
	}
}

func TestNewUpdateCmdFlags(t *testing.T) {
	saved := update.CurrentVersion()
	t.Cleanup(func() { update.SetCurrentVersion(saved) })

	cmd := newUpdateCmd("v0.5.0")
	if cmd.Use != "update" {
		t.Errorf("Use = %q, want update", cmd.Use)
	}
	for _, name := range []string{"check", "yes", "proxy"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("flag --%s is missing", name)
		}
	}
	if got := update.CurrentVersion(); got != "v0.5.0" {
		t.Errorf("update.CurrentVersion() = %q, want v0.5.0", got)
	}
}

func TestPrintUpdateCheck(t *testing.T) {
	cases := []struct {
		name string
		res  *update.Result
		want []string
	}{
		{
			name: "update available",
			res: &update.Result{
				Current: "v0.5.0", Latest: "v0.6.0", HasUpdate: true, Comparable: true,
				Notes: "## 更新\n- 修复了安装卡住的问题", HTMLURL: "https://example.test/r/v0.6.0",
			},
			want: []string{"v0.5.0", "v0.6.0", "有新版本", "修复了安装卡住的问题", "https://example.test/r/v0.6.0"},
		},
		{
			name: "already latest",
			res:  &update.Result{Current: "v0.6.0", Latest: "v0.6.0", Comparable: true},
			want: []string{"已是最新版本", "v0.6.0"},
		},
		{
			name: "local dev build",
			res: &update.Result{
				Current: "dev", Latest: "v0.6.0", Comparable: false,
				Warning: "当前版本 \"dev\" 是本地构建，不是发布版本，无法判断是否有更新；最新发行版是 v0.6.0",
			},
			want: []string{"本地构建", "v0.6.0"},
		},
		{
			name: "running version ahead",
			res:  &update.Result{Current: "v0.9.0", Latest: "v0.6.0", Comparable: true, Warning: "当前版本 v0.9.0 高于 GitHub 上的最新发行版 v0.6.0"},
			want: []string{"高于", "v0.9.0"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			printUpdateCheck(&buf, tc.res)
			out := buf.String()
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestPrintUpdateCheckTruncatesLongNotes(t *testing.T) {
	notes := make([]string, 0, 60)
	for i := 0; i < 60; i++ {
		notes = append(notes, fmt.Sprintf("line-%02d", i))
	}
	notes[59] = "very-last-line"
	var buf bytes.Buffer
	printUpdateCheck(&buf, &update.Result{Current: "v0.5.0", Latest: "v0.6.0", HasUpdate: true, Comparable: true, Notes: strings.Join(notes, "\n")})
	out := buf.String()
	if !strings.Contains(out, "完整内容见发行页") {
		t.Errorf("long notes were not truncated:\n%s", out)
	}
	if strings.Contains(out, "very-last-line") {
		t.Error("truncation kept the last line it should have dropped")
	}
}

// TestWriteUpdateJSON: the JSON form must expose the documented field names.
func TestWriteUpdateJSON(t *testing.T) {
	res := &update.Result{
		Current: "v0.5.0", Latest: "v0.6.0", HasUpdate: true, Notes: "notes",
		Assets:     []update.Asset{{Name: "sis-windows-amd64.exe", URL: "https://example.test/a", Size: 42}},
		Comparable: true,
	}
	var buf bytes.Buffer
	if err := writeUpdateJSON(&buf, res); err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}
	for _, key := range []string{"current", "latest", "hasUpdate", "notes", "assets"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("JSON is missing key %q: %s", key, buf.String())
		}
	}
}
