//go:build packedassets

package gui

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestMain 在跑 packedassets 测试之前先确认 assets.zip 不是旧的。
//
// 这个 zip 是构建产物，不进 git，由 `go run ./build/assetpack
// internal/gui/assets.zip` 生成。CI 在跑测试前会重新生成，所以 CI 不会踩到；
// 但本地改完界面忘了重新生成时，zip 里还是旧文件，xss_test 那类断言会报出
// 「命令面板会消失」「health.html 的 row() 没有转义」——**看起来像是界面出了
// XSS 回归，实际只是 zip 陈旧**。实测踩过一次：zip 是 12/16 的，而
// cmdk.js 与 health.html 在那之后改过。
//
// 与其让人去追一个不存在的 bug，不如在这里直接说是怎么回事。
func TestMain(m *testing.M) {
	if msg := staleAssetsZip(); msg != "" {
		os.Stderr.WriteString("\n" + msg + "\n\n")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// staleAssetsZip 返回空串表示 zip 是新的；否则返回给人看的说明。
func staleAssetsZip() string {
	const zipPath = "assets.zip"
	zi, err := os.Stat(zipPath)
	if err != nil {
		return "packedassets 测试需要 " + zipPath + "，但它不存在。\n" +
			"先运行：go run ./build/assetpack internal/gui/assets.zip"
	}

	newest := time.Time{}
	var newestName string
	walkErr := filepath.Walk("assets", func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if info.ModTime().After(newest) {
			newest = info.ModTime()
			newestName = p
		}
		return nil
	})
	if walkErr != nil {
		// 读不到源码目录就不做这个判断，让测试自己跑下去。
		return ""
	}
	if newest.IsZero() || !newest.After(zi.ModTime()) {
		return ""
	}

	return "assets.zip 是旧的：它比 assets/ 里最新的文件还早。\n" +
		"  zip    : " + zi.ModTime().Format("2006-01-02 15:04:05") + "\n" +
		"  最新源 : " + newestName + "  " + newest.Format("2006-01-02 15:04:05") + "\n\n" +
		"这会让 xss_test 之类的断言读到旧 HTML，报出「转义缺失」这类假故障。\n" +
		"先运行：go run ./build/assetpack internal/gui/assets.zip"
}
