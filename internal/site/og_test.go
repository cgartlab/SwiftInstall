package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

func TestOGHTMLEscapes(t *testing.T) {
	c := &toollist.Catalog{
		ID: "x", Title: `<script>alert(1)</script>`, Audience: `"quoted"`, Updated: "2026-11",
		Items: []toollist.Item{{Name: "A&B", Role: "<r>"}},
	}
	html := ogHTML(c)
	if strings.Contains(html, "<script>alert(1)</script>") {
		t.Fatal("标题必须被转义")
	}
	if !strings.Contains(html, "&lt;script&gt;") || !strings.Contains(html, "A&amp;B") {
		t.Fatalf("转义结果不对: %s", html)
	}
}

func TestFindChromeInvalidOverride(t *testing.T) {
	t.Setenv("SIS_CHROME", "/definitely/not/here")
	if _, err := FindChrome(); err == nil {
		t.Fatal("无效的 SIS_CHROME 应当报错")
	}
}

// 渲染依赖本机 Chrome；没有就跳过，不算失败。
func TestOGImageRender(t *testing.T) {
	chrome, err := FindChrome()
	if err != nil {
		t.Skip("本机没有 Chrome/Chromium，跳过渲染测试")
	}
	c := &toollist.Catalog{ID: "og", Title: "分享图", Audience: "测试", Updated: "2026-11"}
	out := t.TempDir()
	png, err := OGImage(c, OGOptions{OutDir: out, ChromePath: chrome})
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(png)
	if err != nil || st.Size() < 1000 {
		t.Fatalf("图片异常: %v size=%d", err, st.Size())
	}
}

// 索引页也有分享图，否则 index.html 会引用一个不存在的文件。
func TestOGIndexImage(t *testing.T) {
	chrome, err := FindChrome()
	if err != nil {
		t.Skip("本机没有 Chrome/Chromium，跳过渲染测试")
	}
	cats := sample()
	out := t.TempDir()
	png, err := OGIndexImage(cats, OGOptions{OutDir: out, ChromePath: chrome})
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(png)
	if err != nil || st.Size() < 1000 {
		t.Fatalf("索引分享图异常: %v size=%d", err, st.Size())
	}
	if filepath.Base(png) != "index-og.png" {
		t.Fatalf("文件名应为 index-og.png，got %s", png)
	}
}

// 长标题不能把统计行挤出画布：至少保证 HTML 里有 clamp 规则。
func TestOGHTMLLongTitleClamped(t *testing.T) {
	html := ogHTML(&toollist.Catalog{ID: "x", Title: strings.Repeat("很长的标题", 30), Updated: "2026-11"})
	if !strings.Contains(html, "-webkit-line-clamp:3") {
		t.Fatal("缺少标题行数限制，长标题会裁掉底部统计")
	}
}
