package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// servingAsset is one file a fake release exposes both as metadata and as a
// downloadable body.
type servingAsset struct {
	name string
	body []byte
}

// newReleaseServer fakes GET /repos/o/r/releases/tags/{tag} plus the asset
// downloads it advertises. Only the canonical tag path is served, so callers
// passing the other "v" spelling exercise the fallback path.
func newReleaseServer(t *testing.T, tag string, assets []servingAsset, seen *http.Header, paths *[]string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var ts *httptest.Server

	mux.HandleFunc("/repos/o/r/releases/tags/"+tag, func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = r.Header.Clone()
		}
		if paths != nil {
			*paths = append(*paths, r.URL.Path)
		}
		type item struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		}
		var out struct {
			TagName string `json:"tag_name"`
			Assets  []item `json:"assets"`
		}
		out.TagName = tag
		for _, a := range assets {
			out.Assets = append(out.Assets, item{
				Name: a.name,
				URL:  ts.URL + "/assets/" + url.PathEscape(a.name),
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	})
	for _, a := range assets {
		a := a
		mux.HandleFunc("/assets/"+a.name, func(w http.ResponseWriter, r *http.Request) {
			if paths != nil {
				*paths = append(*paths, r.URL.Path)
			}
			_, _ = w.Write(a.body)
		})
	}

	ts = httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func sumsFor(name string, body []byte) []byte {
	return []byte(sha256Hex(body) + "  " + name + "\n")
}

func noPartFiles(t *testing.T, dir string) {
	t.Helper()
	parts, err := filepath.Glob(filepath.Join(dir, "*.part"))
	if err != nil {
		t.Fatalf("glob .part: %v", err)
	}
	if len(parts) != 0 {
		t.Errorf("leftover .part files: %v", parts)
	}
}

func TestDownloadSuccess(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "ghp_test")
	name := "SwiftInstall-1.2.3-arm64.dmg"
	dmg := bytes.Repeat([]byte("dmg-payload-"), 700)
	var seen http.Header
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: dmg},
		{name: "SHA256SUMS", body: sumsFor(name, dmg)},
	}, &seen, nil)

	dir := t.TempDir()
	res, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", dir)
	if err != nil {
		t.Fatalf("Download: %v", err)
	}

	wantPath := filepath.Join(dir, name)
	if res.Path != wantPath {
		t.Errorf("Path = %q, want %q", res.Path, wantPath)
	}
	if res.Version != "v1.2.3" || res.Asset != name {
		t.Errorf("Version/Asset = %q/%q", res.Version, res.Asset)
	}
	if res.SHA256 != sha256Hex(dmg) {
		t.Errorf("SHA256 = %q, want %q", res.SHA256, sha256Hex(dmg))
	}
	if !res.Verified {
		t.Error("Verified = false, want true")
	}
	got, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatalf("read downloaded file: %v", err)
	}
	if !bytes.Equal(got, dmg) {
		t.Error("downloaded bytes differ from source")
	}
	noPartFiles(t, dir)

	if auth := seen.Get("Authorization"); auth != "Bearer ghp_test" {
		t.Errorf("Authorization = %q, want Bearer token", auth)
	}
	if accept := seen.Get("Accept"); accept != "application/vnd.github+json" {
		t.Errorf("Accept = %q", accept)
	}
}

func TestDownloadChecksumMismatchDeletesFile(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	dmg := bytes.Repeat([]byte("payload"), 100)
	// A syntactically valid but wrong digest.
	badSums := []byte(strings.Repeat("0", 64) + "  " + name + "\n")
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: dmg},
		{name: "SHA256SUMS", body: badSums},
	}, nil, nil)

	dir := t.TempDir()
	_, err := Download(context.Background(), ts.URL, "o/r", "v1.2.3", "arm64", dir)
	if err == nil {
		t.Fatal("want SHA256 mismatch error, got nil")
	}
	if !strings.Contains(err.Error(), "SHA256 校验失败") {
		t.Errorf("error = %v, want SHA256 校验失败", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(statErr) {
		t.Errorf("mismatched dmg should be deleted, stat err = %v", statErr)
	}
	noPartFiles(t, dir)
}

func TestDownloadMissingDMGAssets(t *testing.T) {
	name := "sis-darwin-arm64"
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: []byte("cli binary")},
		{name: "SHA256SUMS", body: []byte("deadbeef\n")},
	}, nil, nil)

	_, err := Download(context.Background(), ts.URL, "o/r", "v1.2.3", "arm64", t.TempDir())
	if err == nil {
		t.Fatal("want error when no dmg asset exists, got nil")
	}
	for _, want := range []string{"SwiftInstall-", name, "SHA256SUMS"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want it to mention %q", err, want)
		}
	}
}

