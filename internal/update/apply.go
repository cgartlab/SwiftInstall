package update

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Apply performs a full upgrade for the release described by res: it downloads
// the platform's executable and SHA256SUMS, verifies the digest and the file
// format, stages the file next to the running program and swaps it in. The
// caller is responsible for having asked the user first; res comes from Check.
//
// Nothing is installed unless every check passes, and a failed swap leaves the
// previous executable in place (see replaceExecutable).
func Apply(ctx context.Context, opts Options, res *Result) (*Report, error) {
	if res == nil {
		return nil, fmt.Errorf("升级失败：缺少检查结果")
	}
	if !res.Comparable {
		reason := res.Warning
		if reason == "" {
			reason = "当前版本不是发布版本，无法与新版本比较"
		}
		return nil, fmt.Errorf("升级失败：%s。如确实要覆盖安装，请从 https://github.com/%s/%s/releases 手动下载", reason, RepoOwner, RepoName)
	}
	if !res.HasUpdate {
		return nil, fmt.Errorf("当前已是最新版本（%s），无需升级", res.Current)
	}

	target, err := opts.executable()
	if err != nil {
		return nil, fmt.Errorf("升级失败：%v", err)
	}

	goos, goarch := opts.goos(), opts.goarch()
	asset, err := pickExecutableAsset(res.Assets, goos, goarch, isDesktopBinary(target))
	if err != nil {
		return nil, fmt.Errorf("升级失败：%v", err)
	}
	if strings.TrimSpace(asset.URL) == "" {
		return nil, fmt.Errorf("升级失败：发行版里的 %s 没有下载地址", asset.Name)
	}
	checksumAsset, ok := findAsset(res.Assets, ChecksumAssetName)
	if !ok || strings.TrimSpace(checksumAsset.URL) == "" {
		return nil, fmt.Errorf("升级失败：这个发行版没有提供 %s 校验文件，无法确认下载内容是否被篡改或损坏，已拒绝自动升级；请从 https://github.com/%s/%s/releases 手动下载", ChecksumAssetName, RepoOwner, RepoName)
	}

	dir := opts.downloadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("升级失败：无法创建下载目录 %s（%s）", dir, permHint(err))
	}

	client, err := newHTTPClient(opts.Proxy)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, opts.downloadTimeout())
	defer cancel()

	sums, err := fetchChecksums(ctx, client, checksumAsset.URL)
	if err != nil {
		return nil, err
	}
	want, ok := sums[strings.ToLower(asset.Name)]
	if !ok {
		// Absence is not "no checksum needed": without an expected digest the
		// download could be anything, and this program replaces itself.
		return nil, fmt.Errorf("升级失败：校验文件 %s 里没有 %s 的 SHA256 条目，已拒绝自动升级", ChecksumAssetName, asset.Name)
	}

	local := filepath.Join(dir, safeLocalName(asset.Name))
	written, err := downloadTo(ctx, client, asset.URL, local, opts.maxDownloadBytes())
	if err != nil {
		return nil, fmt.Errorf("升级失败：%v", err)
	}
	if err := verifySHA256(local, want); err != nil {
		return nil, fmt.Errorf("升级失败：%v", err)
	}
	if err := checkExecutable(local, goos); err != nil {
		return nil, fmt.Errorf("升级失败：%v", err)
	}

	// Stage next to the target so the swap is a rename on the same volume.
	mode := os.FileMode(0o755)
	if fi, statErr := os.Stat(target); statErr == nil {
		mode = fi.Mode().Perm()
	}
	staging := fmt.Sprintf("%s.new-%s", target, time.Now().Format("20060102-150405"))
	if err := stageFile(local, staging, mode); err != nil {
		return nil, fmt.Errorf("升级失败：%v", err)
	}

	oldPath, err := replaceExecutable(target, staging)
	if err != nil {
		_ = os.Remove(staging)
		return nil, fmt.Errorf("升级失败：%v", err)
	}

	// The backup of this run is the still-running program's file; keep it and
	// sweep only leftovers from earlier attempts and aborted downloads.
	cleanupLeftovers(target, oldPath)

	return &Report{
		Previous:        res.Current,
		Latest:          res.Latest,
		Target:          target,
		OldPath:         oldPath,
		Asset:           asset.Name,
		Downloaded:      local,
		Size:            written,
		RestartRequired: true,
	}, nil
}

// safeLocalName keeps an asset name usable as a plain file name: it must not be
// able to escape the download directory.
func safeLocalName(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	out := strings.Trim(b.String(), ".")
	if out == "" {
		return "sis-download"
	}
	return out
}
