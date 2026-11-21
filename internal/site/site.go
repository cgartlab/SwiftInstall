// Package site 把内置清单渲染成不依赖 JS 的静态 HTML，用于分享与 SEO。
package site

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

// catalogPage 是索引页上的一张卡片。
type catalogPage struct {
	ID, Title, Audience, Platform string
	Items, Equivs, Playbooks      int
	Updated                       string
}

// Options 控制生成的站点内容。
type Options struct {
	OutDir   string
	Title    string
	RepoURL  string
	BaseURL  string // 可选：用于 sitemap 与 canonical，例如 https://example.com/catalog
	OGImages bool   // 已生成 <id>-og.png 时，页面里带上 og:image
	Now      time.Time
}

// Generate 为每份清单生成一页，外加一个索引页。
func Generate(catalogs []*toollist.Catalog, opt Options) ([]string, error) {
	if opt.OutDir == "" {
		return nil, fmt.Errorf("缺少输出目录")
	}
	if opt.Title == "" {
		opt.Title = "SwiftInstall 软件清单"
	}
	if opt.RepoURL == "" {
		opt.RepoURL = "https://github.com/cgartlab/SwiftInstall"
	}
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return nil, err
	}

	// 第一遍：软件名 → 出现在哪些清单（用于跨清单推荐）
	membership := map[string][]catalogPage{}
	for _, c := range catalogs {
		if c == nil {
			continue
		}
		p := catalogPage{ID: safeName(c.ID), Title: c.Title, Platform: c.Platform}
		for i := range c.Items {
			key := strings.ToLower(strings.TrimSpace(c.Items[i].Name))
			membership[key] = append(membership[key], p)
		}
	}

	var pages []catalogPage
	var written []string
	used := map[string]bool{}

	for _, c := range catalogs {
		if c == nil {
			continue
		}
		name := safeName(c.ID)
		if reservedNames[name] {
			name += "-catalog"
		}
		for used[name] {
			name += "-2"
		}
		used[name] = true
		files, err := renderCatalog(c, opt, name, membership)
		if err != nil {
			return written, err
		}
		written = append(written, files...)
		pages = append(pages, catalogPage{
			ID: name, Title: c.Title, Audience: c.Audience, Platform: c.Platform,
			Items: len(c.Items), Equivs: len(c.Equivalences), Playbooks: countPlaybooks(c),
			Updated: c.Updated,
		})
	}

	sort.Slice(pages, func(i, j int) bool { return pages[i].Items > pages[j].Items })
	if err := renderIndex(pages, opt); err != nil {
		return written, err
	}
	written = append(written, filepath.Join(opt.OutDir, "index.html"))

	if err := renderSitemap(pages, opt); err != nil {
		return written, err
	}
	if opt.BaseURL != "" {
		written = append(written, filepath.Join(opt.OutDir, "sitemap.xml"))
	} else {
		// 清理上一次带 BaseURL 生成留下的 sitemap，否则它会指向生产域名、与本地产物自相矛盾。
		_ = os.Remove(filepath.Join(opt.OutDir, "sitemap.xml"))
	}
	if err := renderFeed(pages, opt); err != nil {
		return written, err
	}
	written = append(written, filepath.Join(opt.OutDir, "feed.xml"))

	if err := renderRobots(opt); err != nil {
		return written, err
	}
	written = append(written, filepath.Join(opt.OutDir, "robots.txt"))

	if err := render404(opt); err != nil {
		return written, err
	}
	written = append(written, filepath.Join(opt.OutDir, "404.html"))
	return written, nil
}

// reservedNames 是生成器自己要写的文件名，清单 id 不能占用。
var reservedNames = map[string]bool{"index": true, "feed": true, "sitemap": true}

// safeName 把清单 id 变成安全的文件名：只允许字母数字与 - _ .，
// 其余一律替换成 -，避免 id 里出现 ../ 之类写到输出目录之外。
func safeName(id string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(id)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == '.':
			b.WriteRune('-')
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "catalog"
	}
	return out
}

