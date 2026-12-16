package gui

import (
	"bytes"
	"image/png"
	"regexp"
	"strconv"
	"strings"
)

// 为什么需要这一层：图标库里混着单色图标集。
//
//   - simple-icons 按品牌官方色出图，而不少品牌的官方色就是黑色（GitHub #181717、
//     Apple #000000、X #000000）；
//   - arcticons 整集是单色，放进 <img> 里没有 currentColor 可继承，就渲染成黑色。
//
// 结果是一屏里好几行黑图标。用户的原话是「黑色肯定不对，要它对应的彩色图标」。
// 所以取图时把「单色且极深/极浅」的图标降级为兜底：先找彩色的，实在没有再用它。
//
// 判断只看颜色，不看形状——这是刻意的：形状判断（是不是真齿轮、是不是 logo）
// 容易误杀，而「一块近乎单色的深/浅图当图标不好看」是稳定的结论。

var (
	svgHexColorRE = regexp.MustCompile(`(?i)#([0-9a-f]{6}|[0-9a-f]{3})(?:\b|[^0-9a-f])`)
	svgRGBColorRE = regexp.MustCompile(`(?i)rgba?\(\s*(\d{1,3})\s*[, ]\s*(\d{1,3})\s*[, ]\s*(\d{1,3})`)
	svgNamedRE    = regexp.MustCompile(`(?i)(?:fill|stroke|stop-color|color)\s*[:=]\s*["']?(white|black|silver|gray|grey|red|green|blue|orange|purple|yellow)`)
)

// 单色判定用的阈值。取「极深」与「极浅」两头：中间的灰、彩色都放过。
const (
	monoDarkLum  = 70.0  // 亮度低于它算黑
	monoLightLum = 235.0 // 高于它算白
)

// luminance 是感知亮度（Rec.601 权重），0–255。
func luminance(r, g, b float64) float64 { return 0.299*r + 0.587*g + 0.114*b }

// iconIsFlatMonochrome 判断图标是不是「近乎单色且极深/极浅」。
//
// 返回 true 表示这张图当图标用会是一团黑或一团白，应该降级成兜底。
func iconIsFlatMonochrome(data []byte, mime string) bool {
	if len(data) == 0 {
		return false
	}
	lower := strings.ToLower(mime)
	switch {
	case strings.Contains(lower, "svg"), bytes.Contains(data[:min(len(data), 512)], []byte("<svg")):
		return svgIsFlatMonochrome(data)
	case strings.Contains(lower, "png"):
		return pngIsFlatMonochrome(data)
	}
	return false
}

// svgIsFlatMonochrome 看 SVG 里出现的颜色是不是只剩一种深/浅色。
//
// 没有任何显式颜色时也算单色：SVG 默认 fill 是黑色，放在 <img> 里就是这个结果。
// currentColor 同理——<img> 不提供 color，浏览器按黑色处理。
func svgIsFlatMonochrome(data []byte) bool {
	text := string(data)

	colors := map[uint32]bool{}
	addRGB := func(r, g, b int) {
		colors[uint32(r>>3)<<10|uint32(g>>3)<<5|uint32(b>>3)] = true
	}

	for _, m := range svgHexColorRE.FindAllStringSubmatch(text, -1) {
		h := m[1]
		if len(h) == 3 {
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		}
		v, err := strconv.ParseUint(h, 16, 32)
		if err != nil {
			continue
		}
		addRGB(int(v>>16&0xff), int(v>>8&0xff), int(v&0xff))
	}
	for _, m := range svgRGBColorRE.FindAllStringSubmatch(text, -1) {
		r, _ := strconv.Atoi(m[1])
		g, _ := strconv.Atoi(m[2])
		b, _ := strconv.Atoi(m[3])
		addRGB(min(r, 255), min(g, 255), min(b, 255))
	}
	for _, m := range svgNamedRE.FindAllStringSubmatch(text, -1) {
		switch strings.ToLower(m[1]) {
		case "black":
			addRGB(0, 0, 0)
		case "white":
			addRGB(255, 255, 255)
		case "silver", "gray", "grey":
			addRGB(128, 128, 128)
		default:
			// 其余具名色是彩色，直接判定为「不单色」。
			return false
		}
	}

	if len(colors) == 0 {
		// 一个颜色都没写：默认黑。除非它压根没画东西（全 fill="none"）。
		return !strings.Contains(text, `fill="none"`) && !strings.Contains(text, `fill='none'`)
	}
	if len(colors) > 2 {
		return false
	}
	// 最多两种颜色时看它们是不是都挤在同一头（深或浅）。
	for c := range colors {
		r := float64(c>>10) * 255 / 31
		g := float64(c>>5&0x1f) * 255 / 31
		b := float64(c&0x1f) * 255 / 31
		l := luminance(r, g, b)
		if l > monoDarkLum && l < monoLightLum {
			return false
		}
	}
	return true
}

// pngIsFlatMonochrome 抽样统计 PNG 的颜色：几乎是同一种深/浅色就判单色。
func pngIsFlatMonochrome(data []byte) bool {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return false
	}
	b := img.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return true
	}
	step := 1
	if b.Dx() > 64 {
		step = 2
	}
	colors := map[uint32]int{}
	var sumLum float64
	var total int
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r, g, bl, a := img.At(x, y).RGBA()
			if a < 0x2000 {
				continue
			}
			rf, gf, bf := float64(r>>8), float64(g>>8), float64(bl>>8)
			colors[uint32(int(rf)>>3)<<10|uint32(int(gf)>>3)<<5|uint32(int(bf)>>3)]++
			sumLum += luminance(rf, gf, bf)
			total++
		}
	}
	if total == 0 {
		return true
	}
	if len(colors) > 3 {
		return false
	}
	avg := sumLum / float64(total)
	return avg < monoDarkLum || avg > monoLightLum
}
