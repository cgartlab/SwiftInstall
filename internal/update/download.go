package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// downloadRequestTimeout bounds each HTTP request in the download flow
	// (release metadata, SHA256SUMS, dmg). The whole download is bounded by
	// the caller's context — the CLI gives it 15 minutes.
	downloadRequestTimeout = 2 * time.Minute
	// maxReleaseBytes caps the release metadata we read.
	maxReleaseBytes = 1 << 20
	// maxManifestBytes caps SHA256SUMS. Real manifests are a few hundred bytes.
	maxManifestBytes = 1 << 20
)

// DownloadResult is the outcome of a successful download+verify. It is the
// JSON shape printed by `sis update --download --format json`.
type DownloadResult struct {
	Version  string `json:"version"`
	Path     string `json:"path"`   // 落盘绝对路径
	Asset    string `json:"asset"`  // 文件名
	SHA256   string `json:"sha256"` // 实际算出的
	Verified bool   `json:"verified"`
}

// releaseAsset is the subset of a GitHub release asset we need.
type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// releaseDetail is the subset of GET /releases/tags/{tag} we need.
type releaseDetail struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

// Download fetches the macOS dmg for version from the GitHub release and
// verifies it against the same release's SHA256SUMS manifest.
//
// version is a tag with or without a leading "v" ("0.4.0" or "v0.4.0").
// goarch is "arm64" or "amd64". dir is the destination directory; empty means
// ~/Downloads. The dmg is written to dir/<asset> via a "<asset>.part" file, so
// an interrupted download never looks like a complete one.
//
// Verification is mandatory: a missing manifest entry, a missing SHA256SUMS
// asset or a digest mismatch all fail, and the partial/complete download is
// removed instead of being left on disk. Download never installs or replaces
// the running application.
func Download(ctx context.Context, apiBase, repo, version, goarch, dir string) (DownloadResult, error) {
	var result DownloadResult

	goarch = strings.ToLower(strings.TrimSpace(goarch))
	switch goarch {
	case "arm64", "amd64":
	default:
		return result, fmt.Errorf("goarch 仅支持 arm64 或 amd64，得到 %q", goarch)
	}

	base := strings.TrimRight(strings.TrimSpace(apiBase), "/")
	if base == "" {
		base = DefaultAPIBase
	}
	repo = strings.Trim(strings.TrimSpace(repo), "/")
	if repo == "" || !strings.Contains(repo, "/") {
		return result, fmt.Errorf("repo 必须形如 owner/name，得到 %q", repo)
	}
	version = strings.TrimSpace(version)
	if version == "" {
		return result, errors.New("version 不能为空")
	}

	client := &http.Client{
		// 不设 Client.Timeout：它会连大文件 body 读取一起掐断，
		// 13 MB 的 dmg 在慢网下必然超时。API/清单请求各自用 ctx 限时，
		// 产物下载只受调用方 ctx（CLI 给 15 分钟）约束。
		// 下载的是可执行产物，禁止重定向到 http 或未知协议。
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("重定向次数过多")
			}
			if req.URL.Scheme != "https" && !(req.URL.Scheme == "http" && isLoopbackHost(req.URL.Hostname())) {
				return fmt.Errorf("拒绝重定向到非 https 地址: %s", req.URL.Redacted())
			}
			return nil
		},
	}
	if u, err := url.Parse(base); err != nil || (u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname()))) {
		return result, fmt.Errorf("API 地址必须是 https://（仅本机回环允许 http），得到 %q", base)
	}
	rel, tag, err := fetchRelease(ctx, client, base, repo, version)
	if err != nil {
		return result, err
	}

	asset, err := pickDMG(rel.Assets, goarch, tag)
	if err != nil {
		return result, err
	}

	// 资产名来自远端，必须当不可信输入：只允许纯文件名，防止 ../ 越界写盘。
	// 放在最前面，保证后续查校验和与落盘都只用净化后的名字。
	name := filepath.Base(strings.TrimSpace(asset.Name))
	if name != strings.TrimSpace(asset.Name) || name == "." || name == ".." || name == "" || strings.ContainsAny(name, `/\\`) {
		return result, fmt.Errorf("资产名 %q 不安全（含路径分隔符或非法文件名），拒绝保存", asset.Name)
	}
	sumsAsset, ok := findSumAsset(rel.Assets)
	if !ok {
		return result, fmt.Errorf("release %s 缺少 SHA256SUMS 资产（可用: %s）", tag, assetNames(rel.Assets))
	}

	sums, err := fetchBytes(ctx, client, sumsAsset.BrowserDownloadURL, maxManifestBytes)
	if err != nil {
		return result, fmt.Errorf("下载 SHA256SUMS 失败: %w", err)
	}
	want, ok := lookupChecksum(sums, name)
	if !ok {
		return result, fmt.Errorf("SHA256SUMS 中没有 %s 的记录，拒绝保存未校验的文件", name)
	}

	if strings.TrimSpace(dir) == "" {
		dir, err = defaultDownloadDir()
		if err != nil {
			return result, err
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return result, fmt.Errorf("解析下载目录 %q 失败: %w", dir, err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return result, fmt.Errorf("创建下载目录 %q 失败: %w", abs, err)
	}

	dest := filepath.Join(abs, name)
	if _, statErr := os.Stat(dest); statErr == nil {
		return result, fmt.Errorf("目标文件已存在: %s（请先移走，或用 --dir 指定其他目录）", dest)
	}
	actual, err := downloadToFile(ctx, client, asset.BrowserDownloadURL, dest)
	if err != nil {
		return result, err
	}
	if !strings.EqualFold(actual, want) {
		if rmErr := os.Remove(dest); rmErr != nil {
			return result, fmt.Errorf("SHA256 校验失败: %s 期望 %s，实际 %s；删除文件失败: %v", asset.Name, want, actual, rmErr)
		}
		return result, fmt.Errorf("SHA256 校验失败: %s 期望 %s，实际 %s（已删除下载文件）", asset.Name, want, actual)
	}

	return DownloadResult{
		Version:  tag,
		Path:     dest,
		Asset:    asset.Name,
		SHA256:   actual,
		Verified: true,
	}, nil
}

// tagCandidates returns the tag spellings to try, most likely first. GitHub
// tags in this repo carry a "v" prefix, but accepting both keeps `sis update
// --download` usable when someone passes the plain semver version.
func tagCandidates(version string) []string {
	if strings.HasPrefix(version, "v") || strings.HasPrefix(version, "V") {
		return []string{version, version[1:]}
	}
	return []string{"v" + version, version}
}

// fetchRelease asks GitHub for the release with one of cands' tags. A 404 on
// a candidate means "this spelling does not exist", so the next one is tried;
// any other failure is returned immediately.
func fetchRelease(ctx context.Context, client *http.Client, base, repo, version string) (releaseDetail, string, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadRequestTimeout)
	defer cancel()
	var lastStatus int
	for _, tag := range tagCandidates(version) {
		endpoint := base + "/repos/" + repo + "/releases/tags/" + url.PathEscape(tag)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return releaseDetail{}, "", fmt.Errorf("构造请求失败: %w", err)
		}
		setAPIHeaders(req)

		resp, err := client.Do(req)
		if err != nil {
			return releaseDetail{}, "", fmt.Errorf("请求 GitHub 失败（%s）: %w", endpoint, err)
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxReleaseBytes))
		resp.Body.Close()
		if readErr != nil {
			return releaseDetail{}, "", fmt.Errorf("读取 GitHub 响应失败: %w", readErr)
		}
		if resp.StatusCode == http.StatusNotFound {
			lastStatus = resp.StatusCode
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return releaseDetail{}, "", githubError(resp.StatusCode, body, repo)
		}

		var rel releaseDetail
		if err := json.Unmarshal(body, &rel); err != nil {
			return releaseDetail{}, "", fmt.Errorf("解析 GitHub release 响应失败: %w", err)
		}
		resolved := strings.TrimSpace(rel.TagName)
		if resolved == "" {
			resolved = tag
		}
		return rel, resolved, nil
	}
	return releaseDetail{}, "", fmt.Errorf("找不到版本 %q 的 release（已尝试 tag: %s，HTTP %d）",
		version, strings.Join(tagCandidates(version), " / "), lastStatus)
}

