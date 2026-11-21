// Package update checks whether a newer SwiftInstall release exists on GitHub,
// and can download the matching macOS dmg with SHA256SUMS verification.
//
// It is the first piece of the distribution loop: the CLI (`sis update`) and
// the GUI (`GET /api/update`) share one check implementation, so "is there a
// new version?" has exactly one answer. Check is read-only; Download (see
// download.go) fetches and verifies a file but never installs or replaces the
// running application.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DefaultAPIBase is GitHub's public API, used when apiBase is empty.
	DefaultAPIBase = "https://api.github.com"
	// DefaultRepo is the repository whose releases we follow.
	DefaultRepo = "cgartlab/SwiftInstall"
	// notesLimit is the maximum number of characters kept from a release body.
	notesLimit = 800
	// requestTimeout bounds the whole GitHub round trip.
	requestTimeout = 15 * time.Second
	// maxBodyBytes caps how much of the API response we read.
	maxBodyBytes = 1 << 20
)

// Info is the result of a version check. It is the JSON shape served by
// GET /api/update and printed by `sis update --format json`.
type Info struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	HasUpdate bool   `json:"has_update"`
	URL       string `json:"url,omitempty"`       // release 页面
	Published string `json:"published,omitempty"` // 发布时间（GitHub 原样 ISO 8601）
	Notes     string `json:"notes,omitempty"`     // release body，截断到 800 字符
}

// Check queries GitHub's releases/latest for repo and compares the tag with
// current. apiBase empty means https://api.github.com; repo is "owner/name".
// A current version newer than the latest release yields HasUpdate=false, so
// a development build never "downgrades" to a published tag.
func Check(ctx context.Context, apiBase, repo, current string) (Info, error) {
	cur, err := parseVersion(current)
	if err != nil {
		return Info{}, fmt.Errorf("当前版本 %q 无法解析: %w", current, err)
	}

	base := strings.TrimRight(strings.TrimSpace(apiBase), "/")
	if base == "" {
		base = DefaultAPIBase
	}
	repo = strings.Trim(strings.TrimSpace(repo), "/")
	if repo == "" || !strings.Contains(repo, "/") {
		return Info{}, fmt.Errorf("repo 必须形如 owner/name，得到 %q", repo)
	}

	endpoint := base + "/repos/" + repo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Info{}, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "SwiftInstall-sis/"+strings.TrimSpace(current))
	// A token lifts the anonymous rate limit (60 req/h). Optional: local checks
	// work without it.
	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{Timeout: requestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return Info{}, fmt.Errorf("请求 GitHub 失败（%s）: %w", endpoint, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return Info{}, fmt.Errorf("读取 GitHub 响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return Info{}, githubError(resp.StatusCode, body, repo)
	}

	var rel struct {
		TagName     string `json:"tag_name"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
		Body        string `json:"body"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return Info{}, fmt.Errorf("解析 GitHub release 响应失败: %w", err)
	}
	latestTag := strings.TrimSpace(rel.TagName)
	if latestTag == "" {
		return Info{}, errors.New("GitHub release 缺少 tag_name，无法比较版本")
	}
	latest, err := parseVersion(latestTag)
	if err != nil {
		return Info{}, fmt.Errorf("最新版本标签 %q 无法解析: %w", latestTag, err)
	}

	return Info{
		Current:   strings.TrimSpace(current),
		Latest:    latestTag,
		HasUpdate: latest.compare(cur) > 0,
		URL:       strings.TrimSpace(rel.HTMLURL),
		Published: strings.TrimSpace(rel.PublishedAt),
		Notes:     truncateNotes(rel.Body),
	}, nil
}

// githubError turns a non-200 GitHub response into a readable error, preferring
// the API's own "message" field over a bare status code.
func githubError(status int, body []byte, repo string) error {
	msg := ""
	var apiErr struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &apiErr) == nil {
		msg = strings.TrimSpace(apiErr.Message)
	}
	if msg == "" {
		msg = strings.TrimSpace(string(body))
	}
	if len(msg) > 200 {
		msg = msg[:200] + "…"
	}

	switch status {
	case http.StatusNotFound:
		return fmt.Errorf("仓库 %s 没有已发布的 release（或仓库不可见）: %s", repo, msg)
	case http.StatusForbidden, http.StatusTooManyRequests:
		return fmt.Errorf("GitHub API 限流或拒绝访问，可设置 GITHUB_TOKEN 后重试: %s", msg)
	default:
		return fmt.Errorf("GitHub API 返回 HTTP %d: %s", status, msg)
	}
}

// truncateNotes trims a release body and keeps at most notesLimit characters
// (runes, so multi-byte notes are not split mid-character).
func truncateNotes(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= notesLimit {
		return s
	}
	return string([]rune(s)[:notesLimit])
}
