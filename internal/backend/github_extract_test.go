package backend

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 体积上限要真的起作用：超过就报错，而不是把磁盘写满。
func TestCopyCapped(t *testing.T) {
	t.Run("未超限", func(t *testing.T) {
		var buf bytes.Buffer
		n, err := copyCapped(&buf, strings.NewReader("hello"), 10)
		if err != nil {
			t.Fatalf("未超限却报错: %v", err)
		}
		if n != 5 || buf.String() != "hello" {
			t.Errorf("写入 %d 字节 %q，want 5 字节 hello", n, buf.String())
		}
	})

	t.Run("刚好等于上限", func(t *testing.T) {
		var buf bytes.Buffer
		if _, err := copyCapped(&buf, strings.NewReader("12345"), 5); err != nil {
			t.Errorf("正好等于上限不该报错: %v", err)
		}
	})

	t.Run("超限", func(t *testing.T) {
		var buf bytes.Buffer
		_, err := copyCapped(&buf, strings.NewReader(strings.Repeat("x", 100)), 10)
		if err == nil {
			t.Fatal("超限必须报错，否则一次安装就能把磁盘写满")
		}
		if buf.Len() > 11 {
			t.Errorf("超限后仍写了 %d 字节，上限只该多读 1 字节用于判断", buf.Len())
		}
	})
}

// 解压 zip 时只取匹配的那个条目，且写到调用方给的路径——
// 不是条目自带的路径（那才是 zip slip）。
func TestExtractBinaryFromZip(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "asset.zip")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	entries := map[string]string{
		"README.md":        "readme",
		"sub/other.exe":    "wrong",
		"nested/tool.exe":  "right-binary",
		"../../evil.exe":   "evil",
	}
	for name, body := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(dir, "out", "tool.exe")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := extractBinaryFromZip(src, dest, "tool.exe"); err != nil {
		t.Fatalf("解压失败: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "right-binary" {
		t.Errorf("解出的内容 = %q，want right-binary", got)
	}
	// 档案里的 ../ 条目绝不能落到 dest 目录之外。
	for _, bad := range []string{
		filepath.Join(dir, "evil.exe"),
		filepath.Join(dir, "out", "evil.exe"),
		filepath.Join(filepath.Dir(dir), "evil.exe"),
	} {
		if _, err := os.Stat(bad); err == nil {
			t.Errorf("zip slip：%s 被写出来了", bad)
		}
	}
}

// 找不到目标二进制时要报错，而不是悄悄解出个别的文件。
func TestExtractBinaryFromZipMissing(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "asset.zip")
	f, _ := os.Create(src)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("something-else.txt")
	_, _ = w.Write([]byte("x"))
	_ = zw.Close()
	_ = f.Close()

	err := extractBinaryFromZip(src, filepath.Join(dir, "out.exe"), "tool.exe")
	if err == nil {
		t.Fatal("zip 里没有目标二进制时必须报错")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "out.exe")); statErr == nil {
		t.Error("报错时不该留下半成品文件")
	}
}