func countPlaybooks(c *toollist.Catalog) int {
	n := 0
	for i := range c.Equivalences {
		if c.Equivalences[i].Playbook != nil {
			n++
		}
	}
	return n
}

func renderIndex(pages []catalogPage, opt Options) error {
	var b strings.Builder
	b.WriteString(pageHead(opt.Title, "免费与开源的软件清单，逐条说明为什么值得装，每条附官网。", opt, "index.html"))
	b.WriteString(`<header><h1>` + template.HTMLEscapeString(opt.Title) + `</h1>`)
	b.WriteString(`<p class="lead">只收免费 / 开源、免费版够用的工具，每条写清推荐理由与核验日期；平替带迁移指导。</p></header>`)
	b.WriteString(`<ul class="cards">`)
	for _, p := range pages {
		plat := platformLabel(p.Platform)
		fmt.Fprintf(&b, `<li><a href="%s.html"><strong>%s</strong>
<span class="meta">%s · %d 个软件 · %d 组平替</span>
<span class="sub">%s</span></a></li>`,
			template.HTMLEscapeString(safeName(p.ID)), template.HTMLEscapeString(p.Title),
			plat, p.Items, p.Equivs, template.HTMLEscapeString(p.Audience))
	}
	b.WriteString(`</ul>`)
	b.WriteString(pageFoot(opt))
	return writeFile(filepath.Join(opt.OutDir, "index.html"), b.String())
}

func renderCatalog(c *toollist.Catalog, opt Options, name string, membership map[string][]catalogPage) ([]string, error) {
	var b strings.Builder
	desc := c.Audience + "，只有免费或开源、免费版够用的工具，每条附官网。"
	b.WriteString(pageHead(c.Title, desc, opt, name+".html"))
	fmt.Fprintf(&b, `<header><p class="crumb"><a href="index.html">%s</a></p><h1>%s</h1>`,
		template.HTMLEscapeString(opt.Title), template.HTMLEscapeString(c.Title))
	fmt.Fprintf(&b, `<p class="lead">%s</p><p class="meta">%d 个软件 · %d 组平替 · 每条附官网 · 更新于 %s</p></header>`,
		template.HTMLEscapeString(c.Audience), len(c.Items), len(c.Equivalences), template.HTMLEscapeString(c.Updated))

	// 按 category 分组，保持原有顺序
	order := []string{}
	groups := map[string][]*toollist.Item{}
	for i := range c.Items {
		it := &c.Items[i]
		if _, ok := groups[it.Category]; !ok {
			order = append(order, it.Category)
		}
		groups[it.Category] = append(groups[it.Category], it)
	}
	for _, cat := range order {
		// 注意：这里曾经把分类名也叫 name，遮蔽了函数参数 name（清单文件名），
		// 导致"排除自己"比较的是分类名，页面上出现指向自己的跨清单推荐。
		catName := cat
		if catName == "" {
			catName = "其他"
		}
		fmt.Fprintf(&b, `<h2>%s</h2><ul class="items">`, template.HTMLEscapeString(catName))
		for _, it := range groups[cat] {
			badge := licenseBadge(it.License)
			others := otherCatalogs(membership, strings.ToLower(strings.TrimSpace(it.Name)), name)
			var also string
			if len(others) > 0 {
				var links []string
				for _, o := range others {
					links = append(links, fmt.Sprintf(`<a href="%s.html">%s</a>`,
						template.HTMLEscapeString(o.ID), template.HTMLEscapeString(o.Title)))
				}
				also = `<p class="also">也出现在：` + strings.Join(links, " · ") + `</p>`
			}
			home := ""
			if strings.TrimSpace(it.Homepage) != "" {
				home = fmt.Sprintf(`<p class="home"><a href="%s" target="_blank" rel="noopener noreferrer">官网 · %s</a></p>`,
					template.HTMLEscapeString(it.Homepage),
					template.HTMLEscapeString(domainOf(it.Homepage)))
			}
			fmt.Fprintf(&b, `<li><div class="row"><strong>%s</strong><span class="role">%s</span>%s</div>
<p>%s</p>%s%s</li>`,
				template.HTMLEscapeString(it.Name), template.HTMLEscapeString(it.Role), badge,
				template.HTMLEscapeString(it.Why), home, also)
		}
		b.WriteString(`</ul>`)
	}

	if len(c.Equivalences) > 0 {
		b.WriteString(`<h2>平替与迁移</h2>`)
		for i := range c.Equivalences {
			eq := &c.Equivalences[i]
			label := eq.Why
			if eq.Playbook != nil && strings.TrimSpace(eq.Playbook.Summary) != "" {
				label = eq.Playbook.Summary
			}
			fmt.Fprintf(&b, `<details class="eq"><summary><strong>%s</strong> → <strong>%s</strong><span class="meta">%s</span></summary>`,
				template.HTMLEscapeString(strings.Join(eq.From, " / ")),
				template.HTMLEscapeString(eq.To.Name),
				template.HTMLEscapeString(label))
			if strings.TrimSpace(eq.To.Homepage) != "" {
				fmt.Fprintf(&b, `<p class="home"><a href="%s" target="_blank" rel="noopener noreferrer">%s 官网 · %s</a></p>`,
					template.HTMLEscapeString(eq.To.Homepage),
					template.HTMLEscapeString(eq.To.Name),
					template.HTMLEscapeString(domainOf(eq.To.Homepage)))
			}
			if pb := eq.Playbook; pb != nil {
				fmt.Fprintf(&b, `<p class="fid"><b>迁移时会怎样：</b>%s</p><ol>`, template.HTMLEscapeString(pb.DataFidelity))
				for _, st := range pb.Steps {
					fmt.Fprintf(&b, `<li><b>%s</b> %s</li>`, template.HTMLEscapeString(st.Title), template.HTMLEscapeString(st.Detail))
				}
				b.WriteString(`</ol>`)
			}
			b.WriteString(`</details>`)
		}
	}

	b.WriteString(pageFoot(opt))
	path := filepath.Join(opt.OutDir, name+".html")
	if err := writeFile(path, b.String()); err != nil {
		return nil, err
	}
	return []string{path}, nil
}

