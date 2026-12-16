package gui

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/pkgmeta"
)

// 按软件名到图标库里搜。
//
// 前两条路各漏一批：按 slug 猜 CDN 路径，Windows 桌面软件和国产软件的名字对不上；
// 从本机程序提取图标，MSIX 应用（Windows Terminal、Platform Tools）和没有卸载表
// 条目的软件取不出来。清单里 53 个软件当时还剩 9 个只能显示字母块。
//
// 用户的原话是「按软件名称到网上搜相关的图标库，直接拿来用」，所以这里用显示名
// 调 Iconify 的搜索接口找候选。搜索的结果必须**严格**对待：实测 Everything 会搜到
// 一个便签类 App，TIM 会搜到 Tim Hortons 咖啡店——宁可继续缺图标，也不能把别的
// 软件挂上去，所以只接受名字严格对得上的候选，并把踩过的错误组合写死进黑名单。

// iconifyBase 是 Iconify 的 API 根地址。做成变量是为了测试能指向本地假服务器，
// 不必联网。
var iconifyBase = "https://api.iconify.design"

const (
	// iconSearchLimit 是搜索接口一次返回的候选数。8 个足够覆盖同名软件，
	// 又不会把一堆泛用图标塞进来（它们本来就过不了严格匹配）。
	iconSearchLimit = 8
	// iconSearchMissTTL：搜不到的结果记 24 小时，和 slug 的 miss 缓存一致。
	iconSearchMissTTL = 24 * time.Hour
)

// iconSearchPrefixes 是允许的来源集合。
//
// 这几个集合收的是具体软件/品牌的图标；mdi、tabler 这类通用图标集里有一个
// 「notepad」「terminal」但没有真正的软件，放进来只会认错。
var iconSearchPrefixes = map[string]bool{
	"selfhst":      true, // 自托管软件，桌面软件覆盖最全
	"thesvg":       true,
	"thesvg-color": true,
	"arcticons":    true, // Android 应用图标，国产 App 的命中率高
	"simple-icons": true,
	"logos":        true,
	"devicon":      true,
	"cib":          true,
}

// iconSearchColorPrefixes 是上面集合里**本身带配色**的那一部分。
//
// 第一轮搜索只认这些：arcticons 整集单色、simple-icons 按品牌官方色出图
// （GitHub、Apple、X 的官方色就是黑色）、thesvg 以描边稿为主，放进 <img> 里
// 都渲染成黑图标。彩色集合先试，试不到再放开全部。
var iconSearchColorPrefixes = map[string]bool{
	"selfhst":      true,
	"thesvg-color": true,
	"logos":        true,
	"devicon":      true,
	"cib":          true,
}

// iconSearchBanned 是实测会张冠李戴的组合，无论匹配规则怎么说都不接受。
var iconSearchBanned = map[string]bool{
	// Everything（voidtools 的文件搜索）→ 一个便签类 App
	"arcticons:note-everything": true,
	// TIM（腾讯的办公 IM）→ Tim Hortons 咖啡店
	"arcticons:tim-hortons": true,
	// Notepad--（开源文本编辑器）→ 通用便签图标，不是这个软件的图标
	"arcticons:notepad": true,
}

// iconIDSuffixes 是包 ID 末段里那些「不是软件名」的词：Tencent.WeChat.Universal
// 的软件名是 WeChat，Universal 只是发行版后缀。
var iconIDSuffixes = map[string]bool{
	"full": true, "universal": true, "extreme": true, "community": true,
	"desktop": true, "classic": true, "cls": true, "beta": true, "insiders": true,
	"stable": true, "msvc": true, "x64": true, "x86": true, "arm64": true,
}

