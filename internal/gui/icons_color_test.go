package gui

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// 单色判定的分界线：判定错了，用户就会看到一片黑或者一堆彩色图反而被跳过。
func TestIconIsFlatMonochromeSVG(t *testing.T) {
	cases := []struct {
		name string
		svg  string
		want bool
	}{
		{
			// simple-icons 的典型输出：一个 fill 就是品牌色，GitHub 的官方色是黑的
			name: "品牌色为黑的单色稿",
			svg:  `<svg viewBox="0 0 24 24"><path fill="#181717" d="M12 0"/></svg>`,
			want: true,
		},
		{
			// arcticons 这类：完全不写颜色，<img> 里默认就是黑
			name: "没写颜色",
			svg:  `<svg viewBox="0 0 24 24"><path d="M0 0h24v24H0z"/></svg>`,
			want: true,
		},
		{
			// currentColor 在 <img> 上下文里没有可继承的 color，也是黑
			name: "currentColor",
			svg:  `<svg viewBox="0 0 24 24"><path fill="currentColor" d="M0 0h24"/></svg>`,
			want: true,
		},
		{
			name: "纯白单色稿",
			svg:  `<svg viewBox="0 0 24 24"><path fill="#ffffff" d="M0 0h24"/></svg>`,
			want: true,
		},
		{
			name: "彩色稿",
			svg:  `<svg viewBox="0 0 24 24"><path fill="#2F5D46" d="M0 0"/><path fill="#F4EFE6" d="M1 1"/></svg>`,
			want: false,
		},
		{
			name: "黑加一个彩色高光（品牌 logo 的常见形态）",
			svg:  `<svg viewBox="0 0 24 24"><path fill="#000" d="M0 0"/><path fill="#E74C3C" d="M1 1"/></svg>`,
			want: false,
		},
		{
			name: "rgb() 写法的彩色",
			svg:  `<svg viewBox="0 0 24 24"><path fill="rgb(47,93,70)" d="M0 0"/></svg>`,
			want: false,
		},
		{
			name: "具名彩色",
			svg:  `<svg viewBox="0 0 24 24"><path fill="orange" d="M0 0"/></svg>`,
			want: false,
		},
		{
			// 只描边不填充的空图，不算「一片黑」
			name: "只有 fill=none",
			svg:  `<svg viewBox="0 0 24 24"><path fill="none" d="M0 0"/></svg>`,
			want: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := iconIsFlatMonochrome([]byte(c.svg), "image/svg+xml")
			if got != c.want {
				t.Fatalf("iconIsFlatMonochrome = %v, want %v\nsvg: %s", got, c.want, c.svg)
			}
		})
	}
}

// makePNG 生成一张测试用的 PNG：底色 + 可选的前景方块。
func makePNG(t *testing.T, bg color.RGBA, fg *color.RGBA) []byte {
	t.Helper()
	const size = 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, bg)
		}
	}
	if fg != nil {
		for y := 8; y < 24; y++ {
			for x := 8; x < 24; x++ {
				img.Set(x, y, *fg)
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("生成 PNG 失败: %v", err)
	}
	return buf.Bytes()
}

func TestIconIsFlatMonochromePNG(t *testing.T) {
	black := color.RGBA{0, 0, 0, 255}
	white := color.RGBA{255, 255, 255, 255}
	moss := color.RGBA{47, 93, 70, 255}
	paper := color.RGBA{244, 239, 230, 255}

	cases := []struct {
		name string
		data []byte
		want bool
	}{
		// Windows 偶尔只给得到这么一张：整块黑，浅色主题下就是黑方块
		{"整块黑", makePNG(t, black, nil), true},
		{"整块白", makePNG(t, white, nil), true},
		// 黑底 + 黑前景仍是单色；这是「黑图标」最常见的形态
		{"黑底黑块", makePNG(t, black, &black), true},
		// 苔绿底 + 米白前景：两种颜色、都不极端，是真图标
		{"苔绿底米白前景", makePNG(t, moss, &paper), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := iconIsFlatMonochrome(c.data, "image/png")
			if got != c.want {
				t.Fatalf("iconIsFlatMonochrome = %v, want %v", got, c.want)
			}
		})
	}
}

// 第一轮搜索只认带配色的集合：arcticons / simple-icons / thesvg 都是单色稿。
func TestIconSearchCandidatesColorOnly(t *testing.T) {
	icons := []string{
		"arcticons:clash",    // 单色集
		"simple-icons:clash", // 单色集
		"thesvg:clash",       // 以描边稿为主
		"selfhst:clash",      // 彩色集
		"thesvg-color:clash", // 彩色集
	}

	all := iconSearchCandidates("Clash", icons, false)
	if len(all) != 5 {
		t.Fatalf("全集合应接受 5 个候选，实际 %d：%v", len(all), all)
	}

	colored := iconSearchCandidates("Clash", icons, true)
	want := []string{"selfhst:clash", "thesvg-color:clash"}
	if strings.Join(colored, "|") != strings.Join(want, "|") {
		t.Fatalf("colorOnly 应只留彩色集合 %v，实际 %v", want, colored)
	}
}

// 端到端：同一个搜索词下，Iconify 先给单色候选、再给彩色候选，
// colorOnly 那一轮必须跳过黑的、拿到彩色的。
func TestSearchIconByNameColorOnlySkipsMonochrome(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()

	mono := `<svg viewBox="0 0 24 24"><path fill="#181717" d="M12 0"/></svg>`
	colored := `<svg viewBox="0 0 24 24"><path fill="#2F5D46" d="M0 0"/><path fill="#F4EFE6" d="M1 1"/></svg>`

	var mu sync.Mutex
	var fetched []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/search"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"icons": []string{"selfhst:git", "logos:git"},
			})
		case strings.HasSuffix(r.URL.Path, ".svg"):
			mu.Lock()
			fetched = append(fetched, r.URL.Path)
			mu.Unlock()
			w.Header().Set("Content-Type", "image/svg+xml")
			// selfhst:git 给单色稿（模拟「品牌色就是黑」），logos:git 给彩色稿
			if strings.Contains(r.URL.Path, "selfhst") {
				_, _ = w.Write([]byte(mono))
				return
			}
			_, _ = w.Write([]byte(colored))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ts.Close)

	oldBase := iconifyBase
	iconifyBase = ts.URL
	defer func() { iconifyBase = oldBase }()

	data, mime, ok := searchIconByName(dir, "Git.Git", "Git", true)
	if !ok {
		t.Fatalf("应该跳过单色候选拿到彩色图标，请求过: %v", fetched)
	}
	if string(data) != colored {
		t.Fatalf("拿到的不是彩色那一份: %s", data)
	}
	if !strings.HasPrefix(mime, "image/") {
		t.Fatalf("mime 不对: %q", mime)
	}
	// 两个候选都要试过：先 selfhst（单色，被跳过），再 logos（彩色）
	if len(fetched) != 2 {
		t.Fatalf("应该试过 2 个候选，实际 %d：%v", len(fetched), fetched)
	}
}