func licenseBadge(l string) string {
	label := map[string]string{"oss": "开源", "free": "免费", "freemium": "免费版够用"}[l]
	if label == "" {
		return ""
	}
	return `<span class="badge">` + label + `</span>`
}

func pageHead(title, desc string, opt Options, path string) string {
	var canonical string
	if opt.BaseURL != "" {
		canonical = `<link rel="canonical" href="` + template.HTMLEscapeString(strings.TrimRight(opt.BaseURL, "/")+"/"+path) + `">`
	}
	ogImage := ""
	imgName := strings.TrimSuffix(path, ".html") + "-og.png"
	// pageHead 不知道文件名变量，这里用 opt.OutDir + path 推导；path 为空（404）时不输出。
	if path != "" {
		if _, err := os.Stat(filepath.Join(opt.OutDir, imgName)); err == nil {
			img := imgName
			if opt.BaseURL != "" {
				img = strings.TrimRight(opt.BaseURL, "/") + "/" + imgName
			}
			ogImage = `<meta property="og:image" content="` + template.HTMLEscapeString(img) + `">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta name="twitter:card" content="summary_large_image">`
		}
	}
	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + template.HTMLEscapeString(title) + `</title>
<meta name="description" content="` + template.HTMLEscapeString(desc) + `">
<meta property="og:type" content="website">
<meta property="og:title" content="` + template.HTMLEscapeString(title) + `">
<meta property="og:description" content="` + template.HTMLEscapeString(desc) + `">
` + ogImage + `
` + canonical + `
<style>` + pageCSS + `</style></head><body><main>`
}

