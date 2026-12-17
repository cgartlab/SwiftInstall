package gui

import (
	"io/fs"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 对比度是 docs/DESIGN-SYSTEM.md §四 里自己写的承诺（正文 ≥ 4.5:1）。
// 弱文字（--faint / --copper）曾经是 2.66 / 3.45，用在 11–12px 的标签上，
// 眼睛看得出「这行字很淡」，但读起来费劲——这正是 AA 要拦的情况。
//
// 这条测试把配对钉住：改 CSS 里的颜色就得同步这里，否则报错。
// 同时保证没人把旧值改回去。

// relativeLuminance 按 WCAG 2.x 的定义算相对亮度。
func relativeLuminance(hex string) float64 {
	hex = strings.TrimPrefix(strings.ToLower(hex), "#")
	if len(hex) != 6 {
		return 0
	}
	channel := func(i int) float64 {
		v, _ := strconv.ParseInt(hex[i:i+2], 16, 32)
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(0) + 0.7152*channel(2) + 0.0722*channel(4)
}

// contrastRatio 返回两色之间的对比度（1–21）。
func contrastRatio(fg, bg string) float64 {
	a, b := relativeLuminance(fg), relativeLuminance(bg)
	hi, lo := math.Max(a, b), math.Min(a, b)
	return (hi + 0.05) / (lo + 0.05)
}

func readAssetForTest(t *testing.T, name string) string {
	t.Helper()
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	b, err := fs.ReadFile(sub, name)
	if err != nil {
		t.Fatalf("读取 %s: %v", name, err)
	}
	return string(b)
}

func TestTextTokensMeetWCAGAA(t *testing.T) {
	css := readAssetForTest(t, "styles.css")

	pairs := []struct {
		name    string
		fgToken string
		fg      string
		bgToken string
		bg      string
	}{
		// 亮色：--panel 比 --paper 更浅，是最坏情况。
		{"亮色 faint / panel", "faint", "#6B6356", "panel", "#FBF8F1"},
		{"亮色 faint / paper", "faint", "#6B6356", "paper", "#F4EFE6"},
		{"亮色 copper / panel", "copper", "#8C5F1E", "panel", "#FBF8F1"},
		{"亮色 copper / paper", "copper", "#8C5F1E", "paper", "#F4EFE6"},
		{"亮色 muted / panel", "muted", "#6E6B60", "panel", "#FBF8F1"},
		// 暗色。
		{"暗色 faint / panel", "faint", "#9C947F", "panel", "#1D1A13"},
		{"暗色 faint / paper", "faint", "#9C947F", "paper", "#16140F"},
		{"暗色 copper / panel", "copper", "#D6A45E", "panel", "#1D1A13"},
	}

	for _, p := range pairs {
		// 1) CSS 里必须真的还是这个值（否则下面算的比值没有意义）。
		re := regexp.MustCompile(`(?i)--` + p.fgToken + `\s*:\s*` + p.fg)
		if !re.MatchString(css) {
			t.Errorf("%s：styles.css 里找不到 --%s: %s（改了颜色就要同步这条测试）", p.name, p.fgToken, p.fg)
			continue
		}
		// 2) 比值必须达标。
		if r := contrastRatio(p.fg, p.bg); r < 4.5 {
			t.Errorf("%s：%s on %s = %.2f，低于 WCAG AA 的 4.5", p.name, p.fg, p.bg, r)
		}
	}
}

// 四个独立页面各自带一份内联调色板，历史上和 styles.css 漂移过
// （--faint 停在旧值 #9A9384 / #6F6858，对比度 2.66）。这里钉住它们。
// 子页面曾经各自带一份内联调色板，`--faint` 停在旧值（2.66:1）。
// 现在 paper / ink / muted / faint / line 统一由 styles.css 提供，页面不再声明；
// 万一以后又有人加回一份，取值必须是达标的那个。
func TestStandalonePagesUseAccessibleFaint(t *testing.T) {
	approved := map[string]bool{"#6B6356": true, "#9C947F": true}
	re := regexp.MustCompile(`(?i)--faint\s*:\s*(#[0-9A-Fa-f]{6})`)

	for _, page := range []string{"audit.html", "health.html", "share.html", "swap.html", "toollists.html"} {
		for _, h := range re.FindAllStringSubmatch(readAssetForTest(t, page), -1) {
			if !approved[strings.ToUpper(h[1])] {
				t.Errorf("%s：--faint 用了 %s，只允许 %v（否则弱文字低于 4.5:1）", page, h[1], approved)
			}
		}
	}
}

// 已知不达标的旧值不该再出现在任何界面资源里。
func TestNoKnownLowContrastColors(t *testing.T) {
	for _, name := range []string{
		"styles.css", "health.html", "share.html", "swap.html", "toollists.html", "cmdk.js",
	} {
		src := strings.ToUpper(readAssetForTest(t, name))
		for _, bad := range []string{"#9A9384", "#6F6858", "#A9762A"} {
			if strings.Contains(src, bad) {
				t.Errorf("%s 里还有低对比度的 %s", name, bad)
			}
		}
	}
}

// 子页面的 chip 用 --amber 写在 --amber-soft 底上，字号 11–12px。
// 这一对是页面自己的 token（styles.css 里叫 --copper），所以单独钉：
// 旧的 #A9762A 在 #F4EAD8 上只有 3.31:1，换掉后是 4.67:1。
func TestSubpageAmberChipMeetsAA(t *testing.T) {
	for _, page := range []string{"audit.html", "health.html", "share.html", "swap.html", "toollists.html"} {
		src := readAssetForTest(t, page)
		fg, bg := firstTokenHex(src, "amber"), firstTokenHex(src, "amber-soft")
		if fg == "" || bg == "" {
			continue // 这个页面没有这对 token
		}
		if r := contrastRatio(fg, bg); r < 4.5 {
			t.Errorf("%s: --amber %s on --amber-soft %s = %.2f，低于 4.5", page, fg, bg, r)
		}
	}
}

// firstTokenHex 取页面里某个自定义属性的第一个取值（亮色那套）。
func firstTokenHex(src, token string) string {
	re := regexp.MustCompile(`(?i)--` + regexp.QuoteMeta(token) + `\s*:\s*(#[0-9A-Fa-f]{6})`)
	if m := re.FindStringSubmatch(src); m != nil {
		return strings.ToUpper(m[1])
	}
	return ""
}
