package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func applyOpts(apiURL, current, target, downloadDir string) Options {
	return Options{
		CurrentVersion:  current,
		APIURL:          apiURL,
		Timeout:         5 * time.Second,
		DownloadTimeout: 5 * time.Second,
		GOOS:            "windows",
		GOARCH:          "amd64",
		ExecutablePath:  target,
		DownloadDir:     downloadDir,
	}
}

// TestApplyEndToEnd exercises the flow the CLI and the GUI use: a fake release
// says v0.6.0 is available, its asset and SHA256SUMS are served locally, and a
// stand-in executable is replaced. It proves the check, the download, the
// checksum gate, the staging copy and the swap work together.
func TestApplyEndToEnd(t *testing.T) {
	work := t.TempDir()
	target := writeFile(t, work, "sis.exe", []byte("MZ-old-build"))
	stale := writeFile(t, work, "sis.exe.old-20250101-000000", []byte("MZ-ancient"))

	newBytes := exeContent("new-build")
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": newBytes})
	ts := fakeReleaseServer(t, "v0.6.0", "## 更新\n- 新版本", files)

	opts := applyOpts(apiURLOf(ts), "v0.5.0", target, filepath.Join(work, "updates"))
	res, err := Check(context.Background(), opts)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !res.HasUpdate {
		t.Fatal("HasUpdate = false, want true")
	}

	report, err := Apply(context.Background(), opts, res)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if report == nil {
		t.Fatal("Apply returned nil report")
	}

	// The new build is installed at the original path.
	if got := readFile(t, target); got != string(newBytes) {
		t.Errorf("target content = %q, want the downloaded build", got)
	}
	if report.Previous != "v0.5.0" || report.Latest != "v0.6.0" {
		t.Errorf("report previous/latest = %q/%q", report.Previous, report.Latest)
	}
	// executable() 会把路径解析成真实文件：换文件要换真正那个文件，不是链接。
	// 而 t.TempDir() 在有些环境（%TEMP% 本身是 junction，GitHub 的 Windows
	// runner 就是这样）返回的是链接路径。两边都要先解析再比。
	wantTarget := target
	if real, e := filepath.EvalSymlinks(target); e == nil {
		wantTarget = real
	}
	if report.Target != wantTarget {
		t.Errorf("report target = %q, want %q", report.Target, wantTarget)
	}
	if report.Asset != "sis-windows-amd64.exe" {
		t.Errorf("report asset = %q", report.Asset)
	}
	if report.Size != int64(len(newBytes)) {
		t.Errorf("report size = %d, want %d", report.Size, len(newBytes))
	}
	if !report.RestartRequired {
		t.Error("RestartRequired = false, want true")
	}

	// The previous build is kept under a .old- name, and nothing else is left.
	if report.OldPath == "" {
		t.Fatal("report.OldPath is empty")
	}
	if got := readFile(t, report.OldPath); got != "MZ-old-build" {
		t.Errorf("backup content = %q, want the old build", got)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale backup from an earlier run was not cleaned up (err=%v)", err)
	}
	for _, name := range listDir(t, work) {
		if strings.Contains(name, ".new-") {
			t.Errorf("staging file left behind: %s", name)
		}
	}

	// The verified download stays in the updates directory for inspection.
	if report.Downloaded == "" {
		t.Fatal("report.Downloaded is empty")
	}
	if got := readFile(t, report.Downloaded); got != string(newBytes) {
		t.Errorf("downloaded file content = %q", got)
	}
	if !strings.HasPrefix(report.Downloaded, filepath.Join(work, "updates")) {
		t.Errorf("download went to %q, want inside the updates dir", report.Downloaded)
	}
}

