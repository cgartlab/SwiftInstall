package gui

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/pkgmeta"
)

// 图标来源：两个开源图标库，都通过 jsDelivr 分发（国内可达性最好）。
//
//   - dashboard-icons（homarr-labs）：应用图标，覆盖桌面软件最全
//   - simple-icons：品牌图标，兜底
//
// 只允许这两个前缀，避免这个接口变成任意 URL 代理。
var iconSources = []struct {
	url  string
	ext  string
	mime string
}{
	{"https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/svg/%s.svg", ".svg", "image/svg+xml"},
	{"https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/png/%s.png", ".png", "image/png"},
	{"https://cdn.simpleicons.org/%s", ".svg", "image/svg+xml"},
}

// iconAliases：包 ID 末段与图标库里 slug 对不上的常见软件。
// 只收录实测能命中的；猜错只会浪费一次请求（404 会缓存失败）。
var iconAliases = map[string][]string{
	"visualstudiocode":        {"vscode", "visual-studio-code"},
	"githubdesktop":           {"github-desktop", "github"},
	"windows terminal":        {"windows-terminal", "terminal"},
	"powershell":              {"powershell"},
	"7zip":                    {"7zip", "7-zip"},
	"nodejs":                  {"nodejs", "nodedotjs"},
	"notepad":                 {"notepadpp", "notepad-plus-plus"},
	"neofetch":                {"neofetch"},
	"fontforge":               {"fontforge"},
	"nano":                    {"nano", "gnu-nano"},
	"iclou":                   {"icloud"},
	"icloud":                  {"icloud"},
	"mkcert":                  {"mkcert"},
	"scrcpy":                  {"scrcpy"},
	"git":                     {"git"},
	"ffmpeg":                  {"ffmpeg"},
	"python":                  {"python"},
	"everything":              {"everything"},
	"potplayer":               {"potplayer"},
	"qq":                      {"tencentqq", "qq"},
	"wechat":                  {"wechat"},
	"telegramdesktop":         {"telegram"},
	"clashverge":              {"clash"},
	"visualstudiocodeinsider": {"vscode-insiders"},
}

// iconCacheDir 返回图标缓存目录；取不到就返回空串（禁用缓存但不影响功能）。
func iconCacheDir() string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return filepath.Join(v, "sis", "icons")
	}
	if v, err := os.UserCacheDir(); err == nil {
		return filepath.Join(v, "sis", "icons")
	}
	return ""
}

// handleIcon 返回某个软件的图标，带磁盘缓存。
//
//	GET /api/icon?id=Git.Git&name=Git
//
// 来源依次是：按 slug 猜两个图标库的 CDN → 从本机已安装程序提取 → 拿软件名去
// Iconify 搜。全都拿不到时返回 1×1 透明占位图（X-Icon-Miss: 1），前端回退到
// 字母图标——「没有图标」不是错误，不该让整个列表因此变慢或报错。
func (s *server) handleIcon(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		http.NotFound(w, r)
		return
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))

	slugs := iconSlugs(id, name)
	dir := iconCacheDir()
	if dir != "" {
		// 命中缓存直接返回，不发任何网络请求。
		for _, slug := range slugs {
			if path, mime, ok := iconFromCache(dir, slug); ok {
				serveIconFile(w, path, mime)
				return
			}
			if iconMissCached(dir, slug) {
				continue
			}
		}
	}

	for _, slug := range slugs {
		for _, src := range iconSources {
			data, mime, err := fetchIcon(fmt.Sprintf(src.url, slug))
			if err != nil || len(data) == 0 {
				continue
			}
			if dir != "" {
				saveIcon(dir, slug, data, src.ext)
			}
			w.Header().Set("Content-Type", mime)
			w.Header().Set("Cache-Control", "public, max-age=604800")
			_, _ = w.Write(data)
			return
		}
	}
	// 图标库没有的（Windows 桌面软件、国产软件居多），从已安装的程序本身取：
	// 图标就在它的 exe / ico 里，比任何图标库都准，也不需要联网。
	if png, ok := installedIcon(id); ok {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=604800")
		_, _ = w.Write(png)
		return
	}
	// 本机也取不到的（MSIX 应用、没有卸载表条目的软件），最后拿软件名去图标库搜。
	// 搜到的结果按软件缓存，下一次直接走本地文件。
	if data, mime, ok := searchIconByName(dir, id, name); ok {
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Cache-Control", "public, max-age=604800")
		_, _ = w.Write(data)
		return
	}
	if dir != "" {
		for _, slug := range slugs {
			markIconMiss(dir, slug)
		}
	}
	serveIconMiss(w)
}

