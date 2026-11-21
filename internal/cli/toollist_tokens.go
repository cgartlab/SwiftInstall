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

type tokenCheckResult struct {
	Checked int                   `json:"checked"`
	Issues  []toollist.TokenIssue `json:"issues"`
}

type wingetCheckResult struct {
	Checked int                    `json:"checked"`
	Issues  []toollist.WingetIssue `json:"issues"`
}

func newToollistTokensCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tokens",
		Short: "核验清单里的安装标识是否真实存在（Homebrew token / winget id）",
		Long: `逐个查询官方索引，找出装不上的条目。

字段校验（sis toollist verify）只能保证格式合规，管不了"标识真实但装不了"：
brew cask 被 Homebrew 禁用、token 改名；winget id 在 winget-pkgs 里根本没有清单。

- macOS：查 Homebrew API（missing / disabled / deprecated）
- Windows：查 microsoft/winget-pkgs 的清单目录（missing / error / rate-limited / invalid）

退出码：0 全部可用；1 有标识不可用（内容问题）；2 核验未完成（网络或限流，不代表内容有问题）。

需要联网，默认不进 CI 的 PR 门禁，放在定时任务或发布前检查。
winget 部分可设 GITHUB_TOKEN 提升限额。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			platform, _ := cmd.Flags().GetString("platform")
			switch platform {
			case "all", "macos", "windows":
			default:
				return fmt.Errorf("--platform 只支持 all / macos / windows，得到 %q", platform)
			}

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

			ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Minute)
			defer cancel()

			var brew tokenCheckResult
			var wing wingetCheckResult
			if platform == "all" || platform == "macos" {
				issues, checked := toollist.CheckBrewTokens(ctx, os.Getenv("SIS_BREW_API"), cats)
				if issues == nil {
					issues = []toollist.TokenIssue{}
				}
				brew = tokenCheckResult{Checked: checked, Issues: issues}
			}
			if platform == "all" || platform == "windows" {
				issues, checked := toollist.CheckWingetTokens(ctx, os.Getenv("SIS_GITHUB_API"), cats)
				if issues == nil {
					issues = []toollist.WingetIssue{}
				}
				wing = wingetCheckResult{Checked: checked, Issues: issues}
			}

			format, _ := cmd.Flags().GetString("format")
			switch format {
			case "json":
				out := map[string]any{}
				if platform == "all" || platform == "macos" {
					out["brew"] = brew
				}
				if platform == "all" || platform == "windows" {
					out["winget"] = wing
				}
				if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
					return err
				}
			case "silent":
			default:
				for _, is := range brew.Issues {
					fmt.Printf("brew   %-14s %-24s %-12s %s\n", is.Catalog, is.Token, is.Status, is.Detail)
				}
				for _, is := range wing.Issues {
					fmt.Printf("winget %-14s %-24s %-12s %s\n", is.Catalog, is.ID, is.Status, is.Detail)
				}
				if platform == "all" || platform == "macos" {
					bMissing, bIncomplete := 0, 0
					for _, is := range brew.Issues {
						switch is.Status {
						case "missing", "disabled", "deprecated":
							bMissing++
						default:
							bIncomplete++
						}
					}
					fmt.Printf("\nbrew token：检查 %d 个，不可用 %d 个，未完成核验 %d 个。\n",
						brew.Checked, bMissing, bIncomplete)
				}
				if platform == "all" || platform == "windows" {
					wMissing, wIncomplete := 0, 0
					for _, is := range wing.Issues {
						if is.Status == "missing" {
							wMissing++
						} else {
							wIncomplete++
						}
					}
					fmt.Printf("winget id：检查 %d 个，不存在 %d 个，未完成核验 %d 个。\n",
						wing.Checked, wMissing, wIncomplete)
				}
			}

			// 退出码语义：
			//   1 = 内容有问题（id/token 不存在、被禁用）
			//   2 = 核验没做完（网络失败、限流）——不代表内容有问题
			_, missing, incomplete := tokenExitStatus(brew.Issues, wing.Issues)
			if missing > 0 {
				return exitWith(1, "有 %d 个安装标识不可用", missing)
			}
			if incomplete > 0 {
				return exitWith(2, "有 %d 个安装标识未能完成核验（网络或限流），不代表内容有问题", incomplete)
			}
			return nil
		},
	}
	cmd.Flags().String("format", "table", "输出格式：table | json | silent")
	cmd.Flags().String("platform", "all", "检查范围：all | macos | windows")
	return cmd
}

// tokenExitStatus 把两类结果折算成退出码需要的计数：
// code=1 有不可用项；code=2 只有未完成核验；code=0 全通过。
// invalid 属于内容问题（清单字段写错），与 missing 同归一类。
func tokenExitStatus(brew []toollist.TokenIssue, wing []toollist.WingetIssue) (code, missing, incomplete int) {
	for _, is := range brew {
		switch is.Status {
		case "missing", "disabled", "deprecated":
			missing++
		default:
			incomplete++
		}
	}
	for _, is := range wing {
		switch is.Status {
		case "missing", "invalid":
			missing++
		default:
			incomplete++
		}
	}
	switch {
	case missing > 0:
		return 1, missing, incomplete
	case incomplete > 0:
		return 2, missing, incomplete
	default:
		return 0, 0, 0
	}
}
