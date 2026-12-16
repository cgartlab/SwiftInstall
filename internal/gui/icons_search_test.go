package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// 「按名字搜图标」最容易出事的地方是认错软件，所以这里的用例全部来自实测：
// Everything 搜到便签 App、TIM 搜到咖啡店。规则收紧后这些都必须拒绝。

func TestIconSearchQueries(t *testing.T) {
	isolateConfig(t)
	cases := []struct {
		id, name string
		want     []string
	}{
		// 显示名就是图标库里的名字
		{"Microsoft.WindowsTerminal", "", []string{"Windows Terminal", "WindowsTerminal"}},
		// 中文名搜不到，英文名从 ID 末段拿
		{"EuSoft.Eudic", "", []string{"欧路词典", "Eudic"}},
		// 发行版后缀不是软件名：Tencent.WeChat.Universal 的软件名是 WeChat
		{"Tencent.WeChat.Universal", "", []string{"微信", "WeChat"}},
		// 短横线保持原样：搜 "Notepad" 会命中通用便签图标，"Notepad--" 才搜不到
		{"Ndd.Notepad--", "", []string{"Notepad--"}},
		// 驼峰拆不拆都给，PowerToys 拆开就搜不到了
		{"Microsoft.PowerToys", "", []string{"PowerToys", "Power Toys"}},
		// 调用方给的名字排在显示名之后
		{"Whatever.Foo", "Foo App", []string{"Foo", "Foo App"}},
	}
	for _, c := range cases {
		got := iconSearchQueries(c.id, c.name)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("iconSearchQueries(%q, %q) = %q, want %q", c.id, c.name, got, c.want)
		}
	}
}

func TestIconSearchCandidates(t *testing.T) {
	cases := []struct {
		query string
		icons []string
		want  []string
	}{
		// 正确命中：名字完全一致
		{"Windows Terminal", []string{"selfhst:windows-terminal", "selfhst:windows-terminal-dark"}, []string{"selfhst:windows-terminal", "selfhst:windows-terminal-dark"}},
		{"Clash", []string{"arcticons:clash"}, []string{"arcticons:clash"}},
		// 发布者前缀也算对得上：selfhst 的命名是 <发布者>-<产品>
		{"PowerToys", []string{"thesvg-color:powertoys", "selfhst:microsoft-powertoys"}, []string{"thesvg-color:powertoys", "selfhst:microsoft-powertoys"}},
		// 黑名单：Everything → 便签 App
		{"Everything", []string{"arcticons:note-everything"}, nil},
		// 黑名单：TIM → Tim Hortons
		{"TIM", []string{"arcticons:tim-hortons"}, nil},
		// Notepad-- 的通用便签图标
		{"Notepad", []string{"arcticons:notepad"}, nil},
		// 不在白名单的通用图标集
		{"Git", []string{"mdi:git", "tabler:git"}, nil},
		// 只是名字里包含，不是同一个词
		{"Everything", []string{"simple-icons:everythingelse", "arcticons:note-everythings"}, nil},
		// 搜索词太短，不足以判定是同一个软件
		{"QQ", []string{"simple-icons:qq"}, nil},
	}
	for _, c := range cases {
		got := iconSearchCandidates(c.query, c.icons, false)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("iconSearchCandidates(%q, %v) = %q, want %q", c.query, c.icons, got, c.want)
		}
	}
}