func TestDownloadMissingChecksumsAsset(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: []byte("payload")},
	}, nil, nil)

	dir := t.TempDir()
	_, err := Download(context.Background(), ts.URL, "o/r", "v1.2.3", "arm64", dir)
	if err == nil {
		t.Fatal("want error when SHA256SUMS is absent, got nil")
	}
	if !strings.Contains(err.Error(), "SHA256SUMS") {
		t.Errorf("error = %v, want SHA256SUMS", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(statErr) {
		t.Errorf("no file should be written without a manifest, stat err = %v", statErr)
	}
}

func TestDownloadMissingChecksumEntry(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: []byte("payload")},
		{name: "SHA256SUMS", body: sumsFor("some-other-file", []byte("x"))},
	}, nil, nil)

	dir := t.TempDir()
	_, err := Download(context.Background(), ts.URL, "o/r", "v1.2.3", "arm64", dir)
	if err == nil {
		t.Fatal("want error when the manifest has no entry, got nil")
	}
	if !strings.Contains(err.Error(), "没有") || !strings.Contains(err.Error(), name) {
		t.Errorf("error = %v, want a missing-entry message naming %s", err, name)
	}
	if _, statErr := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(statErr) {
		t.Errorf("file must not be kept unverified, stat err = %v", statErr)
	}
}

// TestDownloadTagWithAndWithoutV pins that the API tag lookup works whether the
// caller passes "v1.2.3" or "1.2.3", including when the server only knows the
// other spelling.
func TestDownloadTagWithAndWithoutV(t *testing.T) {
	for _, tc := range []struct {
		name      string
		canonical string
		input     string
	}{
		{"canonical v, input v", "v1.2.3", "v1.2.3"},
		{"canonical v, input plain", "v1.2.3", "1.2.3"},
		{"canonical plain, input plain", "1.2.3", "1.2.3"},
		{"canonical plain, input v", "1.2.3", "v1.2.3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assetName := "SwiftInstall-1.2.3-arm64.dmg"
			dmg := []byte("payload-" + tc.input)
			var paths []string
			ts := newReleaseServer(t, tc.canonical, []servingAsset{
				{name: assetName, body: dmg},
				{name: "SHA256SUMS", body: sumsFor(assetName, dmg)},
			}, nil, &paths)

			res, err := Download(context.Background(), ts.URL, "o/r", tc.input, "arm64", t.TempDir())
			if err != nil {
				t.Fatalf("Download(%q): %v", tc.input, err)
			}
			if res.Version != tc.canonical {
				t.Errorf("Version = %q, want canonical tag %q", res.Version, tc.canonical)
			}
			if len(paths) == 0 || !strings.Contains(paths[0], "/releases/tags/") {
				t.Errorf("first request paths = %v, want a tag lookup", paths)
			}
		})
	}
}

func TestDownloadAssetMatchIsCaseInsensitive(t *testing.T) {
	name := "SwiftInstall-1.2.3-ARM64.DMG"
	dmg := []byte("uppercase asset")
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: dmg},
		{name: "SHA256SUMS", body: sumsFor(name, dmg)},
	}, nil, nil)

	res, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", t.TempDir())
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if res.Asset != name || !res.Verified {
		t.Errorf("Asset/Verified = %q/%v, want %q/true", res.Asset, res.Verified, name)
	}
}

func TestDownloadDefaultDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	name := "SwiftInstall-1.2.3-amd64.dmg"
	dmg := []byte("intel dmg")
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: dmg},
		{name: "SHA256SUMS", body: sumsFor(name, dmg)},
	}, nil, nil)

	res, err := Download(context.Background(), ts.URL, "o/r", "v1.2.3", "amd64", "")
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	want := filepath.Join(home, "Downloads", name)
	if res.Path != want {
		t.Errorf("Path = %q, want %q", res.Path, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Errorf("downloaded file missing: %v", err)
	}
}

func TestDownloadRejectsBadArch(t *testing.T) {
	for _, arch := range []string{"", "386", "x86_64"} {
		if _, err := Download(context.Background(), "http://127.0.0.1:1", "o/r", "v1.0.0", arch, t.TempDir()); err == nil {
			t.Errorf("arch %q: want error, got nil", arch)
		}
	}
}

