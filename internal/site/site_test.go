package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

func sample() []*toollist.Catalog {
	return []*toollist.Catalog{
		{
			ID: "demo", Title: "演示清单", Audience: "测试用", Platform: "macos", Updated: "2026-11",
			Items: []toollist.Item{
				{Name: "Audacity", Role: "录音", Category: "音频", License: "oss", Why: "开源录音", Homepage: "https://www.audacityteam.org/"},
				{Name: "VLC", Role: "播放", Category: "视频", License: "oss", Why: "什么都能播", Homepage: "https://www.videolan.org/vlc/"},
			},
			Equivalences: []toollist.Equivalence{{
				From: []string{"Adobe Audition"}, To: toollist.To{Name: "Audacity", License: "oss", Homepage: "https://www.audacityteam.org/"},
				Why: "免费够用",
				Playbook: &toollist.Playbook{
					Summary:      "迁移",
					DataFidelity: "需要导出 WAV 分轨",
					Steps:        []toollist.Step{{Title: "导出", Detail: "导出 WAV"}},
				},
			}},
		},
	}
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	files, err := Generate(sample(), Options{OutDir: dir, Now: time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	// index + 1 页 + feed + robots + 404
	if len(files) != 5 {
		t.Fatalf("应生成 index + 1 页 + feed + robots + 404，got %v", files)
	}
	index, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), "演示清单") || !strings.Contains(string(index), "2 个软件") {
		t.Fatalf("索引页缺少标题或统计")
	}
	page, err := os.ReadFile(filepath.Join(dir, "demo.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Audacity", "开源", "Adobe Audition", "导出 WAV 分轨", "2026-11-21"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("清单页缺少 %q", want)
		}
	}
}

func TestGenerateEscapesContent(t *testing.T) {
	cats := sample()
	cats[0].Items[0].Name = `<script>alert(1)</script>`
	dir := t.TempDir()
	if _, err := Generate(cats, Options{OutDir: dir}); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "demo.html"))
	if strings.Contains(string(page), "<script>alert(1)</script>") {
		t.Fatal("清单内容必须被转义")
	}
	if !strings.Contains(string(page), "&lt;script&gt;") {
		t.Fatal("应当看到转义后的文本")
	}
}

