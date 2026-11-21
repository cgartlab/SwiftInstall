package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/update"
	"github.com/spf13/cobra"
)

func newUpdateCmd(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "检查是否有新版本",
		Long: `查询 GitHub 上最新发布的 SwiftInstall，并与当前版本比较。

只检查，不下载也不安装；有新版本时给出 release 页面地址。
设置环境变量 GITHUB_TOKEN 可提高 GitHub API 的调用额度。

退出码：0 = 检查成功（无论是否有新版本）；1 = 检查失败，或使用了
--fail-if-outdated 且存在新版本。`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdateCheck(cmd, version)
		},
	}

	cmd.Flags().Bool("check", false, "只检查是否有更新（默认行为，保留给脚本显式调用）")
	cmd.Flags().Bool("fail-if-outdated", false, "有新版本时以退出码 1 结束（供 CI/发布脚本使用）")

	return cmd
}

func runUpdateCheck(cmd *cobra.Command, version string) error {
	format, _ := cmd.Flags().GetString("format")

	ctx, cancel := context.WithTimeout(cmd.Context(), 20*time.Second)
	defer cancel()

	info, err := update.Check(ctx, update.DefaultAPIBase, update.DefaultRepo, version)
	if err != nil {
		return fmt.Errorf("检查更新失败: %w", err)
	}

	switch format {
	case "silent":
		// exit code only
	case "json":
		if err := json.NewEncoder(os.Stdout).Encode(info); err != nil {
			return err
		}
	default:
		printUpdateInfo(info)
	}

	if fail, _ := cmd.Flags().GetBool("fail-if-outdated"); fail && info.HasUpdate {
		return fmt.Errorf("发现新版本 %s（当前 %s）", info.Latest, info.Current)
	}
	return nil
}

// printUpdateInfo renders the human-readable check result.
func printUpdateInfo(info update.Info) {
	state := "无（已是最新）"
	if info.HasUpdate {
		state = "有（建议升级）"
	}
	fmt.Println()
	fmt.Printf("  当前版本    %s\n", info.Current)
	fmt.Printf("  最新版本    %s\n", info.Latest)
	fmt.Printf("  是否有更新  %s\n", state)
	fmt.Printf("  下载页      %s\n", info.URL)
	if info.Published != "" {
		fmt.Printf("  发布时间    %s\n", info.Published)
	}
	if info.Notes != "" {
		fmt.Printf("\n  更新说明:\n%s\n", info.Notes)
	}
	fmt.Println()
}