// pickDMG selects the dmg asset for goarch. The match is case-insensitive and
// deliberately name-based: "SwiftInstall-" anywhere plus a "-<goarch>.dmg"
// suffix. When several assets match, one carrying the release version wins.
func pickDMG(assets []releaseAsset, goarch, version string) (releaseAsset, error) {
	suffix := "-" + strings.ToLower(goarch) + ".dmg"
	var matches []releaseAsset
	for _, a := range assets {
		name := strings.ToLower(strings.TrimSpace(a.Name))
		if strings.Contains(name, "swiftinstall-") && strings.HasSuffix(name, suffix) {
			matches = append(matches, a)
		}
	}
	if len(matches) == 0 {
		return releaseAsset{}, fmt.Errorf("release %s 中没有匹配的 dmg 资产（需要 SwiftInstall-*-%s.dmg；可用: %s）",
			version, goarch, assetNames(assets))
	}
	if len(matches) > 1 {
		want := "-" + strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(version, "v"), "V")) + "-"
		var exact []releaseAsset
		for _, a := range matches {
			if strings.Contains(strings.ToLower(a.Name), want) {
				exact = append(exact, a)
			}
		}
		switch len(exact) {
		case 1:
			return exact[0], nil
		case 0:
			return releaseAsset{}, fmt.Errorf("release %s 有 %d 个 %s 的 dmg，无法确定用哪个（%s）",
				version, len(matches), goarch, assetNames(matches))
		default:
			return releaseAsset{}, fmt.Errorf("release %s 有 %d 个同名候选，无法确定用哪个（%s）",
				version, len(exact), assetNames(exact))
		}
	}
	return matches[0], nil
}

