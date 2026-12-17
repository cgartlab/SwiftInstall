//go:build windows

package gui

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/cgartlab/SwiftInstall/internal/pkgmeta"
)

// 从**已安装的程序本身**提取图标。
//
// 图标库（dashboard-icons / simple-icons）主要收自托管的开源服务，Windows 桌面
// 软件、尤其是国产软件基本没有条目——清单里 53 个软件一度有 24 个只能显示字母块。
// 但这些软件就装在这台机器上，图标本来就在它的 exe / ico 里。
//
// 做法：扫卸载表拿 DisplayIcon，用 SHGetFileInfo 取系统认定的图标，转成 PNG
// 交给前端。取不到仍然回退字母块——图标是装饰，任何一步失败都不该影响功能。

// iconMapOnce / iconMap 把「规范化显示名」映射到图标文件路径，只建一次。
var (
	iconMapOnce sync.Once
	iconMap     map[string]iconRef
	installDirs map[string]string
)

// installedIconFile 是本机提取图标的缓存文件名（与 icons.go 共用缓存目录）。
func installedIconFile(dir, id string) string {
	if dir == "" || id == "" {
		return ""
	}
	// 前缀带版本号：提取算法换过（DrawIconEx 修复前拿到的是整片黑），
	// 老缓存必须自然失效，否则用户要等一周缓存过期才看到彩色图标。
	return filepath.Join(dir, "inst3-"+sanitizeFileName(id)+".png")
}

// normalizeIconName 只保留字母、数字与中日韩字符。
//
// 早先只保留 ASCII：于是「微信」「网易云音乐」这类中文显示名全被规范化成空串，
// 永远匹配不上——而这恰好是图标库最缺、最需要从本机取的那一批。
func normalizeIconName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= 0x4e00 && r <= 0x9fff: // 汉字
			b.WriteRune(r)
		case r >= 0x3040 && r <= 0x30ff: // 日文假名
			b.WriteRune(r)
		}
	}
	return b.String()
}

// displayIconPath 把 DisplayIcon 的值（可能是 `"C:\a\b.exe",-1`）拆成
// 文件路径 + 资源索引。索引很重要：PowerToys 这类程序的图标不在文件默认位置上，
// 按默认图标取会得到一个纯黑方块。
func displayIconPath(v string) (string, int) {
	v = strings.TrimSpace(v)
	v = strings.Trim(v, `"`)
	if v == "" {
		return "", 0
	}
	index := 0
	if i := strings.LastIndex(v, ","); i > 0 {
		n, err := strconv.Atoi(strings.TrimSpace(v[i+1:]))
		if err == nil {
			index = n
			v = v[:i]
		}
	}
	v = strings.Trim(v, `"`)
	if fi, err := os.Stat(v); err != nil || fi.IsDir() {
		return "", 0
	}
	if index < 0 {
		index = 0
	}
	return v, index
}

