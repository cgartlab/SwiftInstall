// Package llm provides a minimal OpenAI-compatible chat client and a persisted
// configuration (base URL, API key, model) stored under the sis config dir.
// It is the shared seam every "AI" feature in sis calls through, so future
// surfaces (descriptions, categorisation, suggestions) reuse one config.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config is the persisted LLM configuration.
type Config struct {
	BaseURL string `json:"base_url"` // e.g. https://api.openai.com/v1 or http://127.0.0.1:3425/v1 (magpie)
	APIKey  string `json:"api_key"`
	Model   string `json:"model"` // e.g. gpt-4o-mini, deepseek-chat, glm-4-flash
}

// ConfigPath returns the path to llm.json under the sis config dir.
func ConfigPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		base = filepath.Join(os.Getenv("HOME"), ".config")
	}
	dir := filepath.Join(base, "sis")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "llm.json"), nil
}

// Load reads the config; returns a zero config (not an error) if absent.
func Load() (*Config, error) {
	p, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// Save writes the config.
func Save(c *Config) error {
	p, err := ConfigPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}

// Clear 删除本机保存的 LLM 配置。
//
// 之前只有 set / show / test，配过的 API Key 在命令行里删不掉——想清除只能自己
// 去 %APPDATA%\sis 里找文件。凭据留在磁盘上却没有撤销入口，是实打实的问题。
// 文件本来就不存在时返回 nil（幂等）。
func Clear() error {
	p, err := ConfigPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Configured reports whether the config has enough to call a model.
func (c *Config) Configured() bool {
	return c != nil && c.BaseURL != "" && c.APIKey != "" && c.Model != ""
}

// Masked returns the API key masked for display.
func (c *Config) MaskedKey() string {
	k := c.APIKey
	if len(k) <= 8 {
		return strings.Repeat("•", len(k))
	}
	return k[:4] + strings.Repeat("•", len(k)-8) + k[len(k)-4:]
}

// Client is an OpenAI-compatible chat client.
type Client struct {
	cfg  *Config
	http *http.Client
}

func NewClient(c *Config) *Client {
	return &Client{cfg: c, http: &http.Client{Timeout: 40 * time.Second}}
}

// Chat sends a system + user message and returns the assistant reply text.
func (cl *Client) Chat(ctx context.Context, system, user string) (string, error) {
	if cl.cfg == nil || !cl.cfg.Configured() {
		return "", fmt.Errorf("LLM 未配置（用 `sis llm set` 设置 base-url / api-key / model）")
	}
	base := strings.TrimRight(cl.cfg.BaseURL, "/")
	url := base + "/chat/completions"

	body := map[string]any{
		"model":       cl.cfg.Model,
		"temperature": 0.2,
		"stream":      false,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}
	raw, _ := json.Marshal(body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cl.cfg.APIKey)

	resp, err := cl.http.Do(req)
	if err != nil {
		// 网络层错误原样是「Post "http://…": dial tcp 127.0.0.1:9: connectex:
		// No connection could be made because the target machine actively
		// refused it.」——用户看不出是地址写错、服务没开还是网络不通。
		return "", fmt.Errorf("连不上 LLM 服务 %s：%s\n下一步：确认 base-url 写对（以 http:// 或 https:// 开头）、服务已启动、网络可达；国内访问境外服务可能需要代理。\n（原始错误：%w）", cl.cfg.BaseURL, netErrText(err), err)
	}
	defer resp.Body.Close()
	rbody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		// 状态码本身有含义，直接把「该怎么办」说出来，比让用户去搜 401 强。
		var hint string
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			hint = "：api-key 不对或已失效，重新执行 sis llm set --api-key …"
		case http.StatusNotFound:
			hint = "：地址不对，检查 base-url 是否少写或多写了 /v1，以及模型名是否存在"
		case http.StatusTooManyRequests:
			hint = "：请求太频繁或额度用完，稍后再试或换一个模型"
		case http.StatusBadRequest:
			hint = "：请求被拒绝，多半是模型名不存在或不支持 chat 接口"
		}
		return "", fmt.Errorf("LLM 返回 HTTP %d%s\n服务端原文：%s", resp.StatusCode, hint, truncate(string(rbody), 200))
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(rbody, &out); err != nil {
		return "", fmt.Errorf("解析 LLM 响应: %w", err)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("LLM 返回空响应")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}

// Complete returns a short completion for a single user prompt with a generic
// system instruction ("你是简洁准确的软件信息助手").
func (cl *Client) Complete(ctx context.Context, prompt string) (string, error) {
	return cl.Chat(ctx, "你是简洁准确的软件信息助手，用简体中文回答，不要多余废话。", prompt)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// netErrText 把网络层错误翻成一句人话。
//
// 原始错误长这样：「Post "http://127.0.0.1:9/v1/chat/completions": dial tcp
// 127.0.0.1:9: connectex: No connection could be made because the target machine
// actively refused it.」——地址、方法、系统调用全混在一起，用户读不出重点。
// 这里只保留「为什么会失败」，原文由调用方放在括号里备查。
func netErrText(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "connection refused"), strings.Contains(msg, "connectex"):
		return "连接被拒绝——这个地址上没有服务在监听"
	case strings.Contains(msg, "no such host"):
		return "域名解析失败——检查地址里的域名是否写错"
	case strings.Contains(msg, "i/o timeout"), strings.Contains(msg, "context deadline exceeded"):
		return "连接超时——网络不通，或服务没有响应"
	case strings.Contains(msg, "certificate"), strings.Contains(msg, "x509"):
		return "TLS 证书校验失败——地址可能被拦截，或证书已过期"
	case strings.Contains(msg, "EOF"), strings.Contains(msg, "connection reset"):
		return "连接被对方断开——地址或端口可能不对"
	}
	return msg
}
