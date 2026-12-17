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
		return &http.Client{Transport: tr, CheckRedirect: checkRedirect}, nil
	}
	u, err := url.Parse(strings.TrimSpace(proxy))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("代理地址无效：%q（示例：http://127.0.0.1:10809）", proxy)
	}
	tr.Proxy = http.ProxyURL(u)
	return &http.Client{Transport: tr, CheckRedirect: checkRedirect}, nil
}

// isGitHubHost 判断主机是不是 GitHub 自己的域名。
//
// GitHub 的 release 资产下载会 302 到 objects.githubusercontent.com，
// 所以两类域名都要放行。
func isGitHubHost(host string) bool {
	h := strings.ToLower(host)
	return h == "github.com" ||
		strings.HasSuffix(h, ".github.com") ||
		h == "githubusercontent.com" ||
		strings.HasSuffix(h, ".githubusercontent.com")
}

// checkRedirect 拦住指向 GitHub 之外的重定向。
//
// 下载地址来自 GitHub API 的响应（browser_download_url）。正常情况下它总是
// github.com，但代码不该相信响应内容——一个被篡改的响应（账号被盗、代理返回
// 伪造 JSON）可以把下载指向任意主机，而 SHA256SUMS 拦不住：校验文件也来自
// 同一个响应。所以初始地址与每一跳重定向都必须在 GitHub 的域名下。
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return fmt.Errorf("重定向次数过多")
	}
	if !AssetURLAllowed(req.URL.String()) {
		return fmt.Errorf("拒绝跟随到 GitHub 之外的重定向（%s）", req.URL.Host)
	}
	return nil
}

// validateAssetURL 在下载前确认地址是 https 且落在 GitHub 的域名下。
func validateAssetURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("升级失败：下载地址无效（%q）", raw)
	}
	if !AssetURLAllowed(raw) {
		return fmt.Errorf("升级失败：下载地址不在 GitHub 上（%s），拒绝自动升级；请从 https://github.com/%s/%s/releases 手动下载",
			u.Host, RepoOwner, RepoName)
	}
	return nil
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

// AssetURLAllowed 判断一个下载地址是否可信。导出是为了让其它包的端到端升级测试
// （internal/cli、internal/gui）能把 httptest 地址放行——它们也走 Apply。
//
// 生产环境只认 https + GitHub 的域名。测试会把它替换成「任何 httptest 地址都
// 行」——那些服务器跑在 http://127.0.0.1:PORT 上，正好被这条规则拦住。
// 做成变量是为了让测试能走通，而不是为了放宽生产环境的限制。
var AssetURLAllowed = func(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil {
		return false
	}
	return u.Scheme == "https" && isGitHubHost(u.Host)
}