// searchIconByName 拿软件名去 Iconify 搜图标库，命中就下载，结果缓存到磁盘。
//
// colorOnly 为 true 时只接受本身带配色的集合（见 iconSearchColorPrefixes），
// 并且下载后还要再确认一遍不是单色图——单色图标在 <img> 里就是一片黑。
// 这一轮**不读也不写**「没搜到」的标记：上次可能是因为只搜到单色才记了 "-"，
// 若这里沿用，就永远等不到彩色版本。
//
// 返回的 mime 恒为 image/svg+xml。搜不到、超时、下载失败都返回 false——图标是
// 装饰，任何一步失败都不该让这个接口报错或变慢。
func searchIconByName(dir, id, name string, colorOnly bool) ([]byte, string, bool) {
	marker := iconSearchMarkerPath(dir, id)
	if dir != "" && !colorOnly {
		// 上次的结果：命中直接返回本地文件，没搜到就等过了 TTL 再试。
		if key, fresh := iconSearchMarker(dir, marker); fresh {
			if key == "-" {
				return nil, "", false
			}
			if data, err := os.ReadFile(iconCachePath(dir, iconifyCacheSlug(key), ".svg")); err == nil && len(data) > 0 {
				if colorOnly || !iconIsFlatMonochrome(data, "image/svg+xml") {
					return data, "image/svg+xml", true
				}
			}
		}
	}

	for _, query := range iconSearchQueries(id, name) {
		cands := iconSearchCandidates(query, iconifySearch(query), colorOnly)
		for _, cand := range cands {
			u := fmt.Sprintf("%s/%s.svg", iconifyBase, strings.ReplaceAll(cand, ":", "/"))
			data, mime, err := fetchIcon(u)
			if err != nil || len(data) == 0 {
				continue
			}
			if !strings.HasPrefix(mime, "image/") {
				mime = "image/svg+xml"
			}
			// 单色图当图标就是一片黑，换下一个候选。
			if iconIsFlatMonochrome(data, mime) {
				continue
			}
			if dir != "" {
				saveIcon(dir, iconifyCacheSlug(cand), data, ".svg")
				writeIconSearchMarker(dir, marker, cand)
			}
			return data, mime, true
		}
	}

	// 只有「全部集合都试过」那一轮才记 miss，否则彩色那一轮会把机会关掉。
	if dir != "" && !colorOnly {
		writeIconSearchMarker(dir, marker, "-")
	}
	return nil, "", false
}

// iconSearchQueries 给出搜索词，从最像的排到最不像的。
//
// 顺序：显示名（中文名如「欧路词典」）、调用方给的名字、包 ID 推出来的英文名。
// 中文名在 Iconify 里基本搜不到，所以英文名是必需的兜底——欧路词典的英文名
// Eudic 是从 ID 末段拿到的。
func iconSearchQueries(id, name string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		k := strings.ToLower(s)
		if s == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, s)
	}
	if d := pkgmeta.Display(id); d != "" && d != id {
		add(d)
	}
	add(name)
	for _, s := range englishNames(id) {
		add(s)
	}
	return out
}

// englishNames 从包 ID 末段推英文名：先去发行版后缀（Universal/Full/Extreme），
// 再给出原样与驼峰拆开两种写法。
//
// 两种都给：WindowsTerminal 要拆成 "Windows Terminal" 才搜得到，而 PowerToys
// 拆成 "Power Toys" 就搜不到了——名字本身是一个词。短横线保持原样，Notepad--
// 搜 "Notepad" 会命中一个通用便签图标，而 "Notepad--" 搜不到任何东西，正好。
func englishNames(id string) []string {
	segs := strings.FieldsFunc(id, func(r rune) bool { return r == '.' || r == '/' })
	for len(segs) > 1 && iconIDSuffixes[strings.ToLower(segs[len(segs)-1])] {
		segs = segs[:len(segs)-1]
	}
	if len(segs) == 0 {
		return nil
	}
	raw := segs[len(segs)-1]
	out := []string{raw}
	if split := splitCamel(raw); split != raw {
		out = append(out, split)
	}
	return out
}

