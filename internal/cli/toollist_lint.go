package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
	"github.com/spf13/cobra"
)

func newToollistLintCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lint [id]",
		Short: "检查迁移指导的内容质量（是否在说空话）",
		Long: `verify 管结构，lint 管内容。

它检查 playbook.data_fidelity 是否短到不可能说清问题（< 90 字为错误，< 120 字为警告），
以及是否用了"基本兼容 / 需核对"这类空话。结构合法但等于没说的条目会在这里暴露。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, err := toollist.EmbeddedNames()
			if err != nil {
				return err
			}
			all, _ := cmd.Flags().GetBool("all")
			switch {
			case len(args) > 0 && all:
				return fmt.Errorf("--all 不能与清单 id 一起使用")
			case len(args) > 0:
				names = args[:1]
			case !all:
				return fmt.Errorf("需要清单 id，或加 --all 检查全部")
			}

			var issues []toollist.LintIssue
			for _, n := range names {
				c, err := toollist.LoadBuiltinNamed(n)
				if err != nil {
					// 以前这里 continue，id 拼错/大写都变成"检查通过"——CI 里的假绿。
					if len(args) > 0 {
						return toollist.FriendlyLookupError(n, err)
					}
					return fmt.Errorf("内置清单 %q 加载失败: %w", n, err)
				}
				issues = append(issues, toollist.Lint(n, c)...)
			}
			sort.Slice(issues, func(i, j int) bool {
				if issues[i].Level != issues[j].Level {
					return issues[i].Level < issues[j].Level
				}
				return issues[i].Catalog < issues[j].Catalog
			})

			// 先算出错误数：任何输出格式下，有 error 都必须以非 0 退出。
			// （此前 json 分支提前 return，导致 CI 用 --format json 时闸门完全失效。）
			errCount, warnCount := 0, 0
			for _, is := range issues {
				if is.Level == "error" {
					errCount++
				} else {
					warnCount++
				}
			}

			format, _ := cmd.Flags().GetString("format")
			if format == "json" {
				if issues == nil {
					issues = []toollist.LintIssue{}
				}
				if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"issues": issues}); err != nil {
					return err
				}
				if errCount > 0 {
					return exitWith(1, "有 %d 条迁移指导不合格", errCount)
				}
				return nil
			}
			if format != "silent" {
				errs, warns := 0, 0
				for _, is := range issues {
					label := "warn "
					if is.Level == "error" {
						label = "error"
						errs++
					} else {
						warns++
					}
					fmt.Printf("%s %-16s %s\n        %s\n", label, is.Catalog, is.Where, is.Msg)
				}
				fmt.Printf("\n错误 %d 个，警告 %d 个。\n", errs, warns)
			}
			if errCount > 0 {
				return exitWith(1, "有 %d 条迁移指导不合格", errCount)
			}
			return nil
		},
	}
	cmd.Flags().Bool("all", false, "检查全部内置清单")
	cmd.Flags().String("format", "table", "输出格式：table | json | silent")
	return cmd
}
