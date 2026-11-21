package toollist

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// WingetIssue 是一个"装了也找不到"的 Windows 条目：winget id 在
// microsoft/winget-pkgs 里没有对应清单目录。
type WingetIssue struct {
	Catalog string `json:"catalog"`
	Name    string `json:"name"`
	ID      string `json:"id"`
	Status  string `json:"status"` // missing | rate-limited
	Detail  string `json:"detail,omitempty"`
}

// DefaultWingetAPI 是 GitHub 的 REST 根地址；winget-pkgs 的清单就放在这个仓库里。
const DefaultWingetAPI = "https://api.github.com"

// CheckWingetTokens 并发核验 Windows 清单里的 winget id 是否真的存在。
// 只检查 platform: windows（或未标平台但有 winget 字段）的清单。
func CheckWingetTokens(ctx context.Context, apiBase string, cats map[string]*Catalog) ([]WingetIssue, int) {
	if apiBase == "" {
		apiBase = DefaultWingetAPI
	}
	type job struct{ catalog, name, id string }
	var jobs []job
	seen := map[string]bool{}
	for id, c := range cats {
		if c == nil {
			continue
		}
		if c.Platform != "" && c.Platform != PlatformWindows {
			continue
		}
		for _, it := range c.Items {
			w := strings.TrimSpace(it.Winget)
			if w == "" {
				continue
			}
			key := id + "\x00" + w
			if seen[key] {
				continue
			}
			seen[key] = true
			jobs = append(jobs, job{id, it.Name, w})
		}
	}

	client := &http.Client{Timeout: 15 * time.Second}
	sem := make(chan struct{}, 4)
	var mu sync.Mutex
	var issues []WingetIssue

	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			status, detail := probeWinget(ctx, client, apiBase, j.id)
			if status == "" {
				return
			}
			mu.Lock()
			issues = append(issues, WingetIssue{
				Catalog: j.catalog, Name: j.name, ID: j.id, Status: status, Detail: detail,
			})
			mu.Unlock()
		}(j)
	}
	wg.Wait()

	sort.Slice(issues, func(i, k int) bool {
		if issues[i].Catalog != issues[k].Catalog {
			return issues[i].Catalog < issues[k].Catalog
		}
		return issues[i].ID < issues[k].ID
	})
	return issues, len(jobs)
}

// probeWinget 把 id 映射成 winget-pkgs 的目录路径并检查是否存在。
// 约定：manifests/<首字母小写>/<Publisher>/<Package 的其余部分用 / 分隔>。
// 例如 Adobe.Acrobat.Reader.64-bit → manifests/a/Adobe/Acrobat/Reader/64-bit
func probeWinget(ctx context.Context, c *http.Client, apiBase, id string) (status, detail string) {
	parts := strings.Split(id, ".")
	if len(parts) < 2 {
		return "invalid", fmt.Sprintf("winget id %q 不是 Publisher.Package 形式", id)
	}
	publisher := parts[0]
	letter := strings.ToLower(string([]rune(publisher)[0]))

	candidates := []string{
		splitID(id),
		// 少数清单把剩余部分保留成带点的单层目录
		letter + "/" + publisher + "/" + strings.Join(parts[1:], "."),
	}

	// 关键：只有"两个候选路径都明确 404"才算 missing。
	// 断网、5xx、权限不足这类失败必须单独报 error —— 否则一旦 GitHub 抖动，
	// 所有真实存在的 id 都会被判死（假阴性），这比漏检更糟。
	var netErr, netDetail string
	for _, path := range candidates {
		url := fmt.Sprintf("%s/repos/microsoft/winget-pkgs/contents/manifests/%s", apiBase, path)
		code, remaining, err := head(ctx, c, url)
		if err != nil {
			// 瞬时抖动重试一次，避免一次网络波动就把整批标成"未完成"。
			select {
			case <-ctx.Done():
			case <-time.After(300 * time.Millisecond):
			}
			code, remaining, err = head(ctx, c, url)
		}
		if err != nil {
			netErr, netDetail = "error", fmt.Sprintf("请求 GitHub 失败: %v", err)
			continue
		}
		switch {
		case code == http.StatusOK:
			return "", ""
		case code == http.StatusNotFound:
			continue
		case code == http.StatusForbidden && remaining == "0":
			return "rate-limited", "GitHub API 限流（设置 GITHUB_TOKEN 后重试）"
		case code == http.StatusTooManyRequests:
			return "rate-limited", fmt.Sprintf("GitHub API 返回 429（X-RateLimit-Remaining=%s）", remaining)
		default:
			netErr, netDetail = "error", fmt.Sprintf("GitHub API 返回 HTTP %d（既不是存在也不是不存在）", code)
		}
	}
	if netErr != "" {
		return netErr, netDetail
	}
	return "missing", "winget-pkgs 里找不到这个 id 的清单目录"
}

func head(ctx context.Context, c *http.Client, url string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "SwiftInstall-sis/toollist-tokens")
	if tok := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := c.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	return resp.StatusCode, resp.Header.Get("X-RateLimit-Remaining"), nil
}

// splitID 把 winget id 映射成 winget-pkgs 的目录路径：
// Publisher.Package[.Sub] → <首字母小写>/Publisher/Package/Sub
func splitID(id string) string {
	parts := strings.Split(id, ".")
	letter := strings.ToLower(string([]rune(parts[0])[0]))
	return strings.Join(append([]string{letter}, parts...), "/")
}
