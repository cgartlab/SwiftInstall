package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// maxChecksumBytes bounds the checksum file (1 MB): it is a few hundred bytes of
// text for a dozen artifacts.
const maxChecksumBytes = 1 << 20

// downloadTo fetches rawURL into dest. The bytes go to dest+".part" first and
// are renamed only once the whole body has arrived, so an interrupted download
// never leaves a half-written file that looks complete.
//
// It returns the number of bytes written.
func downloadTo(ctx context.Context, client *http.Client, rawURL, dest string, maxBytes int64) (int64, error) {
	name := filepath.Base(dest)
	if err := validateAssetURL(rawURL); err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, fmt.Errorf("下载 %s 失败：无法构造请求（%v）", name, err)
	}
	req.Header.Set("User-Agent", "SwiftInstall/"+shortVersion(CurrentVersion()))

	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return 0, fmt.Errorf("下载 %s 超时（网络太慢或代理不通）", name)
		}
		return 0, fmt.Errorf("下载 %s 失败（网络错误）：%v", name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("下载 %s 失败：GitHub 返回 HTTP %d", name, resp.StatusCode)
	}
	if resp.ContentLength > maxBytes {
		return 0, fmt.Errorf("下载 %s 被拒绝：文件 %.1f MB 超过上限 %d MB", name, float64(resp.ContentLength)/(1<<20), maxBytes>>20)
	}

	part := dest + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, fmt.Errorf("下载 %s 失败：无法写入 %s（%v）", name, part, err)
	}
	// Read at most maxBytes+1 so an over-size body is detected instead of
	// filling the disk.
	written, copyErr := io.Copy(f, io.LimitReader(resp.Body, maxBytes+1))
	syncErr := f.Sync()
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(part)
		return written, fmt.Errorf("下载 %s 失败：传输中断（%v），已删除未完成的文件", name, copyErr)
	}
	if syncErr != nil || closeErr != nil {
		_ = os.Remove(part)
		return written, fmt.Errorf("下载 %s 失败：写入磁盘出错（%v）", name, firstErr(syncErr, closeErr))
	}
	if written > maxBytes {
		_ = os.Remove(part)
		return written, fmt.Errorf("下载 %s 被拒绝：文件超过上限 %d MB，已删除", name, maxBytes>>20)
	}
	if written == 0 {
		_ = os.Remove(part)
		return 0, fmt.Errorf("下载 %s 失败：收到的是空文件", name)
	}

	// os.Rename does not overwrite on Windows, so clear a previous attempt.
	if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
		_ = os.Remove(part)
		return written, fmt.Errorf("下载 %s 失败：无法替换旧文件（%v）", name, err)
	}
	if err := os.Rename(part, dest); err != nil {
		_ = os.Remove(part)
		return written, fmt.Errorf("下载 %s 失败：无法保存到 %s（%v）", name, dest, err)
	}
	return written, nil
}

func firstErr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

// parseChecksums reads `sha256sum` output: "<hex>  <filename>" or
// "<hex> *<filename>", with CRLF tolerated and comments skipped. Keys are
// lower-cased base names; values are lower-case hex digests.
func parseChecksums(data []byte) map[string]string {
	sums := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		digest := strings.ToLower(fields[0])
		if len(digest) != sha256.Size*2 || !isHex(digest) {
			continue
		}
		name := strings.TrimPrefix(fields[len(fields)-1], "*")
		name = strings.ToLower(filepath.Base(name))
		if name == "" || name == "." {
			continue
		}
		sums[name] = digest
	}
	return sums
}

func isHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// fetchChecksums downloads the release's SHA256SUMS file and parses it.
func fetchChecksums(ctx context.Context, client *http.Client, rawURL string) (map[string]string, error) {
	if err := validateAssetURL(rawURL); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("下载校验文件 SHA256SUMS 失败：无法构造请求（%v）", err)
	}
	req.Header.Set("User-Agent", "SwiftInstall/"+shortVersion(CurrentVersion()))
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载校验文件 SHA256SUMS 失败（网络错误）：%v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载校验文件 SHA256SUMS 失败：HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksumBytes+1))
	if err != nil {
		return nil, fmt.Errorf("下载校验文件 SHA256SUMS 失败：读取内容出错（%v）", err)
	}
	if len(data) > maxChecksumBytes {
		return nil, fmt.Errorf("下载校验文件 SHA256SUMS 失败：文件异常地大（超过 %d KB）", maxChecksumBytes>>10)
	}
	sums := parseChecksums(data)
	if len(sums) == 0 {
		return nil, fmt.Errorf("下载校验文件 SHA256SUMS 失败：文件里没有任何可用的校验和")
	}
	return sums, nil
}

// verifySHA256 rejects a file whose digest does not match the published one.
// This is the gate that stands between a corrupted (or substituted) download and
// the user's installed program, so the error explains exactly what happened.
func verifySHA256(path, want string) error {
	got, err := fileSHA256(path)
	if err != nil {
		return fmt.Errorf("SHA256 校验失败：无法读取下载的文件（%v）", err)
	}
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("SHA256 校验失败：下载的文件与发行版公布的校验和不一致（期望 %s…，实际 %s…），已拒绝安装；请重试或手动从 GitHub Releases 下载", short(want), short(got))
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

// executableMagic is the leading signature each platform's executable has.
// Checking it stops an HTML error page or a zip archive from being installed as
// the program when a mirror or proxy answers with something unexpected.
func executableMagic(goos string) [][]byte {
	switch goos {
	case "windows":
		return [][]byte{[]byte("MZ")}
	case "darwin":
		return [][]byte{
			{0xFE, 0xED, 0xFA, 0xCE}, // Mach-O 32-bit big endian
			{0xCE, 0xFA, 0xED, 0xFE}, // Mach-O 32-bit little endian
			{0xFE, 0xED, 0xFA, 0xCF}, // Mach-O 64-bit big endian
			{0xCF, 0xFA, 0xED, 0xFE}, // Mach-O 64-bit little endian
			{0xCA, 0xFE, 0xBA, 0xBE}, // universal binary
		}
	case "linux":
		return [][]byte{{0x7F, 'E', 'L', 'F'}}
	}
	return nil
}

// checkExecutable confirms the downloaded file starts like a binary for goos.
func checkExecutable(path, goos string) error {
	magics := executableMagic(goos)
	if len(magics) == 0 {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("检查下载的文件失败：%v", err)
	}
	defer f.Close()
	head := make([]byte, 4)
	n, err := io.ReadFull(f, head)
	if err != nil && n == 0 {
		return fmt.Errorf("下载的文件为空，已拒绝安装")
	}
	head = head[:n]
	for _, m := range magics {
		if len(head) >= len(m) && string(head[:len(m)]) == string(m) {
			return nil
		}
	}
	return fmt.Errorf("下载到的文件不是可执行程序（开头不是 %s 程序格式，可能是错误页面或压缩包），已拒绝安装", goos)
}
