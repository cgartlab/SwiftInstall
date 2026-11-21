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
		catalog, name, token string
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
			key := id + "\x00" + t
			if seen[key] {
				continue
			}
			seen[key] = true
			jobs = append(jobs, job{id, it.Name, t})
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
			status, detail := probeToken(ctx, client, apiBase, j.token)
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

// probeToken 先按 cask 再按 formula 查询；返回空 status 表示健康。
func probeToken(ctx context.Context, c *http.Client, apiBase, token string) (status, detail string) {
	for _, kind := range []string{"cask", "formula"} {
		body, code, err := getJSON(ctx, c, fmt.Sprintf("%s/%s/%s.json", apiBase, kind, token))
		if err != nil || code == http.StatusNotFound {
			continue
		}
		if code != http.StatusOK {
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
