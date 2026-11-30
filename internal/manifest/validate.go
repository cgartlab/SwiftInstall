package manifest

import (
	"fmt"
	"strings"
)

// Validate checks a parsed Manifest for logical correctness.
// Returns a descriptive error if any issue is found.
// Duplicate IDs are not an error — they are collapsed by ParseManifest/Dedupe.
func Validate(m *Manifest) error {
	if m == nil {
		return fmt.Errorf("清单为空")
	}

	if len(m.Packages) == 0 {
		return fmt.Errorf("清单里没有任何软件")
	}

	for i, pkg := range m.Packages {
		if strings.TrimSpace(pkg.ID) == "" {
			return fmt.Errorf("第 %d 个软件项缺少 id", i+1)
		}
		switch strings.ToLower(strings.TrimSpace(pkg.Kind)) {
		case "", "formula", "cask":
		default:
			return fmt.Errorf("软件 %q 的 kind %q 无效（应为 formula 或 cask）", pkg.ID, pkg.Kind)
		}
		switch strings.ToLower(strings.TrimSpace(pkg.Source)) {
		case "", "brew", "npm", "github":
		default:
			return fmt.Errorf("软件 %q 的 source %q 无效（应为 brew / npm / github）", pkg.ID, pkg.Source)
		}
	}

	if m.Settings.RetryCount < 0 {
		return fmt.Errorf("retry_count 不能为负数，当前为 %d", m.Settings.RetryCount)
	}
	if m.Settings.RetryDelay < 0 {
		return fmt.Errorf("retry_delay 不能为负数，当前为 %d", m.Settings.RetryDelay)
	}

	return nil
}
