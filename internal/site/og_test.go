package site

import (
	"os"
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