func TestLookupChecksum(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	sum := sha256Hex([]byte("payload"))
	manifest := strings.Join([]string{
		"# comment line",
		"",
		"not-a-hash  " + name,
		strings.ToUpper(sum) + " *./" + name,
	}, "\r\n")

	got, ok := lookupChecksum([]byte(manifest), name)
	if !ok {
		t.Fatal("lookupChecksum: want match, got none")
	}
	if got != sum {
		t.Errorf("lookupChecksum = %q, want %q", got, sum)
	}
	if _, ok := lookupChecksum([]byte(manifest), "other.dmg"); ok {
		t.Error("lookupChecksum matched an unrelated file")
	}
}

// TestDownloadResultJSONShape locks the wireshape consumed by `--format json`.
func TestDownloadResultJSONShape(t *testing.T) {
	b, err := json.Marshal(DownloadResult{
		Version: "v1.2.3", Path: "/tmp/x.dmg", Asset: "x.dmg", SHA256: "abc", Verified: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"version":"v1.2.3"`, `"path":"/tmp/x.dmg"`, `"asset":"x.dmg"`, `"sha256":"abc"`, `"verified":true`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("JSON %s missing %s", b, want)
		}
	}
}

func TestIsLoopbackHost(t *testing.T) {
	cases := map[string]bool{
		"localhost": true, "127.0.0.1": true, "::1": true,
		"8.8.8.8": false, "github.com": false, "": false,
	}
	for host, want := range cases {
		if got := isLoopbackHost(host); got != want {
			t.Errorf("isLoopbackHost(%q) = %v, want %v", host, got, want)
		}
	}
}

// 资产名来自远端，必须拒绝任何路径成分，否则会写到下载目录之外。
func TestDownloadRejectsPathTraversalAssetName(t *testing.T) {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()

	mux.HandleFunc("/repos/o/r/releases/tags/v1.0.0", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v1.0.0","assets":[
			{"name":"../SwiftInstall-evil-arm64.dmg","browser_download_url":"` + srv.URL + `/evil"},
			{"name":"SHA256SUMS","browser_download_url":"` + srv.URL + `/sums"}
		]}`))
	})
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("deadbeef  ../SwiftInstall-evil-arm64.dmg\n"))
	})

	dir := t.TempDir()
	_, err := Download(context.Background(), srv.URL, "o/r", "v1.0.0", "arm64", dir)
	if err == nil {
		t.Fatal("期望拒绝含路径分隔符的资产名")
	}
	if !strings.Contains(err.Error(), "不安全") {
		t.Fatalf("期望命中路径守卫（错误信息含\"不安全\"），实际: %v", err)
	}
	// 下载目录里不应出现任何文件
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("不应写出任何文件，got %v", entries)
	}
}

// newSelfContainedRelease 返回一个最小可用的假 release（JSON + SHA256SUMS + 资产体）。
func newSelfContainedRelease(t *testing.T, assetName string, body []byte) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var ts *httptest.Server
	ts = httptest.NewServer(mux)
	mux.HandleFunc("/repos/o/r/releases/tags/v1.0.0", func(w http.ResponseWriter, r *http.Request) {
		out := map[string]any{
			"tag_name": "v1.0.0",
			"assets": []map[string]string{
				{"name": assetName, "browser_download_url": ts.URL + "/a"},
				{"name": "SHA256SUMS", "browser_download_url": ts.URL + "/sums"},
			},
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(body) })
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sha256Hex(body) + "  " + assetName + "\n"))
	})
	return ts
}