// 清单 id 不能把文件写到输出目录之外。
func TestGenerateSanitizesID(t *testing.T) {
	cats := sample()
	cats[0].ID = "../evil"
	dir := t.TempDir()
	files, err := Generate(cats, Options{OutDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		rel, err := filepath.Rel(dir, f)
		if err != nil || strings.HasPrefix(rel, "..") {
			t.Fatalf("生成路径越界: %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "evil.html")); err == nil {
		t.Fatal("不应在上级目录生成文件")
	}
}

// 净化后同名的两份清单不能互相覆盖。
func TestGenerateHandlesCollision(t *testing.T) {
	a := sample()[0]
	b := sample()[0]
	a.ID = "a/b"
	b.ID = "a.b"
	dir := t.TempDir()
	files, err := Generate([]*toollist.Catalog{a, b}, Options{OutDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	// index + 2 页 + feed + robots + 404
	if len(files) != 6 {
		t.Fatalf("应生成 index + 2 页 + feed + robots + 404，got %v", files)
	}
	seen := map[string]bool{}
	for _, f := range files {
		if seen[f] {
			t.Fatalf("文件名重复: %s", f)
		}
		seen[f] = true
	}
}

func TestGenerateSitemapAndFeed(t *testing.T) {
	dir := t.TempDir()
	if _, err := Generate(sample(), Options{OutDir: dir, BaseURL: "https://example.com/catalog"}); err != nil {
		t.Fatal(err)
	}
	sm, err := os.ReadFile(filepath.Join(dir, "sitemap.xml"))
	if err != nil {
		t.Fatalf("应生成 sitemap: %v", err)
	}
	if !strings.Contains(string(sm), "https://example.com/catalog/demo.html") {
		t.Fatalf("sitemap 缺少清单位置: %s", sm)
	}
	feed, err := os.ReadFile(filepath.Join(dir, "feed.xml"))
	if err != nil {
		t.Fatalf("应生成 feed: %v", err)
	}
	if !strings.Contains(string(feed), "演示清单") || !strings.Contains(string(feed), "2026-11-01") {
		t.Fatalf("feed 内容不对: %s", feed)
	}
}

func TestGenerateCrossLinks(t *testing.T) {
	a := sample()[0]
	b := sample()[0]
	a.ID, a.Title = "one", "清单一"
	b.ID, b.Title = "two", "清单二"
	dir := t.TempDir()
	if _, err := Generate([]*toollist.Catalog{a, b}, Options{OutDir: dir}); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "one.html"))
	if !strings.Contains(string(page), "清单二") {
		t.Fatalf("应出现跨清单推荐: %s", page)
	}
}

func TestNoSitemapWithoutBaseURL(t *testing.T) {
	dir := t.TempDir()
	// 先放一个旧 sitemap，模拟"上次带 base-url 生成"的残留
	if err := os.WriteFile(filepath.Join(dir, "sitemap.xml"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(sample(), Options{OutDir: dir}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sitemap.xml")); err == nil {
		t.Fatal("没有 BaseURL 时应删除旧 sitemap")
	}
}

// 已存在的分享图应当在页面里保留 og:image，即使这次没带 --og-image。
func TestOGMetaKeptWhenImageExists(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "demo-og.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(sample(), Options{OutDir: dir, BaseURL: "https://example.com"}); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "demo.html"))
	if !strings.Contains(string(page), "og:image") {
		t.Fatal("图片存在时页面应保留 og:image")
	}
}

// 404 不输出 og/canonical，但要有 noindex 与绝对回链。
func Test404Head(t *testing.T) {
	dir := t.TempDir()
	if _, err := Generate(sample(), Options{OutDir: dir, BaseURL: "https://example.com/catalog"}); err != nil {
		t.Fatal(err)
	}
	nf, _ := os.ReadFile(filepath.Join(dir, "404.html"))
	body := string(nf)
	if strings.Contains(body, "og:image") || strings.Contains(body, "canonical") {
		t.Fatalf("404 不应有 og/canonical:\n%s", body)
	}
	if !strings.Contains(body, `content="noindex"`) {
		t.Fatal("404 应带 noindex")
	}
	if !strings.Contains(body, `https://example.com/catalog/index.html`) {
		t.Fatal("404 的回链应为绝对地址")
	}
}

// 只有一份清单时，不应出现"也出现在"（更不能推荐自己）。
func TestGenerateNoSelfCrossLink(t *testing.T) {
	dir := t.TempDir()
	if _, err := Generate(sample(), Options{OutDir: dir}); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "demo.html"))
	if strings.Contains(string(page), "也出现在") {
		t.Fatalf("单清单页不应有跨清单推荐:\n%s", page)
	}
}

// 清单 id 不能占用生成器自己的文件名。
func TestGenerateReservedNames(t *testing.T) {
	c := sample()[0]
	c.ID = "index"
	dir := t.TempDir()
	files, err := Generate([]*toollist.Catalog{c}, Options{OutDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	var idx, cat int
	for _, f := range files {
		switch filepath.Base(f) {
		case "index.html":
			idx++
		case "index-catalog.html":
			cat++
		}
	}
	if idx != 1 || cat != 1 {
		t.Fatalf("应同时有 index.html 与 index-catalog.html，got %v", files)
	}
}

// updated 里有特殊字符时，sitemap/feed 仍须是良构 XML。
func TestGenerateEscapesXML(t *testing.T) {
	c := sample()[0]
	c.Updated = `2026-11<&>`
	dir := t.TempDir()
	if _, err := Generate([]*toollist.Catalog{c}, Options{OutDir: dir, BaseURL: "https://example.com"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sitemap.xml", "feed.xml"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "<&>") {
			t.Fatalf("%s 未转义: %s", name, raw)
		}
		if !strings.Contains(string(raw), "&lt;&amp;&gt;") {
			t.Fatalf("%s 应含转义文本: %s", name, raw)
		}
	}
}

func TestGenerateRobotsAnd404(t *testing.T) {
	dir := t.TempDir()
	if _, err := Generate(sample(), Options{OutDir: dir, BaseURL: "https://example.com/catalog"}); err != nil {
		t.Fatal(err)
	}
	robots, err := os.ReadFile(filepath.Join(dir, "robots.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(robots), "Sitemap: https://example.com/catalog/sitemap.xml") {
		t.Fatalf("robots 缺少 sitemap: %s", robots)
	}
	nf, err := os.ReadFile(filepath.Join(dir, "404.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(nf), "页面不存在") || !strings.Contains(string(nf), "index.html") {
		t.Fatalf("404 页内容不对: %s", nf)
	}
}

func TestCatalogPageShowsHomepage(t *testing.T) {
	dir := t.TempDir()
	if _, err := Generate(sample(), Options{OutDir: dir, BaseURL: "https://example.com"}); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "demo.html"))
	body := string(page)
	if !strings.Contains(body, "官网 · audacityteam.org") {
		t.Fatalf("页面缺少官网链接（显示域名）：%s", body[:400])
	}
	if !strings.Contains(body, `rel="noopener noreferrer"`) {
		t.Fatal("官网链接缺少 rel=noopener noreferrer")
	}
}
