package gui

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

// 提取出来的图标必须是「有内容的」而不是一个纯色方块。
// 实测 PowerToys 曾被提取成一整块黑色：32 位 DIB 全零 + alpha 全 255。
func TestExtractedIconLooksSane(t *testing.T) {
	if os.Getenv("LOCALAPPDATA") == "" {
		t.Skip("仅 Windows")
	}
	ids := []string{"Microsoft.PowerToys", "Git.Git", "7zip.7zip", "Voidtools.Everything"}
	checked := 0
	for _, id := range ids {
		paths := installedIconPaths(id)
		if len(paths) == 0 {
			t.Logf("%s: 未找到本机图标源", id)
			continue
		}
		var data []byte
		var err error
		for _, ref := range paths {
			data, err = extractIconPNG(ref)
			if err == nil && len(data) > 0 {
				break
			}
		}
		if err != nil || len(data) == 0 {
			t.Logf("%s: 所有候选都失败 %v", id, err)
			continue
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: PNG 解码失败 %v", id, err)
		}
		b := img.Bounds()
		var nonBlack, opaque int
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, a := img.At(x, y).RGBA()
				if a > 0x8000 {
					opaque++
				}
				if r != 0 || g != 0 || bl != 0 {
					nonBlack++
				}
			}
		}
		total := b.Dx() * b.Dy()
		t.Logf("%s: %dx%d 不透明=%d/%d 非黑=%d", id, b.Dx(), b.Dy(), opaque, total, nonBlack)
		if opaque > 0 && nonBlack == 0 {
			t.Errorf("%s: 提取到一整块纯黑（%d 个不透明像素全为 0,0,0）", id, opaque)
		}
		checked++
	}
	if checked == 0 {
		t.Skip("本机没有可用的图标源")
	}
}