// 目标文件已存在时不静默覆盖。
func TestDownloadRefusesOverwrite(t *testing.T) {
	body := []byte("new dmg payload")
	srv := newSelfContainedRelease(t, "SwiftInstall-1.0.0-arm64.dmg", body)
	defer srv.Close()

	dir := t.TempDir()
	existing := filepath.Join(dir, "SwiftInstall-1.0.0-arm64.dmg")
	if err := os.WriteFile(existing, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Download(context.Background(), srv.URL, "o/r", "v1.0.0", "arm64", dir)
	if err == nil || !strings.Contains(err.Error(), "已存在") {
		t.Fatalf("期望拒绝覆盖，got err=%v", err)
	}
	if b, _ := os.ReadFile(existing); string(b) != "old" {
		t.Fatalf("既有文件被改动: %q", b)
	}
}

// 超过体积上限要中止并清理。
func TestDownloadEnforcesMaxAssetBytes(t *testing.T) {
	old := maxAssetBytes
	maxAssetBytes = 8
	t.Cleanup(func() { maxAssetBytes = old })

	body := []byte("0123456789ABCDEF") // 16 字节 > 8
	srv := newSelfContainedRelease(t, "SwiftInstall-1.0.0-arm64.dmg", body)
	defer srv.Close()

	dir := t.TempDir()
	_, err := Download(context.Background(), srv.URL, "o/r", "v1.0.0", "arm64", dir)
	if err == nil || !strings.Contains(err.Error(), "最大体积") {
		t.Fatalf("期望体积上限报错，got err=%v", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("超限后不应留下文件，got %v", entries)
	}
}

// 服务端中途断开（Content-Length 大于实际字节）时必须清理 .part。
func TestDownloadInterruptedCleansPart(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	body := []byte("partial")
	mux := http.NewServeMux()
	var ts *httptest.Server
	mux.HandleFunc("/repos/o/r/releases/tags/v1.2.3", func(w http.ResponseWriter, r *http.Request) {
		var out struct {
			TagName string `json:"tag_name"`
			Assets  []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			} `json:"assets"`
		}
		out.TagName = "v1.2.3"
		out.Assets = append(out.Assets,
			struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			}{Name: name, URL: ts.URL + "/assets/" + name},
			struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			}{Name: "SHA256SUMS", URL: ts.URL + "/assets/SHA256SUMS"})
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/assets/"+name, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "5000")
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/assets/SHA256SUMS", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(sumsFor(name, body))
	})
	ts = httptest.NewServer(mux)
	defer ts.Close()

	dir := t.TempDir()
	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", dir)
	if err == nil || !strings.Contains(err.Error(), "写入") {
		t.Fatalf("中断应报写入失败（证明走到了 io.Copy 失败分支），got %v", err)
	}
	noPartFiles(t, dir)
	if _, statErr := os.Stat(filepath.Join(dir, name)); statErr == nil {
		t.Fatal("中断后不应留下成品文件")
	}
}

// 下载目录不可创建时，报错要指向目录本身。
func TestDownloadUnwritableDir(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	body := []byte("dmg-bytes")
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: body},
		{name: "SHA256SUMS", body: sumsFor(name, body)},
	}, nil, nil)

	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", filepath.Join(blocker, "sub"))
	if err == nil || !strings.Contains(err.Error(), "创建下载目录") {
		t.Fatalf("应在创建目录处失败，got %v", err)
	}
}

// 下载地址重定向到非 https 时拒绝，避免把可执行产物从明文地址取下来。
func TestDownloadRejectsHTTPRedirect(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	body := []byte("dmg-bytes")
	mux := http.NewServeMux()
	var ts *httptest.Server
	mux.HandleFunc("/repos/o/r/releases/tags/v1.2.3", func(w http.ResponseWriter, r *http.Request) {
		var out struct {
			TagName string `json:"tag_name"`
			Assets  []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			} `json:"assets"`
		}
		out.TagName = "v1.2.3"
		out.Assets = append(out.Assets,
			struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			}{Name: name, URL: ts.URL + "/assets/" + name},
			struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			}{Name: "SHA256SUMS", URL: ts.URL + "/assets/SHA256SUMS"})
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/assets/"+name, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://198.51.100.1/x.dmg", http.StatusFound)
	})
	mux.HandleFunc("/assets/SHA256SUMS", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(sumsFor(name, body))
	})
	ts = httptest.NewServer(mux)
	defer ts.Close()

	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "非 https") {
		t.Fatalf("应拒绝非 https 重定向，got %v", err)
	}
}

// 同版本有两个匹配的 dmg 时不能猜，必须报错。
func TestDownloadAmbiguousAssets(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	alt := "SwiftInstall-1.2.3-arm64-extra-arm64.dmg"
	body := []byte("dmg-bytes")
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: body},
		{name: alt, body: body},
		{name: "SHA256SUMS", body: sumsFor(name, body)},
	}, nil, nil)

	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "无法确定") {
		t.Fatalf("同名候选应报错，got %v", err)
	}
}

// dlServer 构造一个只服务单个 tag 的假 release；asset/sums 的具体响应由调用方决定。
func dlServer(t *testing.T, tag, assetName string, asset, sums http.HandlerFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var ts *httptest.Server
	mux.HandleFunc("/repos/o/r/releases/tags/"+tag, func(w http.ResponseWriter, r *http.Request) {
		var out struct {
			TagName string `json:"tag_name"`
			Assets  []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			} `json:"assets"`
		}
		out.TagName = tag
		assetURL := ""
		if asset != nil {
			assetURL = ts.URL + "/assets/" + assetName
		}
		out.Assets = append(out.Assets,
			struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			}{Name: assetName, URL: assetURL},
			struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			}{Name: "SHA256SUMS", URL: ts.URL + "/assets/SHA256SUMS"})
		_ = json.NewEncoder(w).Encode(out)
	})
	if asset != nil {
		mux.HandleFunc("/assets/"+assetName, asset)
	}
	mux.HandleFunc("/assets/SHA256SUMS", sums)
	ts = httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