// findSumAsset locates the SHA256SUMS asset, case-insensitively.
func findSumAsset(assets []releaseAsset) (releaseAsset, bool) {
	for _, a := range assets {
		if strings.EqualFold(strings.TrimSpace(a.Name), "SHA256SUMS") {
			return a, true
		}
	}
	return releaseAsset{}, false
}

// lookupChecksum finds name in a `sha256sum`-style manifest ("<hex>  <name>",
// optional binary marker "*"). Names are compared case-insensitively and
// "./" prefixes are tolerated. Malformed or short hashes are skipped.
func lookupChecksum(data []byte, name string) (string, bool) {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		if len(sum) != sha256.Size*2 {
			continue
		}
		if _, err := hex.DecodeString(sum); err != nil {
			continue
		}
		file := strings.TrimPrefix(fields[len(fields)-1], "*")
		file = strings.TrimPrefix(file, "./")
		if strings.EqualFold(file, name) {
			return sum, true
		}
	}
	return "", false
}

// downloadToFile streams url into dest through a dest+".part" file, then
// renames it into place. It returns the hex SHA256 of the bytes written.
// Every failure path removes the .part file.
func downloadToFile(ctx context.Context, client *http.Client, rawURL, dest string) (string, error) {
	if strings.TrimSpace(rawURL) == "" {
		return "", fmt.Errorf("资产 %s 缺少下载地址", filepath.Base(dest))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("构造下载请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "SwiftInstall-sis/update-download")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载 %s 失败: %w", filepath.Base(dest), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("下载 %s 失败: HTTP %d: %s", filepath.Base(dest), resp.StatusCode, strings.TrimSpace(string(snippet)))
	}

	part := dest + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return "", fmt.Errorf("创建临时文件 %s 失败: %w", part, err)
	}
	h := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxAssetBytes+1))
	if copyErr == nil && written > maxAssetBytes {
		copyErr = fmt.Errorf("超过最大体积 %d 字节", int64(maxAssetBytes))
	}
	closeErr := f.Close()
	if copyErr != nil {
		os.Remove(part)
		return "", fmt.Errorf("写入 %s 失败: %w", part, copyErr)
	}
	if closeErr != nil {
		os.Remove(part)
		return "", fmt.Errorf("关闭 %s 失败: %w", part, closeErr)
	}
	if err := os.Rename(part, dest); err != nil {
		os.Remove(part)
		return "", fmt.Errorf("重命名 %s -> %s 失败: %w", part, dest, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// fetchBytes downloads a small metadata file (SHA256SUMS) into memory.
func fetchBytes(ctx context.Context, client *http.Client, rawURL string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadRequestTimeout)
	defer cancel()
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("缺少下载地址")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "SwiftInstall-sis/update-download")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("响应超过 %d 字节上限", limit)
	}
	return body, nil
}

// setAPIHeaders adds the GitHub API headers shared by the check and download
// paths, including the optional token that lifts the anonymous rate limit.
func setAPIHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "SwiftInstall-sis/update")
	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

// defaultDownloadDir is ~/Downloads, the least surprising place for a file the
// user still has to install manually.
func defaultDownloadDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("无法确定用户主目录: %w", err)
	}
	return filepath.Join(home, "Downloads"), nil
}

// assetNames renders asset names for "available assets" error messages.
func assetNames(assets []releaseAsset) string {
	if len(assets) == 0 {
		return "（无资产）"
	}
	names := make([]string, 0, len(assets))
	for _, a := range assets {
		names = append(names, a.Name)
	}
	return strings.Join(names, ", ")
}

// isLoopbackHost 只放行本机回环（测试与本地镜像用），其余一律要求 https。
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// maxAssetBytes 是单个产物的体积上限（512 MB）。异常 release 不该写满磁盘。
// 用变量而非常量，便于测试里调小。
var maxAssetBytes int64 = 512 << 20
