//go:build gui && windows

package desktop

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

// 窗口图标是运行时从内嵌的 app.ico 落盘再交给 Win32 的，
// 内嵌文件一旦丢失或换成非 ICO，标题栏会静默退回系统默认图标——
// 这种失败没有报错、只在界面上看得出来，所以用测试把它钉住。
func TestTrayIconIsValidICO(t *testing.T) {
	if len(trayIcon) < 6 {
		t.Fatal("内嵌的 app.ico 是空的")
	}
	// ICO 头：保留位 0、类型 1（图标）、图像数 > 0
	if reserved := binary.LittleEndian.Uint16(trayIcon[0:2]); reserved != 0 {
		t.Fatalf("ICO 保留位应为 0，实际 %d", reserved)
	}
	if kind := binary.LittleEndian.Uint16(trayIcon[2:4]); kind != 1 {
		t.Fatalf("ICO 类型应为 1（图标），实际 %d", kind)
	}
	count := binary.LittleEndian.Uint16(trayIcon[4:6])
	if count == 0 {
		t.Fatal("ICO 里没有任何尺寸")
	}
	if len(trayIcon) < 6+16*int(count) {
		t.Fatalf("ICO 目录声明 %d 档，但文件长度只有 %d 字节", count, len(trayIcon))
	}
}

// iconFile 要把内嵌图标原样写出来；写坏了窗口图标就成了空白。
func TestIconFileRoundTrip(t *testing.T) {
	path, err := iconFile()
	if err != nil {
		t.Fatalf("写临时图标文件失败: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读回临时图标文件失败: %v", err)
	}
	if !bytes.Equal(got, trayIcon) {
		t.Fatalf("临时文件内容与内嵌图标不一致：写 %d 字节，内嵌 %d 字节", len(got), len(trayIcon))
	}
}
