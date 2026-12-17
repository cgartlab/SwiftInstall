package cli

import (
	"encoding/json"
	"fmt"
	"github.com/cgartlab/SwiftInstall/internal/preset"
	"github.com/spf13/cobra"
	"os"
)

func newPresetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "preset",
		Short: "管理保存的软件清单预设",
		Long: `保存、列出、查看与删除软件清单预设。预设是按你的习惯定制的清单，
存在系统配置目录（macOS: ~/Library/Application Support/sis/presets）。

可用 ` + "`sis -p/--preset <名称> install|list|status|gui|tui`" + ` 直接加载某个预设。

示例:
  sis preset save work -f macOS/packages.txt   # 把当前清单另存为预设 work
  sis preset list
  sis preset show work
  sis preset delete work
  sis install --preset work                    # 用 work 预设安装`,
		RunE: parentRun,
	}

	cmd.AddCommand(newPresetListCmd())
	cmd.AddCommand(newPresetSaveCmd())
	cmd.AddCommand(newPresetShowCmd())
	cmd.AddCommand(newPresetDeleteCmd())

	return cmd
}

func newPresetListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "列出所有预设",
		RunE: func(cmd *cobra.Command, args []string) error {
			names, err := preset.List()
			if err != nil {
				return err
			}
			format, _ := cmd.Flags().GetString("format")
			if format == "json" {
				out, _ := json.MarshalIndent(map[string]any{"presets": names}, "", "  ")
				fmt.Println(string(out))
				return nil
			}
			if len(names) == 0 {
				fmt.Fprintln(os.Stderr, "  (还没有保存的预设)")
				return nil
			}
			fmt.Fprintf(os.Stderr, "\n  已保存 %d 个预设：\n\n", len(names))
			for _, n := range names {
				fmt.Fprintf(os.Stderr, "    %s\n", n)
			}
			fmt.Fprintln(os.Stderr)
			return nil
		},
	}
}

func newPresetSaveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "save <名称>",
		Short: "把当前清单保存为预设",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			yes, _ := cmd.Flags().GetBool("yes")
			path, err := manifestPathFrom(cmd)
			if err != nil {
				return err
			}
			m, err := loadManifest(path)
			if err != nil {
				return fmt.Errorf("解析清单失败: %w", err)
			}
			// 同名预设会被覆盖（preset.Save 的既有语义）。覆盖是破坏性的，
			// 以前两次执行都只说「已保存」，用户不会知道上一个内容没了。
			existed := false
			if old, lerr := preset.Load(name); lerr == nil {
				existed = true
				if !yes {
					switch askNo(fmt.Sprintf("  预设 “%s” 已存在（%d 个包），覆盖？", name, len(old.Packages))) {
					case consentNo:
						fmt.Fprintln(os.Stderr, "  已取消，没有覆盖任何预设。")
						return nil
					case consentUnavailable:
						return usageErrorf("非交互环境下覆盖预设需要 --yes")
					}
				}
			}
			if err := preset.Save(name, m); err != nil {
				return err
			}
			if existed {
				fmt.Fprintf(os.Stderr, "  ✓ 已覆盖预设 “%s”（%d 个包）\n", name, len(m.Packages))
			} else {
				fmt.Fprintf(os.Stderr, "  ✓ 已保存预设 “%s”（%d 个包）\n", name, len(m.Packages))
			}
			return nil
		},
	}
	cmd.Flags().BoolP("yes", "y", false, "覆盖同名预设时不再询问（脚本用）")
	return cmd
}

func newPresetShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <名称>",
		Short: "显示某个预设的内容",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			m, err := preset.Load(name)
			if err != nil {
				// 名字写错是用法问题，不是运行期失败：脚本据此直接报错，
				// 而不是当作「稍后重试」。
				return withCode(ExitUsage, err)
			}
			format, _ := cmd.Flags().GetString("format")
			if format == "json" {
				out, _ := json.MarshalIndent(m, "", "  ")
				fmt.Println(string(out))
				return nil
			}
			fmt.Fprintf(os.Stderr, "\n  预设 “%s” — %d 个包：\n\n", name, len(m.Packages))
			for _, p := range m.Packages {
				kind := p.Kind
				if kind == "" {
					kind = "auto"
				}
				fmt.Fprintf(os.Stderr, "    %s (%s)\n", padDisplay(displayName(p), 28), kind)
			}
			fmt.Fprintln(os.Stderr)
			return nil
		},
	}
}

func newPresetDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <名称>",
		Short: "删除一个预设",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			yes, _ := cmd.Flags().GetBool("yes")
			// 先确认它真的存在：删一个不存在的名字不该以退出码 0 结束。
			if _, err := preset.Load(name); err != nil {
				return withCode(ExitUsage, err)
			}
			if !yes {
				// 默认是「否」：删除不可撤销，误按一次回车不该生效。
				switch askNo(fmt.Sprintf("  删除预设 “%s”？", name)) {
				case consentNo:
					fmt.Fprintln(os.Stderr, "  已取消，没有删除任何预设。")
					return nil
				case consentUnavailable:
					return usageErrorf("非交互环境下删除预设需要 --yes")
				}
			}
			if err := preset.Delete(name); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "  ✓ 已删除预设 “%s”\n", name)
			return nil
		},
	}
	cmd.Flags().BoolP("yes", "y", false, "不询问确认，直接删除（脚本用）")
	return cmd
}
