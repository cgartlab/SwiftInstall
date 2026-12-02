package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/spf13/cobra"
)

func newSearchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <关键词>",
		Short: "在当前后端的软件仓库中搜索软件包",
		Long: `在当前后端的软件仓库中搜索软件包（macOS 上即 Homebrew 全部 formula 与 cask）。
返回名称列表，标注频道与是否已安装。

示例:
  sis search figma
  sis search python --format json`,
		Args: cobra.MinimumNArgs(1),
		RunE: runSearch,
	}
	// 一个常见关键词能返回几百条，全打出来没法看。
	cmd.Flags().Int("limit", 50, "最多显示多少条结果（0 = 全部）")
	return cmd
}

func runSearch(cmd *cobra.Command, args []string) error {
	query := strings.TrimSpace(strings.Join(args, " "))
	limit, _ := cmd.Flags().GetInt("limit")
	if query == "" {
		return fmt.Errorf("请提供搜索关键词")
	}

	be, err := backend.ForCurrentOS()
	if err != nil {
		return err
	}
	if err := be.Detect(); err != nil {
		return err
	}

	searcher, ok := be.(backend.Searcher)
	if !ok {
		return fmt.Errorf("当前后端 (%s) 不支持仓库搜索", be.Name())
	}

	hits, err := searcher.Search(context.Background(), query)
	if err != nil {
		return fmt.Errorf("搜索失败: %w", err)
	}

	format, _ := cmd.Flags().GetString("format")
	noColor, _ := cmd.Flags().GetBool("no-color")

	installed := map[string]bool{}
	if provider, ok := be.(backend.InstalledSetProvider); ok {
		if set, err := provider.InstalledSet(context.Background()); err == nil {
			installed = set
		}
	}

	if format == "silent" {
		return nil
	}
	if format == "json" {
		type hit struct {
			Name      string `json:"name"`
			Kind      string `json:"kind,omitempty"`
			Installed bool   `json:"installed"`
		}
		// --limit 必须对两种格式一视同仁：以前只在表格里裁剪，JSON 照样吐全部
		// （实测 --limit 3 返回 418 条），脚本消费方拿到的和命令行看到的不是一回事。
		shown := hits
		if limit > 0 && len(hits) > limit {
			shown = hits[:limit]
		}
		out := struct {
			Query    string `json:"query"`
			Total    int    `json:"total"`
			Returned int    `json:"returned"`
			Hits     []hit  `json:"hits"`
		}{Query: query, Total: len(hits), Returned: len(shown), Hits: make([]hit, 0, len(shown))}
		for _, h := range shown {
			out.Hits = append(out.Hits, hit{Name: h.Name, Kind: h.Kind, Installed: installed[h.Name]})
		}
		printJSON(out)
		return nil
	}

	// table
	dim, green, reset := "", "", ""
	if !noColor {
		dim, green, reset = "\033[2m", "\033[32m", "\033[0m"
	}
	total := len(hits)
	shown := hits
	if limit > 0 && len(hits) > limit {
		shown = hits[:limit]
	}
	if total > len(shown) {
		fmt.Fprintf(os.Stderr, "\n搜索 “%s” — %d 个结果（显示前 %d 条，--limit 0 看全部）\n\n", query, total, len(shown))
	} else {
		fmt.Fprintf(os.Stderr, "\n搜索 “%s” — %d 个结果\n\n", query, total)
	}
	if len(hits) == 0 {
		fmt.Fprintf(os.Stderr, "  (无匹配)\n\n")
		return nil
	}
	// sort: installed first, then name
	sort.SliceStable(hits, func(i, j int) bool {
		ti, tj := installed[hits[i].Name], installed[hits[j].Name]
		if ti != tj {
			return ti
		}
		return hits[i].Name < hits[j].Name
	})
	for _, h := range shown {
		mark := "  "
		if installed[h.Name] {
			mark = green + "✓ " + reset
		}
		// 没有 kind 就不显示括号内容：以前一律写成 (auto)，winget 的每条结果后面
		// 都挂着一个 "(auto)"，看着像某种状态，其实只是空值兜底。
		if h.Kind != "" {
			fmt.Fprintf(os.Stderr, "  %s%-28s %s(%s)%s\n", mark, h.Name, dim, h.Kind, reset)
			continue
		}
		fmt.Fprintf(os.Stderr, "  %s%s\n", mark, h.Name)
	}
	fmt.Fprintln(os.Stderr)
	return nil
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