func TestSearchIconByNameFromCache(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()
	// 测试用的图标必须带颜色：纯空 SVG 会被单色判定拦下（那是刻意的行为）
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><path fill="#2F5D46" d="M0 0h64v64H0z"/><path fill="#F4EFE6" d="M8 8h48v48H8z"/></svg>`)
	saveIcon(dir, iconifyCacheSlug("selfhst:windows-terminal"), svg, ".svg")
	writeIconSearchMarker(dir, iconSearchMarkerPath(dir, "Microsoft.WindowsTerminal"), "selfhst:windows-terminal")

	// 断网也不能有影响：命中的结果只读磁盘。
	oldBase := iconifyBase
	iconifyBase = "http://127.0.0.1:1"
	defer func() { iconifyBase = oldBase }()

	data, mime, ok := searchIconByName(dir, "Microsoft.WindowsTerminal", "", false)
	if !ok || string(data) != string(svg) || !strings.HasPrefix(mime, "image/") {
		t.Fatalf("缓存命中失败: ok=%v mime=%q len=%d", ok, mime, len(data))
	}
}

func TestSearchIconByNameFreshMissSkipsSearch(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()
	marker := iconSearchMarkerPath(dir, "Voidtools.Everything")
	writeIconSearchMarker(dir, marker, "-")

	oldBase := iconifyBase
	iconifyBase = "http://127.0.0.1:1"
	defer func() { iconifyBase = oldBase }()

	if _, _, ok := searchIconByName(dir, "Voidtools.Everything", "", false); ok {
		t.Fatal("没搜到的结果应该被 24 小时 miss 缓存挡住")
	}
	// 过期的 miss 标记不能一直压着：24 小时后再试一次。
	old := time.Now().Add(-iconSearchMissTTL - time.Minute)
	if err := os.Chtimes(marker, old, old); err != nil {
		t.Fatal(err)
	}
	if _, fresh := iconSearchMarker(dir, marker); fresh {
		t.Fatal("过期的 miss 标记应该失效")
	}
}

// fakeIconify 起一个假的 Iconify：搜索返回固定候选，图标返回一段 SVG。
func fakeIconify(t *testing.T, icons []string, svg string) (*httptest.Server, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var paths []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path+"?"+r.URL.RawQuery)
		mu.Unlock()
		switch {
		case strings.HasPrefix(r.URL.Path, "/search"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"icons": icons})
		case strings.HasSuffix(r.URL.Path, ".svg"):
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = w.Write([]byte(svg))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ts.Close)
	return ts, &paths
}

func TestSearchIconByNameHitsIconifyAndCaches(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()
	// 同上：带颜色，否则会被当成单色图跳过
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><path fill="#2F5D46" d="M0 0h64v64H0z"/><path fill="#F4EFE6" d="M8 8h48v48H8z"/></svg>`
	ts, paths := fakeIconify(t, []string{"selfhst:windows-terminal", "mdi:windows-terminal"}, svg)

	oldBase := iconifyBase
	iconifyBase = ts.URL
	defer func() { iconifyBase = oldBase }()

	data, mime, ok := searchIconByName(dir, "Microsoft.WindowsTerminal", "", false)
	if !ok {
		t.Fatalf("应该搜到 Windows Terminal 的图标，请求过: %v", *paths)
	}
	if string(data) != svg || !strings.HasPrefix(mime, "image/") {
		t.Fatalf("下载到的不是图标: mime=%q len=%d", mime, len(data))
	}
	// 下载要换成 Iconify 的路径形式：selfhst:windows-terminal → /selfhst/windows-terminal.svg
	var fetched bool
	for _, p := range *paths {
		if strings.HasPrefix(p, "/selfhst/windows-terminal.svg") {
			fetched = true
		}
	}
	if !fetched {
		t.Errorf("没有按 <prefix>/<name>.svg 下载图标，请求过: %v", *paths)
	}

	// 第二次必须走磁盘缓存：把 API 指到死地址也不会失败。
	iconifyBase = "http://127.0.0.1:1"
	again, _, ok := searchIconByName(dir, "Microsoft.WindowsTerminal", "", false)
	if !ok || string(again) != svg {
		t.Fatalf("第二次请求应该命中磁盘缓存: ok=%v len=%d", ok, len(again))
	}
}

func TestSearchIconByNameRejectsWrongSoftware(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()
	// Everything 实测搜到的是便签 App，必须拒绝并记 miss。
	ts, _ := fakeIconify(t, []string{"arcticons:note-everything"}, `<svg xmlns="http://www.w3.org/2000/svg"/>`)

	oldBase := iconifyBase
	iconifyBase = ts.URL
	defer func() { iconifyBase = oldBase }()

	if _, _, ok := searchIconByName(dir, "Voidtools.Everything", "", false); ok {
		t.Fatal("arcticons:note-everything 不是 Everything，不能采用")
	}
	key, fresh := iconSearchMarker(dir, iconSearchMarkerPath(dir, "Voidtools.Everything"))
	if !fresh || key != "-" {
		t.Fatalf("没搜到应该记 24 小时 miss，实际 key=%q fresh=%v", key, fresh)
	}
	// 图标文件也不该被写进缓存。
	if _, err := os.Stat(iconCachePath(dir, iconifyCacheSlug("arcticons:note-everything"), ".svg")); err == nil {
		t.Error("被拒绝的候选不应该写进图标缓存")
	}
}