// splitCamel 把驼峰拆成空格分隔的词，别的字符原样保留。
//
// 只在大写字母前面已经有 3 个以上的小写字符时才拆：WindowsTerminal 要拆，
// 而 WeChat 拆成 "We Chat"、ZSpace 拆成 "Z Space" 只会多打一次空请求。
func splitCamel(s string) string {
	var b strings.Builder
	var prevLower bool
	var wordLen int
	for _, r := range s {
		if r >= 'A' && r <= 'Z' && prevLower && wordLen >= 3 {
			b.WriteRune(' ')
			wordLen = 0
		}
		b.WriteRune(r)
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			wordLen++
			prevLower = true
		case r >= 'A' && r <= 'Z':
			wordLen = 0
			prevLower = false
		default:
			wordLen = 0
			prevLower = false
		}
	}
	return b.String()
}

// iconifySearch 调搜索接口，返回候选图标 ID（如 selfhst:windows-terminal）。
// 任何失败都当「没有候选」：这一步只是兜底。
func iconifySearch(query string) []string {
	u := fmt.Sprintf("%s/search?query=%s&limit=%d", iconifyBase, url.QueryEscape(query), iconSearchLimit)
	data, _, err := fetchURL(u, 4*time.Second, 64*1024)
	if err != nil || len(data) == 0 {
		return nil
	}
	var resp struct {
		Icons []string `json:"icons"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil
	}
	return resp.Icons
}

// iconSearchCandidates 从搜索结果里挑出可以用的候选，按可用程度排序。
//
// 规则（宁可没有，也不要放错）：
//   - 前缀必须在白名单里；colorOnly 时只在带配色的集合里挑；
//   - 图标名与搜索词严格对得上：完全相等，或以「搜索词-」开头、以「-搜索词」结尾；
//   - 结果里 -dark / -light 只是同一图标的主题变体，比较时去掉；
//   - 黑名单优先于一切。
func iconSearchCandidates(query string, icons []string, colorOnly bool) []string {
	slug := iconSearchSlug(query)
	if len(slug) < 3 {
		return nil
	}
	allowed := iconSearchPrefixes
	if colorOnly {
		allowed = iconSearchColorPrefixes
	}
	var out []string
	for _, cand := range icons {
		prefix, name, ok := strings.Cut(cand, ":")
		if !ok || name == "" || !allowed[prefix] || iconSearchBanned[cand] {
			continue
		}
		n := iconThemeBase(prefix, name)
		switch {
		case n == slug:
			out = append(out, cand)
		case strings.HasPrefix(n, slug+"-"), strings.HasSuffix(n, "-"+slug):
			out = append(out, cand)
		}
	}
	return out
}

// iconThemeBase 去掉主题变体的后缀，让 selfhst:windows-terminal-dark 等同于
// selfhst:windows-terminal。
func iconThemeBase(prefix, name string) string {
	switch prefix {
	case "selfhst", "thesvg", "thesvg-color":
		name = strings.TrimSuffix(name, "-dark")
		name = strings.TrimSuffix(name, "-light")
	}
	return name
}

// iconSearchSlug 把搜索词规范成图标名里的写法。
func iconSearchSlug(s string) string {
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

// iconifyCacheSlug 是搜索结果在图标缓存里的键，与按 slug 猜出来的缓存分开，
// 免得撞在一起。
func iconifyCacheSlug(iconID string) string { return "iconify:" + iconID }

// iconSearchMarkerPath 是这个软件「搜过没有」的标记文件。
func iconSearchMarkerPath(dir, id string) string {
	if dir == "" || id == "" {
		return ""
	}
	return filepath.Join(dir, "search-"+sanitizeFileName(id)+".txt")
}

// iconSearchMarker 读标记：fresh 为 false 表示没搜过或已经过期。
func iconSearchMarker(dir, marker string) (key string, fresh bool) {
	if dir == "" || marker == "" {
		return "", false
	}
	fi, err := os.Stat(marker)
	if err != nil {
		return "", false
	}
	b, err := os.ReadFile(marker)
	if err != nil {
		return "", false
	}
	if time.Since(fi.ModTime()) >= iconSearchMissTTL && strings.TrimSpace(string(b)) == "-" {
		return "", false
	}
	return strings.TrimSpace(string(b)), true
}

func writeIconSearchMarker(dir, marker, key string) {
	if dir == "" || marker == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	_ = os.WriteFile(marker, []byte(key), 0o644)
}
