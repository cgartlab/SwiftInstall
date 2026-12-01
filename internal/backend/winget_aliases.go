package backend

import "strings"

// installedAliases 记录「清单里的包 ID 与系统里实际的条目标识对不上」的已知情况。
//
// 典型例子是 Office：清单写 `Microsoft.Office`，而 `winget list` 里它是以
// `ARP\Machine\X64\O365ProPlusRetail - zh-cn` 这条 ARP 记录出现的，
// `winget list --id Microsoft.Office --exact` **winget 自己都匹配不到**。
// 结果就是明明装着 Office，界面上却写「未安装」，安装计划还会把它列进"将安装"。
//
// 值是「在已装条目 ID（小写）里查找的子串」。只收录**实测确认过**的映射：
// 猜出来的别名会把没装的软件说成已装，那比漏报更糟。
var installedAliases = map[string][]string{
	// Microsoft 365 企业应用版（Office 的 MSI/Click-to-Run 安装）
	"microsoft.office": {"o365proplusretail"},
}

// applyInstalledAliases 用别名把「按 ID 匹配不到、但实际装着」的包补进已装集合。
func applyInstalledAliases(set map[string]bool) {
	for pkg, needles := range installedAliases {
		if set[pkg] {
			continue
		}
		if aliasMatches(set, needles) {
			set[pkg] = true
		}
	}
}

// aliasMatches 判断已装集合里是否存在包含任一 needle 的条目。
func aliasMatches(set map[string]bool, needles []string) bool {
	for have := range set {
		lower := strings.ToLower(have)
		for _, n := range needles {
			if strings.Contains(lower, n) {
				return true
			}
		}
	}
	return false
}
