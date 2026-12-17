//go:build packedassets

package gui

import (
	"archive/zip"
	"hash/crc32"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestMain 在跑 packedassets 测试之前先确认 assets.zip 与 assets/ 的内容一致。
//
// 这个 zip 是构建产物，不进 git，由 `go run ./build/assetpack
// internal/gui/assets.zip` 生成。CI 在跑测试前会重新生成，所以 CI 不会踩到；
// 但本地改完界面忘了重新生成时，zip 里还是旧文件，xss_test 那类断言会报出
// 「命令面板会消失」「health.html 的 row() 没有转义」——**看起来像是界面出了
// XSS 回归，实际只是 zip 陈旧**。实测踩过一次。
//
// 判定用内容（zip 条目名 + CRC32），不用 mtime：mtime 会把「把文件重写成 LF」
// 这种内容没变的操作也算成陈旧，实测也踩过一次——129 个文件统一换行尾之后，
// zip 明明还是对的，守卫却报了错。
func TestMain(m *testing.M) {
	if msg := staleAssetsZip(); msg != "" {
		os.Stderr.WriteString("\n" + msg + "\n\n")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// staleAssetsZip 返回空串表示 zip 与源目录内容一致；否则返回给人看的说明。
func staleAssetsZip() string {
	const zipPath = "assets.zip"
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "packedassets 测试需要 " + zipPath + "，但它不存在或读不了（" + err.Error() + "）。\n" +
			"先运行：go run ./build/assetpack internal/gui/assets.zip"
	}
	defer zr.Close()

	packed := map[string]uint32{}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		packed[f.Name] = f.CRC32
	}

	want, walkErr := sourceAssets()
	if walkErr != nil {
		// 读不到源码目录就不做这个判断，让测试自己跑下去。
		return ""
	}

	var missing, differing []string
	for name, sum := range want {
		got, ok := packed[name]
		if !ok {
			missing = append(missing, name)
			continue
		}
		if got != sum {
			differing = append(differing, name)
		}
	}
	var extra []string
	for name := range packed {
		if _, ok := want[name]; !ok {
			extra = append(extra, name)
		}
	}

	if len(missing) == 0 && len(differing) == 0 && len(extra) == 0 {
		return ""
	}

	sort.Strings(missing)
	sort.Strings(differing)
	sort.Strings(extra)
	var b strings.Builder
	b.WriteString("assets.zip 与 assets/ 的内容不一致——先重新生成再跑测试：\n")
	b.WriteString("  go run ./build/assetpack internal/gui/assets.zip\n")
	if len(missing) > 0 {
		b.WriteString("\n  zip 里缺少（源目录有）：\n    " + strings.Join(head(missing, 8), "\n    ") + "\n")
	}
	if len(differing) > 0 {
		b.WriteString("\n  zip 里是旧内容（源目录改过）：\n    " + strings.Join(head(differing, 8), "\n    ") + "\n")
	}
	if len(extra) > 0 {
		b.WriteString("\n  zip 里多出（源目录已删）：\n    " + strings.Join(head(extra, 8), "\n    ") + "\n")
	}
	b.WriteString("\n否则 xss_test 之类的断言会读到旧 HTML，报出「转义缺失」这类假故障。")
	return b.String()
}

// sourceAssets 复刻 build/assetpack 的收录规则：跳过 . 与 _ 开头的名字，
// 条目名用相对路径 + 正斜杠。返回 名字 → CRC32。
func sourceAssets() (map[string]uint32, error) {
	const dir = "assets"
	out := map[string]uint32{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != dir && (strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_")) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		// zip 条目名带 "assets/" 前缀（见 build/assetpack 的 "assets/" + n），
		// 这里用同一套键，两边才能直接比。
		out["assets/"+filepath.ToSlash(rel)] = crc32.ChecksumIEEE(data)
		return nil
	})
	return out, err
}

func head(xs []string, n int) []string {
	if len(xs) <= n {
		return xs
	}
	return append(xs[:n], "…")
}
