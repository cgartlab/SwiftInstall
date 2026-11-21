package site

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

// OGOptions 控制分享图生成。
type OGOptions struct {
	OutDir     string
	ChromePath string // 为空则自动探测
	BaseURL    string
}

// FindChrome 依次查环境变量、PATH、macOS 常见安装路径。
func FindChrome() (string, error) {
	if p := strings.TrimSpace(os.Getenv("SIS_CHROME")); p != "" {
		st, err := os.Stat(p)
		switch {
		case err != nil:
			return "", fmt.Errorf("SIS_CHROME 指向的文件不存在: %s", p)
		case st.IsDir():
			return "", fmt.Errorf("SIS_CHROME 指向的是目录，不是可执行文件: %s", p)
		}
		return p, nil
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	mac := []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
	}
	for _, p := range mac {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("找不到 Chrome/Chromium；可用 --chrome 或 SIS_CHROME 指定")
}

// OGImage 为一份清单渲染 1200×630 的分享图，返回 PNG 路径。
func OGImage(c *toollist.Catalog, opt OGOptions) (string, error) {
	chrome := opt.ChromePath
	if chrome == "" {
		var err error
		chrome, err = FindChrome()
		if err != nil {
			return "", err
		}
	}
	if opt.OutDir == "" {
		return "", fmt.Errorf("缺少输出目录")
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return "", err
	}

	name := safeName(c.ID)
	htmlPath := filepath.Join(opt.OutDir, name+".og.html")
	pngPath := filepath.Join(opt.OutDir, name+"-og.png")
	if err := writeFile(htmlPath, ogHTML(c)); err != nil {
		return "", err
	}

	return renderPNG(chrome, htmlPath, pngPath)
}

func ogHTML(c *toollist.Catalog) string {
	items := c.Items
	if len(items) > 6 {
		items = items[:6]
	}
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><style>`)
	b.WriteString(ogCSS)
	b.WriteString(`</style></head><body><div class="card">`)
	fmt.Fprintf(&b, `<div class="brand">SwiftInstall</div><h1>%s</h1><p class="aud">%s</p>`,
		templateEscape(c.Title), templateEscape(c.Audience))
	b.WriteString(`<ul>`)
	for _, it := range items {
		fmt.Fprintf(&b, `<li><b>%s</b><span>%s</span></li>`, templateEscape(it.Name), templateEscape(it.Role))
	}
	b.WriteString(`</ul>`)
	fmt.Fprintf(&b, `<p class="meta">%d 个免费 / 开源软件 · %d 组平替 · 每条附官网 · 更新于 %s</p>`,
		len(c.Items), len(c.Equivalences), templateEscape(c.Updated))
	b.WriteString(`</div></body></html>`)
	return b.String()
}

const ogCSS = `
*{box-sizing:border-box;margin:0}
body{width:1200px;height:630px;background:#f8f5f0;color:#26231f;
 font:16px/1.6 -apple-system,BlinkMacSystemFont,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif}
.card{width:1200px;height:630px;padding:64px 72px;display:flex;flex-direction:column;gap:16px}
.brand{font-size:18px;font-weight:600;color:#4f7355;letter-spacing:.02em}
h1{font-size:56px;line-height:1.18;letter-spacing:-.02em;max-width:1050px;flex:0 0 auto;
 display:-webkit-box;-webkit-line-clamp:3;-webkit-box-orient:vertical;overflow:hidden}
.aud{font-size:24px;color:#6f6a62}
ul{list-style:none;padding:0;margin-top:16px;display:flex;flex-wrap:wrap;gap:12px 28px;overflow:hidden}
li{font-size:20px;display:flex;gap:8px;align-items:baseline}
li span{color:#6f6a62;font-size:17px}
.meta{margin-top:auto;font-size:18px;color:#6f6a62}
`

func templateEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	return r.Replace(s)
}

// OGIndexImage 渲染站点索引页的分享图（此前索引页引用了从不生成的 index-og.png）。
func OGIndexImage(catalogs []*toollist.Catalog, opt OGOptions) (string, error) {
	chrome := opt.ChromePath
	if chrome == "" {
		var err error
		chrome, err = FindChrome()
		if err != nil {
			return "", err
		}
	}
	if opt.OutDir == "" {
		return "", fmt.Errorf("缺少输出目录")
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return "", err
	}
	htmlPath := filepath.Join(opt.OutDir, "index.og.html")
	pngPath := filepath.Join(opt.OutDir, "index-og.png")
	if err := writeFile(htmlPath, ogIndexHTML(catalogs)); err != nil {
		return "", err
	}
	return renderPNG(chrome, htmlPath, pngPath)
}

func ogIndexHTML(catalogs []*toollist.Catalog) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><style>`)
	b.WriteString(ogCSS)
	b.WriteString(`</style></head><body><div class="card">`)
	b.WriteString(`<div class="brand">SwiftInstall</div><h1>免费与开源的<br>Mac / Windows 软件清单</h1>`)
	b.WriteString(`<p class="aud">只收免费或开源、免费版够用的工具；平替带迁移指导</p><ul>`)
	n := 0
	for _, c := range catalogs {
		if c == nil || n >= 6 {
			continue
		}
		n++
		fmt.Fprintf(&b, `<li><b>%s</b><span>%d 个软件</span></li>`, templateEscape(c.Title), len(c.Items))
	}
	b.WriteString(`</ul>`)
	fmt.Fprintf(&b, `<p class="meta">%d 份清单 · 每条附官网 · 本地可核验 · 开源</p>`, len(catalogs))
	b.WriteString(`</div></body></html>`)
	return b.String()
}

// renderPNG 把 HTML 渲染成 PNG 并清理中间文件。
func renderPNG(chrome, htmlPath, pngPath string) (string, error) {
	absHTML, err := filepath.Abs(htmlPath)
	if err != nil {
		return "", err
	}
	if fi, err := os.Lstat(pngPath); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%s 是符号链接，拒绝写入", pngPath)
	}
	fileURL := (&url.URL{Scheme: "file", Path: filepath.ToSlash(absHTML)}).String()
	cmd := exec.Command(chrome,
		"--headless", "--disable-gpu", "--hide-scrollbars", "--no-sandbox",
		"--force-device-scale-factor=1",
		"--window-size=1200,630",
		"--screenshot="+pngPath,
		fileURL,
	)
	defer os.Remove(htmlPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("Chrome 渲染失败: %v: %s", err, strings.TrimSpace(string(out)))
	}
	if st, err := os.Stat(pngPath); err != nil || st.Size() == 0 {
		return "", fmt.Errorf("渲染后没有生成图片: %s", pngPath)
	}
	return pngPath, nil
}
