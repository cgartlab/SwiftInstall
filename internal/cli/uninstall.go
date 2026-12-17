package cli

import (
	"fmt"
	"os"

	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/spf13/cobra"
)

func newUninstallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uninstall",
		Args:  cobra.NoArgs,
		Short: "按清单卸载软件（先给计划，需确认）",
		Long: `根据清单批量卸载已安装的软件。

卸载不能撤销，所以会先给出计划：将卸载哪些、哪些没装会跳过，
然后要求你输入「卸载」二字确认。未安装的软件不会报错，只记为跳过。

脚本里请显式加 --yes；没有 --yes 且不在终端里运行时，命令会直接拒绝执行。`,
		Example: `  sis uninstall --dry-run          只看卸载计划
  sis uninstall                    在终端里确认后卸载（需输入「卸载」）
  sis uninstall --yes              脚本用：不再询问`,
		RunE: runUninstall,
	}

	cmd.Flags().BoolP("dry-run", "n", false, "只显示卸载计划，不实际执行")
	cmd.Flags().BoolP("yes", "y", false, "跳过确认，直接执行（脚本用）")

	return cmd
}

func runUninstall(cmd *cobra.Command, args []string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	yes, _ := cmd.Flags().GetBool("yes")

	manifestPath, err := manifestPathFrom(cmd)
	if err != nil {
		return err
	}

	m, err := loadManifest(manifestPath)
	if err != nil {
		return fmt.Errorf("解析清单文件失败: %w", err)
	}
	if err := manifest.Validate(m); err != nil {
		return fmt.Errorf("清单文件校验失败: %w", err)
	}

	be, err := currentBackend()
	if err != nil {
		return err
	}

	renderer := newRenderer(cmd)
	eng := newEngine(be, engine.Options{DryRun: dryRun})

	ctx, stop := interruptContext()
	defer stop()
	plan, err := eng.BuildPlan(ctx, m, "uninstall")
	if err != nil {
		return err
	}
	plan.Source = manifestPath
	renderer.Plan(plan)

	format, _ := cmd.Flags().GetString("format")
	quiet := format == "json" || format == "silent"

	if dryRun {
		if !quiet {
			fmt.Fprintln(os.Stderr, "  试运行：以上只是计划，没有卸载任何软件。去掉 --dry-run 即按此执行。")
		}
		logger.Info("试运行结束", "op", "uninstall", "todo", plan.ToDo(), "skipped", plan.Skipped())
		return nil
	}

	if plan.ToDo() == 0 {
		if !quiet {
			fmt.Fprintf(os.Stderr, "  没有需要卸载的软件：清单里 %d 项都没安装。\n", plan.Total())
		} else if format == "json" {
			// 与 install 一致：「没事可做」也要给出一份 JSON，
			// 空输出让调用方分不清「没活干」和「进程没跑起来」。
			renderer.Summary(&engine.Summary{Total: plan.Total(), Skipped: plan.Total()})
		}
		return nil
	}

	if !yes {
		switch askWord(fmt.Sprintf("  卸载不可撤销，将移除 %d 个软件。输入「卸载」确认：", plan.ToDo()), "卸载") {
		case consentNo:
			if !quiet {
				fmt.Fprintln(os.Stderr, "  已取消，没有卸载任何软件。")
			}
			logger.Info("用户取消卸载", "todo", plan.ToDo())
			return nil
		case consentUnavailable:
			// No terminal to type into: refuse rather than guess. Removing
			// software on an unattended machine without an explicit flag is
			// exactly the accident this check exists for.
			return usageErrorf("非交互环境下卸载需要 --yes\n\n先用 --dry-run 查看计划，确认无误后加 --yes 执行")
		}
	}

	renderer.Header(plan.ToDo(), manifestPath, "正在卸载")
	eng.OnProgress(func(index int, total int, result engine.Result) {
		renderer.Progress(index, total, result.Package, result)
	})

	summary, err := eng.Uninstall(ctx, m)
	if err != nil {
		return err
	}
	renderer.Summary(summary)

	if summary.Failed > 0 {
		return withCode(exitCodeForSummary(summary.Succeeded, summary.Failed),
			fmt.Errorf("%d 个软件包卸载失败（可用 `sis logs` 查看原因）", summary.Failed))
	}
	return nil
}
