package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// maxReleaseBody bounds the API response we are willing to read (2 MB). A
// release description is text; anything this large is not a release payload.
const maxReleaseBody = 2 << 20

// release mirrors the subset of GitHub's release object this package reads.
type release struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
	HTMLURL     string    `json:"html_url"`
	Assets      []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	} `json:"assets"`
}

// Check asks GitHub for the latest release and compares it with the running
// build. A nil error with HasUpdate=false means "up to date"; an error means the
// question could not be answered (network, HTTP status, malformed payload), and
// the caller must not report it as "up to date".
func Check(ctx context.Context, opts Options) (*Result, error) {
	current := opts.version()
	client, err := newHTTPClient(opts.Proxy)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, opts.checkTimeout())
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, opts.apiURL(), nil)
	if err != nil {
		return nil, fmt.Errorf("检查更新失败：无法构造请求（%v）", err)
	}
	// GitHub rejects API requests without a User-Agent, and asking for an
	// explicit API version keeps the payload stable.
	req.Header.Set("User-Agent", "SwiftInstall/"+shortVersion(current))
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("检查更新超时（超过 %s），请检查网络或代理后重试", opts.checkTimeout())
		}
		return nil, fmt.Errorf("无法连接 GitHub 检查更新（请检查网络，或在代理环境设置 HTTP_PROXY / HTTPS_PROXY）：%v", err)
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxReleaseBody))
	if resp.StatusCode != http.StatusOK {
		return nil, apiStatusError(resp)
	}
	if readErr != nil {
		return nil, fmt.Errorf("检查更新失败：读取 GitHub 返回内容出错（%v）", readErr)
	}

	var rel release
	if err := json.Unmarshal(body, &rel); err != nil {
		return nil, fmt.Errorf("检查更新失败：GitHub 返回的内容无法解析（%v）", err)
	}
	if strings.TrimSpace(rel.TagName) == "" {
		return nil, fmt.Errorf("检查更新失败：发行版信息里没有版本号（tag_name 为空）")
	}
	if _, err := parseVersion(rel.TagName); err != nil {
		return nil, fmt.Errorf("检查更新失败：最新版本号 %q 无法解析（%v）", rel.TagName, err)
	}

	res := &Result{
		Current:    current,
		Latest:     rel.TagName,
		Notes:      rel.Body,
		Assets:     make([]Asset, 0, len(rel.Assets)),
		Comparable: true,
	}
	for _, a := range rel.Assets {
		res.Assets = append(res.Assets, Asset{Name: a.Name, URL: a.BrowserDownloadURL, Size: a.Size})
	}
	if !rel.PublishedAt.IsZero() {
		res.PublishedAt = rel.PublishedAt.UTC().Format(time.RFC3339)
	}
	res.HTMLURL = rel.HTMLURL

	if !comparable(current) {
		// A local build ("dev") has no place in the release ordering. Saying
		// "up to date" would be a guess; an upgrade would be a downgrade.
		res.Comparable = false
		res.Warning = fmt.Sprintf("当前版本 %q 是本地构建，不是发布版本，无法判断是否有更新；最新发行版是 %s", current, rel.TagName)
		return res, nil
	}

	cmp, err := Compare(rel.TagName, current)
	if err != nil {
		// Both strings parsed above, so this is unreachable; report it rather
		// than claim an answer we do not have.
		return nil, fmt.Errorf("检查更新失败：无法比较版本 %q 与 %q（%v）", rel.TagName, current, err)
	}
	switch {
	case cmp > 0:
		res.HasUpdate = true
	case cmp < 0:
		res.Warning = fmt.Sprintf("当前版本 %s 高于 GitHub 上的最新发行版 %s", current, rel.TagName)
	}
	return res, nil
}

// shortVersion keeps the User-Agent tidy; the full version still appears in
// results and messages.
func shortVersion(v string) string {
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if len(v) > 32 {
		v = v[:32]
	}
	return v
}

// newHTTPClient builds a client honouring an explicit proxy, else the standard
// proxy environment variables. Go does not read the Windows system proxy
// setting from the registry, so a PAC/IE-configured proxy needs HTTPS_PROXY.
func newHTTPClient(proxy string) (*http.Client, error) {
	tr := &http.Transport{}
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		tr = base.Clone()
	}
	if strings.TrimSpace(proxy) == "" {
		tr.Proxy = http.ProxyFromEnvironment
		return &http.Client{Transport: tr}, nil
	}
	u, err := url.Parse(strings.TrimSpace(proxy))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("代理地址无效：%q（示例：http://127.0.0.1:10809）", proxy)
	}
	tr.Proxy = http.ProxyURL(u)
	return &http.Client{Transport: tr}, nil
}

// apiStatusError turns a non-200 GitHub answer into something a person can act
// on, especially the unauthenticated rate limit, which is the common failure.
func apiStatusError(resp *http.Response) error {
	switch resp.StatusCode {
	case http.StatusNotFound:
		return fmt.Errorf("检查更新失败：GitHub 上找不到该发行版（HTTP 404），可能仓库或 Releases 被改名/删除")
	case http.StatusForbidden, http.StatusTooManyRequests:
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			hint := ""
			if s := resp.Header.Get("X-RateLimit-Reset"); s != "" {
				if unix, convErr := strconv.ParseInt(strings.TrimSpace(s), 10, 64); convErr == nil {
					if wait := time.Until(time.Unix(unix, 0)); wait > 0 {
						hint = fmt.Sprintf("（约 %s 后恢复）", wait.Round(time.Minute))
					}
				}
			}
			return fmt.Errorf("检查更新失败：GitHub API 请求次数已达上限%s；请稍后再试", hint)
		}
		return fmt.Errorf("检查更新失败：GitHub 拒绝了请求（HTTP %d），可能在短暂的限流中，请稍后再试", resp.StatusCode)
	default:
		return fmt.Errorf("检查更新失败：GitHub 返回了 HTTP %d，请稍后再试", resp.StatusCode)
	}
}