// TestApplyDesktopBuildPicksDesktopAsset: replacing the windowed binary with the
// console build would leave `sis app` without a window, so the asset must match
// which executable is running.
func TestApplyDesktopBuildPicksDesktopAsset(t *testing.T) {
	work := t.TempDir()
	target := writeFile(t, work, "sis-desktop-windows-amd64.exe", []byte("MZ-old-desktop"))
	files := withChecksums(map[string][]byte{
		"sis-windows-amd64.exe":         exeContent("cli-new"),
		"sis-desktop-windows-amd64.exe": exeContent("desktop-new"),
	})
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	opts := applyOpts(apiURLOf(ts), "v0.5.0", target, filepath.Join(work, "updates"))
	res, err := Check(context.Background(), opts)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	report, err := Apply(context.Background(), opts, res)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if report.Asset != "sis-desktop-windows-amd64.exe" {
		t.Errorf("asset = %q, want the desktop artifact", report.Asset)
	}
	if got := readFile(t, target); got != string(exeContent("desktop-new")) {
		t.Errorf("target content = %q", got)
	}
}

// TestApplyRefusesChecksumMismatch is the gate that must never be skipped.
func TestApplyRefusesChecksumMismatch(t *testing.T) {
	work := t.TempDir()
	target := writeFile(t, work, "sis.exe", []byte("MZ-old-build"))
	files := map[string][]byte{
		"sis-windows-amd64.exe": exeContent("tampered"),
		ChecksumAssetName:       []byte(strings.Repeat("0", 64) + "  sis-windows-amd64.exe\n"),
	}
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	opts := applyOpts(apiURLOf(ts), "v0.5.0", target, filepath.Join(work, "updates"))
	res, err := Check(context.Background(), opts)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	report, err := Apply(context.Background(), opts, res)
	if err == nil {
		t.Fatalf("Apply = %+v, want refusal on checksum mismatch", report)
	}
	if !strings.Contains(err.Error(), "SHA256 校验失败") {
		t.Errorf("error = %q, want a checksum refusal", err)
	}
	if got := readFile(t, target); got != "MZ-old-build" {
		t.Errorf("target was modified despite the refusal: %q", got)
	}
	for _, name := range listDir(t, work) {
		if strings.Contains(name, ".old-") || strings.Contains(name, ".new-") {
			t.Errorf("swap artifacts created despite the refusal: %s", name)
		}
	}
}

func TestApplyRefusesNonExecutableDownload(t *testing.T) {
	work := t.TempDir()
	target := writeFile(t, work, "sis.exe", []byte("MZ-old-build"))
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": []byte("PK\x03\x04zip")})
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	opts := applyOpts(apiURLOf(ts), "v0.5.0", target, filepath.Join(work, "updates"))
	res, err := Check(context.Background(), opts)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if _, err := Apply(context.Background(), opts, res); err == nil {
		t.Fatal("Apply accepted a zip archive as the new executable")
	} else if !strings.Contains(err.Error(), "不是可执行程序") {
		t.Errorf("error = %q, want an executable-format refusal", err)
	}
	if got := readFile(t, target); got != "MZ-old-build" {
		t.Errorf("target changed: %q", got)
	}
}

func TestApplyRequiresChecksumsInRelease(t *testing.T) {
	work := t.TempDir()
	target := writeFile(t, work, "sis.exe", []byte("MZ-old-build"))
	files := map[string][]byte{"sis-windows-amd64.exe": exeContent("new")}
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	opts := applyOpts(apiURLOf(ts), "v0.5.0", target, filepath.Join(work, "updates"))
	res, err := Check(context.Background(), opts)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if _, err := Apply(context.Background(), opts, res); err == nil {
		t.Fatal("Apply installed a build with no checksum file")
	} else if !strings.Contains(err.Error(), "SHA256SUMS") {
		t.Errorf("error = %q, want it to name the missing checksum file", err)
	}
	if got := readFile(t, target); got != "MZ-old-build" {
		t.Errorf("target changed: %q", got)
	}
}