func pageFoot(opt Options) string {
	return `</main><footer><p>由 SwiftInstall 生成 · ` + opt.Now.Format("2006-01-02") +
		` · <a href="` + template.HTMLEscapeString(opt.RepoURL) + `">源码与清单</a></p>
<p class="meta">清单只收免费或开源、免费版够用的工具；推荐理由与核验日期随条目给出。</p></footer></body></html>`
}

const pageCSS = `
:root{--bg:#f8f5f0;--surface:#fffdf9;--ink:#26231f;--muted:#6f6a62;--line:#e5dfd5;--accent:#4f7355;--accent-soft:#e6efe7}
*{box-sizing:border-box}
body{margin:0;overflow-wrap:anywhere;background:var(--bg);color:var(--ink);font:16px/1.7 -apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif}
main{max-width:760px;margin:0 auto;padding:56px 24px 40px}
.items p,.fid,ol,.also{overflow-wrap:anywhere;word-break:break-word}
a{color:var(--accent);text-decoration:none}
a:hover{text-decoration:underline}
h1{font-size:32px;line-height:1.25;margin:8px 0 12px;letter-spacing:-.01em}
h2{font-size:19px;margin:40px 0 12px;padding-bottom:8px;border-bottom:1px solid var(--line)}
p{margin:8px 0}
.lead{color:var(--muted);font-size:17px}
.meta{color:var(--muted);font-size:13px}
.crumb{font-size:13px}
.cards{list-style:none;padding:0;display:grid;gap:12px}
.cards li a{display:block;background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:16px 18px}
.cards .meta,.cards .sub{display:block}
.cards .sub{color:var(--muted);font-size:14px;margin-top:2px}
.items{list-style:none;padding:0}
.items li{padding:12px 0;border-bottom:1px solid var(--line)}
.items .row{display:flex;align-items:baseline;gap:8px;flex-wrap:wrap}
.role{color:var(--muted);font-size:14px}
.badge{background:var(--accent-soft);color:var(--accent);font-size:12px;padding:1px 8px;border-radius:999px}
.items p{color:var(--muted);font-size:14px;margin:4px 0 0}
.btn{display:inline-block;background:var(--accent);color:#fff;padding:10px 18px;border-radius:10px;font-size:15px}
.btn:hover{text-decoration:none;opacity:.92}
.also{font-size:13px!important}
p.home{margin:6px 0 0}
p.home a{font-size:13px;color:var(--accent)}
.also a{margin-right:2px}
.eq{background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:12px 16px;margin:10px 0}
.eq summary{cursor:pointer}
.eq summary .meta{margin-left:8px}
.fid{font-size:14px}
footer{max-width:760px;margin:0 auto;padding:24px;border-top:1px solid var(--line);color:var(--muted);font-size:13px}
`

// otherCatalogs 返回同样包含该软件的其它清单（最多 3 个）。
func otherCatalogs(m map[string][]catalogPage, item, self string) []catalogPage {
	var out []catalogPage
	seen := map[string]bool{}
	for _, p := range m[item] {
		if p.ID == self || seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		out = append(out, p)
		if len(out) == 3 {
			break
		}
	}
	return out
}

// xmlEscape 保证写进 sitemap/feed 的文本一定是良构的。
func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func platformLabel(p string) string {
	switch p {
	case "macos", "":
		return "macOS"
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	default:
		return p
	}
}

func catalogURL(opt Options, path string) string {
	return strings.TrimRight(opt.BaseURL, "/") + "/" + path
}

