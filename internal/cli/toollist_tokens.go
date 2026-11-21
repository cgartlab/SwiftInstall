package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
	"github.com/spf13/cobra"
)

func newToollistTokensCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tokens",
		Short: "核验清单里的 brew token 是否真实可安装（缺失 / 被禁用 / 已弃用）",
		Long: `逐个查询 Homebrew 官方 JSON API，找出装不上的条目。

字段校验（sis toollist verify）只能保证格式合规，管不了"token 真实但装不了"：
例如 cask 已被 Homebrew 禁用、或者 token 早已改名/删除。
本命令需要联网，默认不进 CI 的 PR 门禁，可放进定时任务或发布前检查。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, err := toollist.EmbeddedNames()
			if err != nil {
				return err
			}
			cats := make(map[string]*toollist.Catalog, len(names))
			for _, n := range names {
				c, err := toollist.LoadBuiltinNamed(n)
				if err != nil {
					continue
				}
				cats[c.ID] = c
			}

			apiBase := os.Getenv("SIS_BREW_API")
			ctx, cancel := context.WithTimeout(cmd.Context(), 3*time.Minute)
			defer cancel()
			issues, checked := toollist.CheckBrewTokens(ctx, apiBase, cats)

			format, _ := cmd.Flags().GetString("format")
			if format == "json" {
				out := struct {
					Checked int                   `json:"checked"`
					Issues  []toollist.TokenIssue `json:"issues"`
				}{Checked: checked, Issues: issues}
				if out.Issues == nil {
					out.Issues = []toollist.TokenIssue{}
				}
				if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
					return err
				}
			} else if format != "silent" {
				for _, is := range issues {
					fmt.Printf("%-14s %-22s %-22s %s\n", is.Catalog, is.Token, is.Status, is.Detail)
				}
				fmt.Printf("\n共检查 %d 个 token；问题 %d 个。\n", checked, len(issues))
			}

			if len(issues) > 0 {
				return fmt.Errorf("有 %d 个 token 装不上", len(issues))
			}
			return nil
		},
	}
	cmd.Flags().String("format", "table", "输出格式：table | json | silent")
	return cmd
}