// 资产返回 500：报错、不落盘（否则会把错误页当成 dmg 存下来）。
func TestDownloadAssetHTTPError(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	ts := dlServer(t, "v1.2.3", name,
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("boom"))
		},
		func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(sumsFor(name, []byte("x"))) })

	dir := t.TempDir()
	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", dir)
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("应报 HTTP 500，got %v", err)
	}
	noPartFiles(t, dir)
	if _, statErr := os.Stat(filepath.Join(dir, name)); statErr == nil {
		t.Fatal("错误响应不应落盘")
	}
}

// SHA256SUMS 下载失败：必须在下载 dmg 之前就失败。
func TestDownloadChecksumsHTTPError(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	var assetHits int
	ts := dlServer(t, "v1.2.3", name,
		func(w http.ResponseWriter, r *http.Request) {
			assetHits++
			_, _ = w.Write([]byte("dmg"))
		},
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("nope"))
		})

	dir := t.TempDir()
	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", dir)
	if err == nil || !strings.Contains(err.Error(), "下载 SHA256SUMS 失败") {
		t.Fatalf("应报校验和下载失败，got %v", err)
	}
	if assetHits != 0 {
		t.Fatalf("校验和拿不到时不应下载资产，实际请求了 %d 次", assetHits)
	}
	noPartFiles(t, dir)
}

// browser_download_url 为空时给可读错误，而不是 "unsupported protocol"。
func TestDownloadEmptyAssetURL(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	ts := dlServer(t, "v1.2.3", name, nil,
		func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(sumsFor(name, []byte("x"))) })

	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "缺少下载地址") {
		t.Fatalf("应报缺少下载地址，got %v", err)
	}
}

// 用户按下 Ctrl+C（ctx 取消）时：报写入失败、清理 .part。
func TestDownloadContextCanceledCleansPart(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	body := bytes.Repeat([]byte("x"), 64*1024)
	started := make(chan struct{})
	ts := dlServer(t, "v1.2.3", name,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "10485760")
			_, _ = w.Write(body)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			close(started) // 客户端已经开始读 body，此时再取消才算"写入中途"
			<-r.Context().Done()
		},
		func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(sumsFor(name, body)) })

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		// 等客户端读完响应头、进入 io.Copy，才能命中"写入中途取消"这条分支。
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()
	dir := t.TempDir()
	_, err := Download(ctx, ts.URL, "o/r", "1.2.3", "arm64", dir)
	if err == nil || !strings.Contains(err.Error(), "写入") {
		t.Fatalf("取消应报写入失败，got %v", err)
	}
	noPartFiles(t, dir)
}

// 校验和文件超过 maxManifestBytes 时拒绝，防止内存放大。
func TestDownloadChecksumsTooLarge(t *testing.T) {
	name := "SwiftInstall-1.2.3-arm64.dmg"
	ts := dlServer(t, "v1.2.3", name,
		func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("dmg")) },
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(bytes.Repeat([]byte("a"), maxManifestBytes+1024))
		})
	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "上限") {
		t.Fatalf("应拒绝超大校验和文件，got %v", err)
	}
}

// 非回环 http 的 API 地址必须拒绝（TestDownloadRejectsBadArch 用的是回环，绕过了这条）。
func TestDownloadRejectsNonHTTPSAPIBase(t *testing.T) {
	_, err := Download(context.Background(), "http://example.com", "o/r", "1.2.3", "arm64", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "必须是 https") {
		t.Fatalf("应拒绝非 https API 地址，got %v", err)
	}
}

// 目录已存在但不可写：命中"创建临时文件"分支，且不留 .part。
func TestDownloadUnwritableExistingDir(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root 无视目录权限")
	}
	name := "SwiftInstall-1.2.3-arm64.dmg"
	body := []byte("dmg-bytes")
	ts := newReleaseServer(t, "v1.2.3", []servingAsset{
		{name: name, body: body},
		{name: "SHA256SUMS", body: sumsFor(name, body)},
	}, nil, nil)

	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", dir)
	if err == nil || !strings.Contains(err.Error(), "创建临时文件") {
		t.Fatalf("应报创建临时文件失败，got %v", err)
	}
	noPartFiles(t, dir)
}

// release 响应不是 JSON 时给出可读错误，而不是把解析错误抛给用户。
func TestDownloadInvalidReleaseJSON(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/releases/tags/v1.2.3", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>not json</html>"))
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	_, err := Download(context.Background(), ts.URL, "o/r", "1.2.3", "arm64", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "解析") {
		t.Fatalf("应报解析失败，got %v", err)
	}
}