func TestApplyRequiresPlatformAsset(t *testing.T) {
	work := t.TempDir()
	target := writeFile(t, work, "sis.exe", []byte("MZ-old-build"))
	files := withChecksums(map[string][]byte{"sis-darwin-arm64": exeContent("mac")})
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	opts := applyOpts(apiURLOf(ts), "v0.5.0", target, filepath.Join(work, "updates"))
	res, err := Check(context.Background(), opts)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if _, err := Apply(context.Background(), opts, res); err == nil {
		t.Fatal("Apply installed without a matching executable asset")
	} else if !strings.Contains(err.Error(), "没有适用于") {
		t.Errorf("error = %q", err)
	}
	if got := readFile(t, target); got != "MZ-old-build" {
		t.Errorf("target changed: %q", got)
	}
}

// TestDownloadDirDefaultMatchesTheDocumentedLocation: the task and the docs say
// downloads go to %LOCALAPPDATA%\sis\updates on Windows, which is exactly what
// os.UserCacheDir resolves to.
func TestDownloadDirDefaultMatchesTheDocumentedLocation(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-specific path")
	}
	want := filepath.Join(os.Getenv("LOCALAPPDATA"), "sis", "updates")
	if got := (Options{}).downloadDir(); got != want {
		t.Errorf("downloadDir() = %q, want %q", got, want)
	}
}

func TestApplyRejectsWhenNoUpdate(t *testing.T) {
	work := t.TempDir()
	target := writeFile(t, work, "sis.exe", []byte("MZ-current"))
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": exeContent("current")})
	ts := fakeReleaseServer(t, "v0.5.0", "", files)

	opts := applyOpts(apiURLOf(ts), "v0.5.0", target, filepath.Join(work, "updates"))
	res, err := Check(context.Background(), opts)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if _, err := Apply(context.Background(), opts, res); err == nil {
		t.Fatal("Apply ran when there was nothing to install")
	} else if !strings.Contains(err.Error(), "无需升级") {
		t.Errorf("error = %q", err)
	}
}

func TestApplyRejectsDevBuild(t *testing.T) {
	res := &Result{
		Current:    "dev",
		Latest:     "v0.6.0",
		Comparable: false,
		Warning:    "当前版本 \"dev\" 是本地构建",
	}
	if _, err := Apply(context.Background(), Options{}, res); err == nil {
		t.Fatal("Apply upgraded a local dev build")
	} else if !strings.Contains(err.Error(), "本地构建") {
		t.Errorf("error = %q", err)
	}
}

// TestApplyKeepsWorkingProgramWhenSwapFails: the swap itself fails after the
// download and checks pass. The old program must still be installed and no
// staging file may be left behind.
func TestApplyKeepsWorkingProgramWhenSwapFails(t *testing.T) {
	work := t.TempDir()
	target := writeFile(t, work, "sis.exe", []byte("MZ-old-build"))

	newBytes := exeContent("new-build")
	files := withChecksums(map[string][]byte{"sis-windows-amd64.exe": newBytes})
	ts := fakeReleaseServer(t, "v0.6.0", "", files)

	opts := applyOpts(apiURLOf(ts), "v0.5.0", target, filepath.Join(work, "updates"))
	res, err := Check(context.Background(), opts)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}

	calls := 0
	orig := renameFile
	renameFile = func(oldpath, newpath string) error {
		calls++
		if calls == 2 {
			return errors.New("模拟：目标文件被占用")
		}
		return orig(oldpath, newpath)
	}
	t.Cleanup(func() { renameFile = orig })

	if _, err := Apply(context.Background(), opts, res); err == nil {
		t.Fatal("Apply succeeded despite the swap failing")
	} else if !strings.Contains(err.Error(), "原程序已恢复") {
		t.Errorf("error = %q, want it to say the old program was restored", err)
	}
	if got := readFile(t, target); got != "MZ-old-build" {
		t.Errorf("target content = %q, want the old build", got)
	}
	for _, name := range listDir(t, work) {
		if strings.Contains(name, ".old-") || strings.Contains(name, ".new-") {
			t.Errorf("leftover after failed swap: %s", name)
		}
	}
}