// iconSlugs 生成候选 slug，从最像的排到最不像的。
func iconSlugs(id, name string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.ReplaceAll(s, " ", "-")
		if s == "" || seen[s] || len(s) > 64 {
			return
		}
		seen[s] = true
		out = append(out, s)
	}

	// 1) 包 ID 的最后一段（Git.Git → git，Microsoft.VisualStudioCode → visualstudiocode）
	segs := strings.FieldsFunc(id, func(r rune) bool { return r == '.' || r == '/' })
	if len(segs) > 0 {
		last := segs[len(segs)-1]
		base := normaliseSlug(last)
		add(base)
		for _, a := range iconAliases[base] {
			add(a)
		}
		// 2) 整条 ID 拼起来（7zip.7zip → 7zip-7zip）
		if len(segs) > 1 {
			add(strings.Join(segs, "-"))
		}
	}
	// 3) 显示名（Git → git，7-Zip → 7-zip）
	if name != "" {
		add(normaliseSlug(name))
	}
	// 4) 内置中文资料里的英文名（7-Zip、Git for Windows…）
	if d := pkgmeta.Display(id); d != "" && d != id {
		add(normaliseSlug(d))
	}
	return out
}

// normaliseSlug 去掉非字母数字，保留连字符。
func normaliseSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_' || r == ' ' || r == '+':
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// sanitizeFileName 把包 ID 变成能放进缓存文件名的形式。
func sanitizeFileName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
		if b.Len() >= 64 {
			break
		}
	}
	return b.String()
}

// fetchIcon 下载图标。只允许白名单域名，超时 4 秒，最大 512 KB。
func fetchIcon(url string) ([]byte, string, error) {
	data, mime, err := fetchURL(url, 4*time.Second, 512*1024)
	if err != nil {
		return nil, "", err
	}
	if !strings.HasPrefix(mime, "image/") {
		return nil, "", fmt.Errorf("图标源返回的不是图片: %s", mime)
	}
	return data, mime, nil
}

// fetchURL 下载一个地址，超时与大小都有上限。图标下载与 Iconify 搜索共用。
func fetchURL(url string, timeout time.Duration, limit int64) ([]byte, string, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "SwiftInstall")
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("图标源返回 %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, "", err
	}
	mime := resp.Header.Get("Content-Type")
	if mime == "" {
		mime = "image/svg+xml"
	}
	return data, mime, nil
}

func iconCachePath(dir, slug, ext string) string {
	sum := sha1.Sum([]byte(slug))
	return filepath.Join(dir, hex.EncodeToString(sum[:8])+ext)
}

func iconFromCache(dir, slug string) (string, string, bool) {
	for _, src := range iconSources {
		p := iconCachePath(dir, slug, src.ext)
		if fi, err := os.Stat(p); err == nil && fi.Size() > 0 {
			return p, src.mime, true
		}
	}
	return "", "", false
}

func saveIcon(dir, slug string, data []byte, ext string) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	if err := os.WriteFile(iconCachePath(dir, slug, ext), data, 0o644); err != nil {
		log.Printf("写入图标缓存失败: %v", err)
	}
}

// 失败的 slug 记 24 小时，避免每次打开列表都重试一遍不存在的图标。
func iconMissPath(dir, slug string) string {
	return iconCachePath(dir, slug, ".miss")
}

func iconMissCached(dir, slug string) bool {
	fi, err := os.Stat(iconMissPath(dir, slug))
	return err == nil && time.Since(fi.ModTime()) < 24*time.Hour
}

func markIconMiss(dir, slug string) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	_ = os.WriteFile(iconMissPath(dir, slug), nil, 0o644)
}

// iconMissSVG 是 1×1 透明占位图。
//
// 「这个软件在图标库里没有」是正常状态，不该用 404 表达——img 的 404 会在
// 浏览器控制台留一条红色 error，而用户什么都没做错。客户端看到 1×1 就回落到
// 字母块，行为一样，控制台干净。
const iconMissSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"></svg>`

func serveIconMiss(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("X-Icon-Miss", "1")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = io.WriteString(w, iconMissSVG)
}

// installedIcon 从已安装程序提取图标，结果按包 ID 缓存到磁盘。
//
// 抽成独立函数是为了让缓存逻辑与「提取」解耦：提取走平台相关代码
// （icons_windows.go），缓存与平台无关。
func installedIcon(id string) ([]byte, bool) {
	dir := iconCacheDir()
	if dir == "" {
		return nil, false
	}
	file := installedIconFile(dir, id)
	if file == "" {
		return nil, false
	}
	if fi, err := os.Stat(file); err == nil && fi.Size() > 0 {
		if data, err := os.ReadFile(file); err == nil {
			return data, true
		}
	}
	// 逐个候选尝试：某个 DisplayIcon 取不出图标时还能试下一个。
	for _, path := range installedIconPaths(id) {
		data, err := extractIconPNG(path)
		if err != nil || len(data) == 0 {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err == nil {
			_ = os.WriteFile(file, data, 0o644)
		}
		return data, true
	}
	return nil, false
}
func serveIconFile(w http.ResponseWriter, path, mime string) {
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, nil)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "public, max-age=604800")
	_, _ = io.Copy(w, f)
}
