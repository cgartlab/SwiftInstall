package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/cgartlab/SwiftInstall/internal/pkgmeta"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "查看清单中的软件列表",
		Long: `解析并显示清单文件中的所有软件包，按分类分组展示。

示例:
  sis list                       使用默认清单
  sis list -f apps.yaml          指定清单文件
  sis list --format json         JSON 格式输出
  sis list --category dev        按分类过滤`,
		RunE: runList,
	}

	cmd.Flags().String("category", "", "按分类过滤 (仅显示指定分类的软件)")

	return cmd
}

func runList(cmd *cobra.Command, args []string) error {
	manifestPath, err := manifestPathFrom(cmd)
	if err != nil {
		return err
	}

	m, err := loadManifest(manifestPath)
	if err != nil {
		return fmt.Errorf("解析清单文件失败: %w", err)
	}

	categoryFilter, _ := cmd.Flags().GetString("category")
	format, _ := cmd.Flags().GetString("format")

	// Filter by category if specified
	packages := m.Packages
	if categoryFilter != "" {
		var filtered []manifest.Package
		for _, p := range packages {
			if p.Category == categoryFilter {
				filtered = append(filtered, p)
			}
		}
		packages = filtered
	}

	switch format {
	case "json":
		return listJSON(packages, manifestPath)
	case "silent":
		return nil
	}

	noColor, _ := cmd.Flags().GetBool("no-color")
	return listTable(packages, manifestPath, !noColor)
}

func listTable(packages []manifest.Package, source string, color bool) error {
	bold, dim, reset := "", "", ""
	if color {
		bold, dim, reset = "\033[1m", "\033[2m", "\033[0m"
	}

	fmt.Fprintf(os.Stderr, "\n  清单 · %s\n\n", source)

	if len(packages) == 0 {
		fmt.Fprintf(os.Stderr, "  (空)\n\n")
		return nil
	}

	// Group by category for nice display
	type group struct {
		category string
		packages []manifest.Package
	}

	var groups []group
	groupMap := make(map[string]int)

	for _, pkg := range packages {
		cat := pkg.Category
		if cat == "" {
			cat = "(未分类)"
		}
		if idx, ok := groupMap[cat]; ok {
			groups[idx].packages = append(groups[idx].packages, pkg)
		} else {
			groupMap[cat] = len(groups)
			groups = append(groups, group{category: cat, packages: []manifest.Package{pkg}})
		}
	}

	for _, g := range groups {
		fmt.Fprintf(os.Stderr, "  %s%s%s\n", bold, g.category, reset)
		for _, pkg := range g.packages {
			// 显示名优先用清单里用户自己写的，其次内置中文表，最后才退回 ID。
			// 以前这里直接打 ID：商店包会显示成 9pktq5699m62，用户认不出那是
			// iCloud；而窗口里同一个包显示的是「iCloud」——同一个问题两种答案。
			name := displayName(pkg)
			line := "    " + pkg.ID
			if name != "" && name != pkg.ID {
				line = fmt.Sprintf("    %s %s%s%s", padDisplay(name, 30), dim, pkg.ID, reset)
			}
			if pkg.Optional {
				line += fmt.Sprintf(" %s(可选)%s", dim, reset)
			}
			fmt.Fprintln(os.Stderr, line)
		}
		fmt.Fprintln(os.Stderr)
	}

	fmt.Fprintf(os.Stderr, "  共 %d 项\n\n", len(packages))
	return nil
}

func listJSON(packages []manifest.Package, source string) error {
	type output struct {
		Source   string             `json:"source"`
		Total    int                `json:"total"`
		Packages []manifest.Package `json:"packages"`
	}

	out := output{
		Source:   source,
		Total:    len(packages),
		Packages: packages,
	}

	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON 编码失败: %w", err)
	}
	fmt.Println(string(data))
	return nil
}

// displayName 决定一行显示什么名字：清单里用户自己写的 name 优先，
// 其次内置中文表（pkgmeta），最后才退回包 ID。
//
// 优先级与 AGENTS.md 里「显示名」的约定一致：用户的语境 > 内置表 > ID。
func displayName(pkg manifest.Package) string {
	if n := strings.TrimSpace(pkg.Name); n != "" {
		return n
	}
	return pkgmeta.Display(pkg.ID)
}
