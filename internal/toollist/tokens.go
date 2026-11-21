package toollist

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// TokenIssue 是一个"装不上"的清单条目：token 不存在，或在线仓库里已被禁用。
type TokenIssue struct {
	Catalog string `json:"catalog"`
	Name    string `json:"name"`
	Token   string `json:"token"`
	Status  string `json:"status"` // missing | disabled | deprecated
	Detail  string `json:"detail,omitempty"`
}

// DefaultBrewAPI 是 Homebrew 官方 JSON API 的根地址。
const DefaultBrewAPI = "https://formulae.brew.sh/api"

// CheckBrewTokens 并发核验清单里所有 brew token 是否真实可用。
// 只检查 macos / any / 空平台的清单；返回问题列表与被检查的 token 数。
func CheckBrewTokens(ctx context.Context, apiBase string, cats map[string]*Catalog) ([]TokenIssue, int) {
	if apiBase == "" {
		apiBase = DefaultBrewAPI
	}
	type job struct {
		catalog, name, token, kind string
	}
	var jobs []job
	seen := map[string]bool{}
	for id, c := range cats {
		if c == nil || c.Platform == PlatformWindows {
			continue
		}
		for _, it := range c.Items {
			t := strings.TrimSpace(it.Brew)
			if t == "" {
				continue
			}
			key := id + "\x00" + t + "\x00" + it.Kind
			if seen[key] {
				continue
			}
			seen[key] = true
			jobs = append(jobs, job{id, it.Name, t, it.Kind})
		}
		// 平替目标也推荐给用户安装，必须一起核验；否则 to.kind 只是装饰。
		for _, eq := range c.Equivalences {
			t := strings.TrimSpace(eq.To.Brew)
			if t == "" {
				continue
			}
			key := id + "\x00" + t + "\x00" + eq.To.Kind
			if seen[key] {
				continue
			}
			seen[key] = true
			jobs = append(jobs, job{id, eq.To.Name, t, eq.To.Kind})
		}
	}

	client := &http.Client{Timeout: 12 * time.Second}
	sem := make(chan struct{}, 8)
	var mu sync.Mutex
	var issues []TokenIssue

	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			status, detail := probeToken(ctx, client, apiBase, j.token, j.kind)
			if status == "" {
				return
			}
			mu.Lock()
			issues = append(issues, TokenIssue{
				Catalog: j.catalog, Name: j.name, Token: j.token, Status: status, Detail: detail,
			})
			mu.Unlock()
		}(j)
	}
	wg.Wait()

	sort.Slice(issues, func(i, k int) bool {
		if issues[i].Catalog != issues[k].Catalog {
			return issues[i].Catalog < issues[k].Catalog
		}
		return issues[i].Token < issues[k].Token
	})
	return issues, len(jobs)
}

// probeToken 按声明的 kind 查询；留空时按 cask → formula 回退。
func probeToken(ctx context.Context, c *http.Client, apiBase, token, declared string) (status, detail string) {
	// 与 winget 侧同一原则：只有"明确 404"才算 missing。
	// 网络失败 / 5xx / 429 必须单独报 error —— 否则 brew 一抖动，
	// 252 个真实 token 会被整体判成"不可用"（QA 第十五轮实测）。
	kinds := []string{"cask", "formula"}
	if declared != "" {
		kinds = []string{declared}
	}
	var netErr, netDetail string
	for _, kind := range kinds {
		body, code, err := getJSON(ctx, c, fmt.Sprintf("%s/%s/%s.json", apiBase, kind, token))
		switch {
		case err != nil:
			netErr, netDetail = "error", fmt.Sprintf("请求 Homebrew API 失败: %v", err)
			continue
		case code == http.StatusNotFound:
			continue
		case code == http.StatusTooManyRequests:
			return "rate-limited", "Homebrew API 返回 429"
		case code != http.StatusOK:
			netErr, netDetail = "error", fmt.Sprintf("Homebrew API 返回 HTTP %d", code)
			continue
		}
		var meta struct {
			Disabled   bool   `json:"disabled"`
			Deprecated bool   `json:"deprecated"`
			Reason     string `json:"deprecation_reason"`
		}
		_ = json.Unmarshal(body, &meta)
		if meta.Disabled {
			return "disabled", kind + " 已被 Homebrew 禁用（无法安装）"
		}
		if meta.Deprecated {
			r := meta.Reason
			if r == "" {
				r = "已弃用"
			}
			return "deprecated", kind + "：" + r
		}
		return "", ""
	}
	if netErr != "" {
		return netErr, netDetail
	}
	if declared != "" {
		return "missing", fmt.Sprintf("kind: %s 下查不到这个 token（同名 formula/cask 不算）", declared)
	}
	return "missing", "cask 与 formula 都查不到这个 token"
}

func getJSON(ctx context.Context, c *http.Client, url string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	buf, err := io.ReadAll(resp.Body)
	return buf, resp.StatusCode, err
}
