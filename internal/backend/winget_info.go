package backend

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	logger "github.com/cgartlab/SwiftInstall/internal/log"
)

// 编译期断言：winget 必须实现 InfoProvider。\n// 这里缺失过一次——只有 Homebrew 实现了它，于是 Windows 上每一行都显示"无法获取详情"。\nvar _ InfoProvider = (*WingetBackend)(nil)

// Info implements InfoProvider for winget.
//
// Before this existed only Homebrew implemented InfoProvider, so on Windows every
// row's detail panel answered "当前后端不支持详情" — the whole feature was missing on
// the platform most users run. `winget show` is the source: it reports version,
// publisher, description and homepage for any package id, installed or not.
//
// The output is localised, so labels are matched through a translation table and
// values may span several indented lines (the description does).
func (w *WingetBackend) Info(ctx context.Context, name string) (*PackageInfo, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("缺少软件包名称")
	}

	// winget show reaches the package source, which can be slow on a first run.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	out, err := w.run(ctx, "show", "--id", name, "--exact",
		"--accept-source-agreements", "--disable-interactivity")
	if err != nil {
		if isWingetEmptyResult(err, out) {
			return nil, fmt.Errorf("找不到「%s」这个软件包", name)
		}
		return nil, fmt.Errorf("读取软件详情失败：%w", err)
	}

	info := parseWingetShow(out.Stdout)
	info.Name = firstNonEmpty(info.Name, name)
	info.Kind = "app"
	logger.Debug("winget 详情", "id", name, "有说明", info.Desc != "", "版本", info.Version)
	return info, nil
}

// wingetShowLabels maps internal field names to the localised labels `winget show`
// prints. Chinese entries are what a zh-CN Windows actually outputs (verified
// against `winget show --id Git.Git`: 版本 / 发布者 / 描述 / 主页 / 许可证), and the
// English ones cover other locales.
var wingetShowLabels = map[string][]string{
	"version":     {"版本", "version"},
	"publisher":   {"发布者", "publisher"},
	"summary":     {"摘要", "summary"},
	"description": {"描述", "说明", "description"},
	"homepage":    {"主页", "homepage", "home page"},
	"license":     {"许可证", "许可", "license"},
}

// parseWingetShow turns `winget show` output into a PackageInfo.
//
// Real format (zh-CN):
//
//	已找到 Git [Git.Git]
//	版本: 2.56.1
//	发布者: The Git Development Community
//	描述:
//	  Git 是一个免费开源的分布式版本控制系统……
//	  Git for Windows 的重点是……
//	主页: https://gitforwindows.org/
//
// A label whose value is empty starts a multi-line value: following indented lines
// belong to it until a blank line or the next label.
func parseWingetShow(stdout string) *PackageInfo {
	info := &PackageInfo{}
	seen := map[string]bool{}

	var (
		openField string
		openBuf   []string
	)
	flush := func() {
		if openField == "" {
			return
		}
		if !seen[openField] {
			seen[openField] = true
			assignWingetShowField(info, openField, joinWingetLines(openBuf))
		}
		openField, openBuf = "", nil
	}

	for _, raw := range strings.Split(stdout, "\n") {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flush()
			continue
		}
		key, val := splitWingetField(trimmed)
		field := classifyWingetShowLabel(key)
		if field != "" {
			flush()
			if val == "" {
				openField = field
			} else if !seen[field] {
				seen[field] = true
				assignWingetShowField(info, field, val)
			}
			continue
		}
		// Indented line with no label: continuation of the open multi-line value.
		if openField != "" && (strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t")) {
			openBuf = append(openBuf, trimmed)
			continue
		}
		// Anything else (an unknown label such as 发行说明, a footer) closes it.
		flush()
	}
	flush()
	return info
}

// assignWingetShowField stores a parsed value on the info struct.
//
// 摘要 is a one-line teaser and 描述 is the real description: whichever arrives
// first seeds Desc, but a description always replaces it.
func assignWingetShowField(info *PackageInfo, field, val string) {
	switch field {
	case "version":
		// 商店包常常把版本写成 "Unknown"：这不是版本号，别让它在界面上冒充。
		if !strings.EqualFold(val, "unknown") && val != "未知" {
			info.Version = val
		}
	case "summary":
		if info.Desc == "" {
			info.Desc = val
		}
	case "description":
		info.Desc = val
	case "homepage":
		info.Homepage = val
	}
}

// joinWingetLines joins the wrapped lines of one value. Chinese text is joined
// without a space (the line breaks are layout, not words); Latin text gets one.
func joinWingetLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	if len(lines) == 1 {
		return lines[0]
	}
	cjk := 0
	total := 0
	for _, l := range lines {
		for _, r := range l {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				total++
				if unicode.Is(unicode.Han, r) {
					cjk++
				}
			}
		}
	}
	sep := ""
	if total > 0 && cjk*2 < total {
		sep = " "
	}
	return strings.Join(lines, sep)
}

// splitWingetField splits "版本: 2.56.1" and "版本：2.56.1" (full-width colon).
// Values containing colons (URLs) keep everything after the first separator.
func splitWingetField(line string) (key, val string) {
	if i := strings.IndexAny(line, ":："); i > 0 {
		return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
	}
	return "", ""
}

// classifyWingetShowLabel normalises a localised label to an internal field name.
// Iteration order is fixed so a label that aliases two fields resolves the same way
// every run.
func classifyWingetShowLabel(key string) string {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "" {
		return ""
	}
	fields := make([]string, 0, len(wingetShowLabels))
	for f := range wingetShowLabels {
		fields = append(fields, f)
	}
	sort.Strings(fields)
	for _, field := range fields {
		for _, alias := range wingetShowLabels[field] {
			if k == strings.ToLower(alias) {
				return field
			}
		}
	}
	return ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
