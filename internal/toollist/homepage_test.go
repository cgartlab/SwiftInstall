package toollist

import (
	"strings"
	"testing"
)

// 内置清单是我们自己的内容：每个条目、每个平替目标都必须有可核验的官网。
// 用户导入的清单不受此约束（Validate 里 homepage 是可选字段）。
func TestBuiltinHomepageCoverage(t *testing.T) {
	for _, platform := range []string{PlatformMacOS, PlatformWindows} {
		names, err := AvailableNamesFor(platform)
		if err != nil {
			t.Fatalf("列出 %s 清单失败: %v", platform, err)
		}
		for _, name := range names {
			c, err := LoadBuiltinNamedFor(name, platform)
			if err != nil {
				t.Fatalf("加载 %s 失败: %v", name, err)
			}
			for _, it := range c.Items {
				if strings.TrimSpace(it.Homepage) == "" {
					t.Errorf("%s / %s 缺少 homepage", name, it.Name)
					continue
				}
				if p, ok := checkHomepage("", "homepage", it.Homepage, true); !ok {
					t.Errorf("%s / %s: %s", name, it.Name, p.Msg)
				}
			}
			for _, eq := range c.Equivalences {
				if strings.TrimSpace(eq.To.Homepage) == "" {
					t.Errorf("%s / 平替 %s 缺少 to.homepage", name, eq.To.Name)
					continue
				}
				if p, ok := checkHomepage("", "to.homepage", eq.To.Homepage, true); !ok {
					t.Errorf("%s / 平替 %s: %s", name, eq.To.Name, p.Msg)
				}
			}
		}
	}
}
