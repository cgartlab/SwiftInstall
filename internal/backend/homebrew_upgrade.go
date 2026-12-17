package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// 编译期断言：Homebrew 必须和 winget 实现同一组能力。
//
// 这里缺失过一次：InstallOptions.OnLine（逐行输出）winget 接了、Homebrew 没接，
// 于是 macOS 上装一个包要 5 秒却全程没有任何进度；InfoProvider 也缺失过一次，
// Windows 上每一行都显示"无法获取详情"。加断言之后，这种「一个后端忘了」的
// 问题会在编译期就红，而不是等真机用户撞上。
var (
	_ Backend                = (*HomebrewBackend)(nil)
	_ InstalledSetProvider   = (*HomebrewBackend)(nil)
	_ OutdatedProvider       = (*HomebrewBackend)(nil)
	_ OutdatedDetailProvider = (*HomebrewBackend)(nil)
	_ Searcher               = (*HomebrewBackend)(nil)
	_ InfoProvider           = (*HomebrewBackend)(nil)
	_ Upgrader               = (*HomebrewBackend)(nil)
)

// brewOutdatedJSON 是 `brew outdated --json=v2` 的结构。
//
// formulae 的 installed_versions 是数组，casks 的同名字段却是单个字符串——
// Homebrew 自己的不一致，所以两边分开定义，不共用。
type brewOutdatedJSON struct {
	Formulae []struct {
		Name              string   `json:"name"`
		InstalledVersions []string `json:"installed_versions"`
		CurrentVersion    string   `json:"current_version"`
	} `json:"formulae"`
	Casks []struct {
		Name              string          `json:"name"`
		Token             string          `json:"token"`
		InstalledVersions json.RawMessage `json:"installed_versions"`
		CurrentVersion    string          `json:"current_version"`
	} `json:"casks"`
}

// OutdatedDetailed 列出可升级的包，带当前版本与可用版本。
//
// 以前 Homebrew 后端只有 Outdated（只回名字），于是 macOS 的「更新」列表
// 只有一行行包名，没有「15.2.0 → 16.0.0」这种信息；而 Windows 上是有的。
func (h *HomebrewBackend) OutdatedDetailed(ctx context.Context) ([]OutdatedEntry, error) {
	if !h.ready {
		return nil, errHomebrewNotReady
	}
	out, err := h.runBrew(ctx, h.env(""), "outdated", "--json=v2")
	if err != nil {
		// `brew outdated` 在没有可升级项时也可能非零退出，这不是错误。
		if out != nil && strings.TrimSpace(out.Stdout) != "" {
			if entries := parseBrewOutdatedDetailed(out.Stdout); len(entries) > 0 {
				return entries, nil
			}
		}
		return nil, fmt.Errorf("检查可更新版本失败: %w", err)
	}
	if out == nil {
		return nil, nil
	}
	return parseBrewOutdatedDetailed(out.Stdout), nil
}

// parseBrewOutdatedDetailed 解析 `brew outdated --json=v2`。
//
// 坏 JSON 不报错、返回空：这是只读的展示接口，宁可少显示几行，
// 也不该让「更新」面板整块变成错误。
func parseBrewOutdatedDetailed(stdout string) []OutdatedEntry {
	text := strings.TrimSpace(stdout)
	if text == "" {
		return nil
	}
	var raw brewOutdatedJSON
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return nil
	}
	var entries []OutdatedEntry
	for _, f := range raw.Formulae {
		if strings.TrimSpace(f.Name) == "" {
			continue
		}
		entries = append(entries, OutdatedEntry{
			ID:        f.Name,
			Name:      f.Name,
			Version:   strings.Join(f.InstalledVersions, ", "),
			Available: f.CurrentVersion,
		})
	}
	for _, c := range raw.Casks {
		name := strings.TrimSpace(c.Token)
		if name == "" {
			name = strings.TrimSpace(c.Name)
		}
		if name == "" {
			continue
		}
		entries = append(entries, OutdatedEntry{
			ID:        name,
			Name:      firstNonEmpty(c.Name, name),
			Version:   brewInstalledVersion(c.InstalledVersions),
			Available: c.CurrentVersion,
		})
	}
	return entries
}

// brewInstalledVersion 取 cask 的已装版本。字段可能是数组也可能是字符串。
func brewInstalledVersion(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var arr []string
	if err := json.Unmarshal(raw, &arr); err == nil {
		return strings.Join(arr, ", ")
	}
	var one string
	if err := json.Unmarshal(raw, &one); err == nil {
		return one
	}
	return ""
}

// Upgrade 升级一个已安装的包。
//
// 以前 Homebrew 后端没有这个方法，界面上的「升级」在 macOS 直接回
// 「当前后端不支持升级」——而 brew 明明支持 `brew upgrade <name>`。
func (h *HomebrewBackend) Upgrade(ctx context.Context, id string) (*Output, error) {
	if !h.ready {
		return nil, errHomebrewNotReady
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("包名为空")
	}
	return h.runBrew(ctx, h.env(""), "upgrade", id)
}