// buildIconMap 扫卸载表，建立「规范化显示名 → 图标文件」。
func buildIconMap() {
	iconMap = map[string]iconRef{}
	installDirs = map[string]string{}
	roots := []struct {
		key  registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall`},
	}
	for _, root := range roots {
		k, err := registry.OpenKey(root.key, root.path, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		names, err := k.ReadSubKeyNames(-1)
		_ = k.Close()
		if err != nil {
			continue
		}
		for _, name := range names {
			sub, err := registry.OpenKey(root.key, root.path+`\`+name, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			display, _, _ := sub.GetStringValue("DisplayName")
			loc, _, _ := sub.GetStringValue("InstallLocation")
			icon, _, _ := sub.GetStringValue("DisplayIcon")
			_ = sub.Close()
			key := normalizeIconName(display)
			// 安装目录与图标分开记：有的程序有 InstallLocation 却没有 DisplayIcon
			// （PowerToys 的 "PowerToys (Preview)" 项就是），这时目录仍然有用。
			if key != "" && loc != "" {
				if _, exists := installDirs[key]; !exists {
					if fi, err := os.Stat(loc); err == nil && fi.IsDir() {
						installDirs[key] = loc
					}
				}
			}
			if display == "" || icon == "" || key == "" {
				continue
			}
			path, index := displayIconPath(icon)
			if path == "" {
				continue
			}
			if _, exists := iconMap[key]; !exists {
				iconMap[key] = iconRef{path: path, index: index}
			}

		}
	}
}

// iconCandidates 生成用于匹配卸载表的名字，中文名优先。
func iconCandidates(id string) []string {
	var out []string
	add := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	if d := pkgmeta.Display(id); d != "" {
		add(d)
	}
	segs := strings.FieldsFunc(id, func(r rune) bool { return r == '.' || r == '/' })
	if len(segs) > 0 {
		add(segs[len(segs)-1])
	}
	if len(segs) > 1 {
		add(strings.Join(segs, " "))
	}
	return out
}

// installedIconPaths 给出这个软件在本机可能的图标来源，按可信度排序。
//
// 返回多个而不是一个：某个 DisplayIcon 存在但取不出图标时，还要能试下一个，
// 否则一次失败就白白回退到字母块。
func installedIconPaths(id string) []iconRef {
	iconMapOnce.Do(buildIconMap)
	if len(iconMap) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []iconRef
	push := func(r iconRef) {
		k := r.path + "#" + strconv.Itoa(r.index)
		if r.path == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, r)
	}
	// 1) 开始菜单快捷方式优先：它指向真正的程序 exe。
	//    卸载表的 DisplayIcon 有时指向安装包（PowerToys 就是），取到的是安装器图标。
	for _, p := range startMenuIconPaths(id) {
		push(iconRef{path: p})
	}
	cands := iconCandidates(id)
	// 2) 安装目录里的同名 exe。
	//    卸载表的 DisplayIcon 有时指向安装包（PowerToys 就是），取到的是安装器图标
	//    甚至是空白；真正的程序在 InstallLocation 下。
	for _, c := range cands {
		n := normalizeIconName(c)
		if len(n) < 3 {
			continue
		}
		for key, dir := range installDirs {
			if !strings.Contains(key, n) {
				continue
			}
			for _, exe := range exesIn(dir, n) {
				push(iconRef{path: exe})
			}
		}
	}
	// 3) 卸载表里登记的图标文件。
	for _, c := range cands {
		if n := normalizeIconName(c); n != "" {
			if r, ok := iconMap[n]; ok {
				push(r)
			}
		}
	}
	for _, c := range cands {
		n := normalizeIconName(c)
		if len(n) < 3 {
			continue
		}
		for name, r := range iconMap {
			if len(name) >= 3 && (strings.Contains(name, n) || strings.Contains(n, name)) {
				push(r)
			}
		}
	}
	// 快捷方式排到最后。对 .lnk 直接取图标，拿到的是资源管理器画的那张——
	// 右下角带一个快捷方式箭头。用户看到的「图标上有个小箭头」就是这么来的。
	// 程序自己的 exe 才是干净的，所以只要 exe 能取到就不该用 .lnk。
	sort.SliceStable(out, func(i, j int) bool {
		return !isLnkPath(out[i].path) && isLnkPath(out[j].path)
	})
	return out
}

// isLnkPath 判断是不是快捷方式文件。
func isLnkPath(p string) bool {
	return strings.HasSuffix(strings.ToLower(p), ".lnk")
}

// ----- 系统 API -----

// shell32GetFileInfo：SHGetFileInfoW 属于 shell32，不在 user32。
var (
	shell32GetFileInfo   = loadProc("shell32.dll", "SHGetFileInfoW")
	shell32ExtractIconEx = loadProc("shell32.dll", "ExtractIconExW")
	user32GetIconInfo    = loadProc("user32.dll", "GetIconInfo")
	user32DestroyIcon    = loadProc("user32.dll", "DestroyIcon")
	// PrivateExtractIconsW 可以按指定尺寸取图标（ExtractIconEx 只给 32×32）。
	// 现代软件的大尺寸图标往往是彩色 PNG 资源，而 32×32 那份常常是低配单色稿——
	// 用户看到的「黑图标」多半就是取了小的那份。未文档化但长期稳定。
	user32PrivateExtractIcons = loadProc("user32.dll", "PrivateExtractIconsW")
	gdi32GetObject            = loadProc("gdi32.dll", "GetObjectW")
	gdi32GetDIBits            = loadProc("gdi32.dll", "GetDIBits")
	gdi32CreateCompatDC       = loadProc("gdi32.dll", "CreateCompatibleDC")
	gdi32DeleteDC             = loadProc("gdi32.dll", "DeleteDC")
	gdi32DeleteObject         = loadProc("gdi32.dll", "DeleteObject")
	gdi32CreateDIBSection     = loadProc("gdi32.dll", "CreateDIBSection")
	gdi32SelectObject         = loadProc("gdi32.dll", "SelectObject")
	user32DrawIconEx          = loadProc("user32.dll", "DrawIconEx")
)

// loadProc 取系统 DLL 的导出函数，取不到返回 nil，调用方跳过。
//
// 刻意不 panic：图标是装饰，不是功能。为了一个图标让整个程序在 init 阶段崩掉，
// 是拿核心功能去赌一个可选细节（我第一版就这么干的，启动直接 panic）。
func loadProc(dll, name string) *windows.LazyProc {
	p := windows.NewLazySystemDLL(dll).NewProc(name)
	if err := p.Find(); err != nil {
		return nil
	}
	return p
}

// iconRef 是一个图标来源：文件 + 资源索引。
type iconRef struct {
	path  string
	index int
}

type shFileInfo struct {
	hIcon         uintptr
	iIcon         int32
	dwAttributes  uint32
	szDisplayName [260]uint16
	szTypeName    [80]uint16
}

type iconInfo struct {
	fIcon    int32
	hbmMask  uintptr
	hbmColor uintptr
}

type bitmapInfo struct {
	bmiHeader bitmapInfoHeader
	bmiColors [4]uint32
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type gdiBitmap struct {
	bmType       int32
	bmWidth      int32
	bmHeight     int32
	bmWidthBytes int32
	bmPlanes     uint16
	bmBitsPixel  uint16
	bmBits       uintptr
}

const (
	shgfiIcon      = 0x00000100
	shgfiLargeIcon = 0x00000000
	dibRGBColors   = 0
)

// extractIconPNG 提取图标；纯黑结果视为失败（宁可回退字母块，也不显示黑方块）。
//
// 顺序：大尺寸（256/128/48，通常是彩色）→ 按资源索引的 32×32 → 资源管理器给的图标。
// 大尺寸排在前面是因为低分辨率那份经常是单色稿，直接用它就是用户看到的一片黑。
func extractIconPNG(ref iconRef) ([]byte, error) {
	if data, err := extractViaPrivate(ref); err == nil && !blankIcon(data) {
		return data, nil
	}
	if data, err := extractViaIndex(ref); err == nil && !blankIcon(data) {
		return data, nil
	}
	data, err := extractViaShell(ref.path)
	if err != nil {
		return nil, err
	}
	if blankIcon(data) {
		return nil, os.ErrNotExist
	}
	return data, nil
}

// extractViaPrivate 用 PrivateExtractIconsW 按尺寸取图标。
//
// 由大到小试：256 命中就说明这个软件带高清彩色图标，没必要再用小的。
func extractViaPrivate(ref iconRef) ([]byte, error) {
	if user32PrivateExtractIcons == nil {
		return nil, os.ErrNotExist
	}
	p, err := windows.UTF16PtrFromString(ref.path)
	if err != nil {
		return nil, err
	}
	for _, size := range []uintptr{256, 128, 48} {
		var hIcon uintptr
		var iconID uint32
		n, _, _ := user32PrivateExtractIcons.Call(
			uintptr(unsafe.Pointer(p)),
			uintptr(ref.index),
			size, size,
			uintptr(unsafe.Pointer(&hIcon)),
			uintptr(unsafe.Pointer(&iconID)),
			1, 0,
		)
		if n == 0 || hIcon == 0 {
			continue
		}
		data, err := hiconPNG(hIcon)
		if user32DestroyIcon != nil {
			user32DestroyIcon.Call(hIcon)
		}
		if err == nil && len(data) > 0 {
			return data, nil
		}
	}
	return nil, os.ErrNotExist
}

// extractViaIndex 用 ExtractIconExW 按资源索引取图标。
func extractViaIndex(ref iconRef) ([]byte, error) {
	if shell32ExtractIconEx == nil {
		return nil, os.ErrNotExist
	}
	p, err := windows.UTF16PtrFromString(ref.path)
	if err != nil {
		return nil, err
	}
	var large, small uintptr
	n, _, _ := shell32ExtractIconEx.Call(uintptr(unsafe.Pointer(p)), uintptr(ref.index),
		uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1)
	if large != 0 {
		defer user32DestroyIcon.Call(large)
	}
	if small != 0 {
		defer user32DestroyIcon.Call(small)
	}
	if n == 0 {
		return nil, os.ErrNotExist
	}
	h := large
	if h == 0 {
		h = small
	}
	if h == 0 {
		return nil, os.ErrNotExist
	}
	return hiconPNG(h)
}

// extractViaShell 取文件在资源管理器里显示的图标。
func extractViaShell(path string) ([]byte, error) {
	if shell32GetFileInfo == nil || user32GetIconInfo == nil || gdi32GetDIBits == nil {
		return nil, os.ErrNotExist
	}
	if fi, err := os.Stat(path); err != nil || fi.IsDir() {
		return nil, os.ErrNotExist
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	var info shFileInfo
	r, _, _ := shell32GetFileInfo.Call(uintptr(unsafe.Pointer(name)), 0,
		uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), shgfiIcon|shgfiLargeIcon)
	if r == 0 || info.hIcon == 0 {
		return nil, os.ErrNotExist
	}
	defer user32DestroyIcon.Call(info.hIcon)
	return hiconPNG(info.hIcon)
}

// diNormal 是 DrawIconEx 的绘制标志：DI_NORMAL = 图像 + 掩码。
const diNormal = 0x0003

// hiconPNGDraw 用 DrawIconEx 把图标画到 32 位 DIB 上再编码。
//
// 为什么不用更直接的 GetDIBits：原来直接读 GetIconInfo 给的颜色位图，看着合理，
// 实测却只得到一片黑——现代软件的大图标是 PNG 资源，那种情况下颜色位图读不出内容。
// 同一个 exe，.NET 的 Icon.ToBitmap（内部就是 DrawIconEx）能拿到 190+ 种颜色，
// 我们只拿到 2 种。改成同样的画法后两者一致。
//
// 图标不带 alpha 时（老式图标）用掩码位图补透明度：掩码为 0 的像素才是要画的。
func hiconPNGDraw(hIcon uintptr) ([]byte, error) {
	if hIcon == 0 || user32GetIconInfo == nil || gdi32GetObject == nil ||
		gdi32CreateDIBSection == nil || gdi32CreateCompatDC == nil ||
		gdi32SelectObject == nil || user32DrawIconEx == nil {
		return nil, os.ErrNotExist
	}
	var ii iconInfo
	if ok, _, _ := user32GetIconInfo.Call(hIcon, uintptr(unsafe.Pointer(&ii))); ok == 0 {
		return nil, os.ErrNotExist
	}
	if ii.hbmColor != 0 {
		defer gdi32DeleteObject.Call(ii.hbmColor)
	}
	if ii.hbmMask != 0 {
		defer gdi32DeleteObject.Call(ii.hbmMask)
	}
	if ii.hbmColor == 0 {
		return nil, os.ErrNotExist
	}
	var bm gdiBitmap
	if r, _, _ := gdi32GetObject.Call(ii.hbmColor, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return nil, os.ErrNotExist
	}
	w, h := int(bm.bmWidth), int(bm.bmHeight)
	if w <= 0 || h <= 0 || w > 512 || h > 512 {
		return nil, os.ErrNotExist
	}

	var bi bitmapInfo
	bi.bmiHeader.biSize = uint32(unsafe.Sizeof(bitmapInfoHeader{}))
	bi.bmiHeader.biWidth = int32(w)
	bi.bmiHeader.biHeight = int32(-h) // 负数 = 自上而下
	bi.bmiHeader.biPlanes = 1
	bi.bmiHeader.biBitCount = 32
	bi.bmiHeader.biCompression = dibRGBColors

	var bits unsafe.Pointer
	hbmp, _, _ := gdi32CreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0,
		uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbmp == 0 || bits == nil {
		return nil, os.ErrNotExist
	}
	defer gdi32DeleteObject.Call(hbmp)

	dc, _, _ := gdi32CreateCompatDC.Call(0)
	if dc == 0 {
		return nil, os.ErrNotExist
	}
	defer gdi32DeleteDC.Call(dc)
	old, _, _ := gdi32SelectObject.Call(dc, hbmp)
	defer gdi32SelectObject.Call(dc, old)

	if r, _, _ := user32DrawIconEx.Call(dc, 0, 0, hIcon,
		uintptr(w), uintptr(h), 0, 0, diNormal); r == 0 {
		return nil, os.ErrNotExist
	}

	buf := unsafe.Slice((*byte)(bits), w*h*4)
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	anyAlpha := false
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			b, g, r, a := buf[i], buf[i+1], buf[i+2], buf[i+3]
			if a != 0 {
				anyAlpha = true
			}
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = r, g, b, a
		}
	}

	// 没有 alpha 通道：用掩码决定透明度（掩码位为 0 表示这个像素要画）。
	if !anyAlpha {
		if ii.hbmMask != 0 && gdi32GetDIBits != nil {
			mbuf := make([]byte, w*h*4)
			if r, _, _ := gdi32GetDIBits.Call(dc, ii.hbmMask, 0, uintptr(h),
				uintptr(unsafe.Pointer(&mbuf[0])), uintptr(unsafe.Pointer(&bi)),
				dibRGBColors); r != 0 {
				for y := 0; y < h; y++ {
					for x := 0; x < w; x++ {
						i := (y*w + x) * 4
						o := img.PixOffset(x, y)
						if mbuf[i] == 0 {
							img.Pix[o+3] = 255
						} else {
							img.Pix[o+3] = 0
						}
					}
				}
			}
		} else {
			for i := 3; i < len(img.Pix); i += 4 {
				img.Pix[i] = 255
			}
		}
	}

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// hiconPNG 把 HICON 转成 PNG 字节。
func hiconPNG(hIcon uintptr) ([]byte, error) {
	if data, err := hiconPNGDraw(hIcon); err == nil && len(data) > 0 {
		return data, nil
	}
	if hIcon == 0 || user32GetIconInfo == nil || gdi32GetDIBits == nil {
		return nil, os.ErrNotExist
	}
	var ii iconInfo
	if ok, _, _ := user32GetIconInfo.Call(hIcon, uintptr(unsafe.Pointer(&ii))); ok == 0 {
		return nil, os.ErrNotExist
	}
	if ii.hbmColor != 0 {
		defer gdi32DeleteObject.Call(ii.hbmColor)
	}
	if ii.hbmMask != 0 {
		defer gdi32DeleteObject.Call(ii.hbmMask)
	}
	if ii.hbmColor == 0 {
		return nil, os.ErrNotExist
	}
	var bm gdiBitmap
	if r, _, _ := gdi32GetObject.Call(ii.hbmColor, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return nil, os.ErrNotExist
	}
	w, h := int(bm.bmWidth), int(bm.bmHeight)
	if w <= 0 || h <= 0 || w > 512 || h > 512 {
		return nil, os.ErrNotExist
	}

	bmi := bitmapInfoHeader{
		biSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		biWidth:       int32(w),
		biHeight:      int32(-h), // 负数 = 自上而下
		biPlanes:      1,
		biBitCount:    32,
		biCompression: dibRGBColors,
	}
	buf := make([]byte, w*h*4)
	dc, _, _ := gdi32CreateCompatDC.Call(0)
	if dc == 0 {
		return nil, os.ErrNotExist
	}
	defer gdi32DeleteDC.Call(dc)
	if r, _, _ := gdi32GetDIBits.Call(dc, ii.hbmColor, 0, uintptr(h),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bmi)), dibRGBColors); r == 0 {
		return nil, os.ErrNotExist
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	anyAlpha := false
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			b, g, r, a := buf[i], buf[i+1], buf[i+2], buf[i+3]
			if a != 0 {
				anyAlpha = true
			}
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = r, g, b, a
		}
	}
	// 32 位图标偶尔不带 alpha：全透明就当全不透明，否则整个图标会看不见。
	if !anyAlpha {
		for i := 3; i < len(img.Pix); i += 4 {
			img.Pix[i] = 255
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// startMenuIconPaths 在开始菜单里找同名快捷方式。
//
// 很多桌面软件（Everything、欧路词典、TrafficMonitor…）的卸载表里没有
// DisplayIcon，或者名字对不上，但它们在开始菜单里都有一个 .lnk。
// SHGetFileInfo 对 .lnk 返回的就是它指向程序的图标——直接拿 .lnk 当图标源，
// 不用解析快捷方式结构。
func startMenuIconPaths(id string) []string {
	cands := iconCandidates(id)
	want := map[string]bool{}
	for _, c := range cands {
		if n := normalizeIconName(c); len(n) >= 3 {
			want[n] = true
		}
	}
	if len(want) == 0 {
		return nil
	}
	var roots []string
	if v := os.Getenv("ProgramData"); v != "" {
		roots = append(roots, filepath.Join(v, `Microsoft\Windows\Start Menu\Programs`))
	}
	if v := os.Getenv("APPDATA"); v != "" {
		roots = append(roots, filepath.Join(v, `Microsoft\Windows\Start Menu\Programs`))
	}

	var out []string
	seen := map[string]bool{}
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if !strings.EqualFold(filepath.Ext(path), ".lnk") {
				return nil
			}
			base := normalizeIconName(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
			if base == "" {
				return nil
			}
			for n := range want {
				if base == n || strings.HasPrefix(base, n) || strings.Contains(base, n) {
					if !seen[path] {
						seen[path] = true
						out = append(out, path)
					}
					break
				}
			}
			return nil
		})
	}
	return out
}

// blankIcon 判断提取结果是不是一整块纯色（典型的「取错了资源」）。
//
// 只拒「几乎没有内容」的图：不透明像素里几乎没有彩色就判定失败，宁可回退到
// 图标库或字母块，也不要在列表里摆一个纯色方块。
//
// 刻意**不**拒「双色图标」：很多官方图标本来就是黑白两色（mkcert 是黑底白钥匙、
// Unity 是纯色 U 标），把它们一并拒掉会让命中从 46 掉到 36——用户要的是
// 「用原本的官方图标」，而不是「我觉得好看才算」。
func blankIcon(data []byte) bool {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return true
	}
	b := img.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return true
	}
	var colored int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a > 0x8000 && (r > 0x0800 || g > 0x0800 || bl > 0x0800) {
				colored++
			}
		}
	}
	return colored < 8
}

// exesIn 在安装目录里找名字像这个软件的可执行文件（最多两层，避免全盘扫描）。
//
// 名字完全等于候选的排前面：PowerToys 目录里有一堆 PowerToys.XXX.exe 辅助程序，
// 真正的 PowerToys.exe 排在后面，先取到的辅助程序图标往往是空白的。
func exesIn(dir, want string) []string {
	var exact, fuzzy []string
	sep := string(os.PathSeparator)
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		if rel != "." && len(strings.Split(rel, sep)) > 2 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".exe") {
			return nil
		}
		base := normalizeIconName(strings.TrimSuffix(filepath.Base(path), ".exe"))
		switch {
		case base == want:
			exact = append(exact, path)
		case strings.Contains(base, want) || strings.Contains(want, base):
			fuzzy = append(fuzzy, path)
		}
		return nil
	})
	out := append(exact, fuzzy...)
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}