// renderSitemap 只在给了 BaseURL 时写（没域名时生成的 loc 是无效的）。
func renderSitemap(pages []catalogPage, opt Options) error {
	if opt.BaseURL == "" {
		return nil
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	fmt.Fprintf(&b, "  <url><loc>%s</loc></url>\n", xmlEscape(catalogURL(opt, "index.html")))
	for _, p := range pages {
		fmt.Fprintf(&b, "  <url><loc>%s</loc><lastmod>%s</lastmod></url>\n",
			xmlEscape(catalogURL(opt, p.ID+".html")), xmlEscape(isoDate(p.Updated)))
	}
	b.WriteString("</urlset>\n")
	return writeFile(filepath.Join(opt.OutDir, "sitemap.xml"), b.String())
}

// renderFeed 生成 Atom，方便订阅清单更新。
func renderFeed(pages []catalogPage, opt Options) error {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<feed xmlns="http://www.w3.org/2005/Atom">` + "\n")
	fmt.Fprintf(&b, "  <title>%s</title>\n", xmlEscape(opt.Title))
	fmt.Fprintf(&b, "  <id>%s</id>\n", xmlEscape(opt.RepoURL))
	fmt.Fprintf(&b, "  <updated>%sT00:00:00Z</updated>\n", opt.Now.Format("2006-01-02"))
	for _, p := range pages {
		href := p.ID + ".html"
		if opt.BaseURL != "" {
			href = catalogURL(opt, p.ID+".html")
		}
		fmt.Fprintf(&b, `  <entry>
    <title>%s</title>
    <id>%s/%s.html</id>
    <updated>%sT00:00:00Z</updated>
    <link href="%s"/>
  </entry>
`, xmlEscape(p.Title),
			xmlEscape(opt.RepoURL), xmlEscape(p.ID),
			xmlEscape(isoDate(p.Updated)), xmlEscape(href))
	}
	b.WriteString("</feed>\n")
	return writeFile(filepath.Join(opt.OutDir, "feed.xml"), b.String())
}

// isoDate 把清单里的 "2026-11" 补成合法日期。
func isoDate(updated string) string {
	if len(updated) == 7 {
		return updated + "-01"
	}
	if len(updated) >= 10 {
		return updated[:10]
	}
	return "2026-01-01"
}

// writeFile 拒绝覆盖符号链接：输出目录若被预置同名 symlink，可能写到目录之外。
func writeFile(path, content string) error {
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s 是符号链接，拒绝写入", path)
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

// renderRobots 生成 robots.txt：始终允许抓取；有 BaseURL 时带上 sitemap 地址。
func renderRobots(opt Options) error {
	var b strings.Builder
	b.WriteString("User-agent: *\nAllow: /\n")
	if opt.BaseURL != "" {
		fmt.Fprintf(&b, "\nSitemap: %s/sitemap.xml\n", strings.TrimRight(opt.BaseURL, "/"))
	}
	return writeFile(filepath.Join(opt.OutDir, "robots.txt"), b.String())
}

// render404 生成静态 404 页（GitHub Pages / Cloudflare Pages 都会用它）。
// notFoundHead 是 404 专用头部：不输出 og:image / canonical（没有对应资源），并标记 noindex。
func notFoundHead(title string, opt Options) string {
	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex">
<meta name="description" content="页面不存在；链接可能过期了，或者清单被重命名。回到 SwiftInstall 软件清单索引。">
<title>` + template.HTMLEscapeString(title) + `</title>
<style>` + pageCSS + `</style></head><body><main>`
}

func render404(opt Options) error {
	var b strings.Builder
	b.WriteString(notFoundHead("页面不存在 · "+opt.Title, opt))
	b.WriteString(`<header><h1>页面不存在</h1>`)
	b.WriteString(`<p class="lead">链接可能过期了，或者清单被重命名。</p></header>`)
	home := "index.html"
	if opt.BaseURL != "" {
		home = strings.TrimRight(opt.BaseURL, "/") + "/index.html"
	}
	fmt.Fprintf(&b, `<p><a class="btn" href="%s">回到全部清单</a></p>`, template.HTMLEscapeString(home))
	b.WriteString(pageFoot(opt))
	return writeFile(filepath.Join(opt.OutDir, "404.html"), b.String())
}

// domainOf 取域名用于显示：用户能一眼看出链接是不是官方站点。
func domainOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return raw
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}
