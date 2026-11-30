package cli

import (
	"fmt"
	"github.com/spf13/cobra"
)

// Execute is the main entry point for the CLI.
func Execute(version, commit, date string) error {
	rootCmd := newRootCmd(version, commit, date)
	return rootCmd.Execute()
}

func newRootCmd(version, commit, date string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sis",
		Short: "SwiftInstall — 跨平台批量软件安装工具",
		Long: `SwiftInstall (sis) 帮助你在新系统上一键安装所有常用软件。

支持从 YAML 或 TXT 清单文件批量安装/卸载软件包，
内置国内镜像加速和代理支持，开箱即用。

常用命令:
  sis gui              图形界面：浏览器窗口中浏览、勾选、一键安装/卸载
  sis tui              交互式终端界面：浏览清单、勾选、批量安装/卸载
  sis search <词>      在当前后端的软件仓库中搜索软件包
  sis install          从清单批量安装软件
  sis uninstall        从清单批量卸载软件
  sis list             查看清单中的软件列表
  sis status           检查各软件的安装状态

使用 "sis <command> --help" 查看各命令的详细用法。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	// Validate --format early so a typo (e.g. "jsn") fails loudly instead of
	// silently falling back to the table renderer.
	cmd.PersistentPreRunE = func(c *cobra.Command, args []string) error {
		f, _ := c.Flags().GetString("format")
		switch f {
		case "", "table", "json", "silent":
			return nil
		default:
			return fmt.Errorf("无效的 --format %q（可选 table | json | silent）", f)
		}
	}

	// Global flags
	cmd.PersistentFlags().StringP("preset", "p", "", "使用已保存的预设清单（名称；可用 sis preset list 查看）")
	cmd.PersistentFlags().StringP("file", "f", "", "清单文件路径 (默认自动查找 sis.yaml / software_list.txt)")
	cmd.PersistentFlags().String("format", "table", "输出格式: table, json, silent")
	cmd.PersistentFlags().Bool("no-color", false, "禁用彩色输出")

	// Register subcommands
	cmd.AddCommand(newAppCmd())
	cmd.AddCommand(newGUICmd())
	cmd.AddCommand(newWebCmd())
	cmd.AddCommand(newTUICmd())
	cmd.AddCommand(newSearchCmd())
	cmd.AddCommand(newAuditCmd())
	cmd.AddCommand(newGuideCmd())
	cmd.AddCommand(newToollistCmd())
	cmd.AddCommand(newExplainCmd())
	cmd.AddCommand(newDoctorCmd())
	cmd.AddCommand(newPresetCmd())
	cmd.AddCommand(newMirrorCmd())
	cmd.AddCommand(newLLMCmd())
	cmd.AddCommand(newInstallCmd())
	cmd.AddCommand(newUninstallCmd())
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newStatusCmd())
	cmd.AddCommand(newVersionCmd(version, commit, date))

	return cmd
}
