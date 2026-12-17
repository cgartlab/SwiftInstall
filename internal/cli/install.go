package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/spf13/cobra"
)

func newInstallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install",
		Args:  cobra.NoArgs,
		Short: "按清单安装软件（先给计划，确认后执行）",
		Long: `从 YAML 或 TXT 清单批量安装软件。

执行前会先给出一份安装计划：将安装哪些、哪些已装会跳过、共几项。
加 --dry-run 只看计划不执行；加 --yes 跳过确认（适合脚本）。

单个包失败不会中断整批，最后汇总并把失败项单独列出。`,
		Example: `  sis install                       使用默认清单安装（会先显示计划）
  sis install -f my_apps.yaml       指定清单文件
  sis install --dry-run             只看计划
  sis install --yes                 不确认，直接安装（脚本用）
  sis install --skip-existing       只装没装的（默认按清单设置）`,
		RunE: runInstall,
	}

	cmd.Flags().BoolP("dry-run", "n", false, "只显示安装计划，不实际执行")
	cmd.Flags().Bool("skip-existing", false, "跳过已安装的软件")
	cmd.Flags().BoolP("yes", "y", false, "不询问确认，直接执行")
	cmd.Flags().String("proxy", "", "使用指定代理 (例: http://127.0.0.1:10809)")
	cmd.Flags().Int("retry", 0, "失败重试次数 (默认不重试)")
	cmd.Flags().Int("retry-delay", 3, "重试间隔秒数")

	return cmd
}

func runInstall(cmd *cobra.Command, args []string) error {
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

	dryRun, _ := cmd.Flags().GetBool("dry-run")
	skipExisting, _ := cmd.Flags().GetBool("skip-existing")
	yes, _ := cmd.Flags().GetBool("yes")
	proxy, _ := cmd.Flags().GetString("proxy")
	retryCount, _ := cmd.Flags().GetInt("retry")
	retryDelay, _ := cmd.Flags().GetInt("retry-delay")

	// Manifest settings as fallback
	if !cmd.Flags().Changed("skip-existing") && m.Settings.SkipExisting {
		skipExisting = true
	}
	if !cmd.Flags().Changed("proxy") && m.Settings.Proxy != "" {
		proxy = m.Settings.Proxy
	}
	if !cmd.Flags().Changed("retry") && m.Settings.RetryCount > 0 {
		retryCount = m.Settings.RetryCount
	}
	if !cmd.Flags().Changed("retry-delay") && m.Settings.RetryDelay > 0 {
		retryDelay = m.Settings.RetryDelay
	}

	renderer := newRenderer(cmd)
	eng := newEngine(be, engine.Options{
		DryRun:       dryRun,
		SkipExisting: skipExisting,
		Proxy:        proxy,
		RetryCount:   retryCount,
		RetryDelay:   retryDelay,
		// Live lines from the package manager, so a slow package shows what it
		// is doing instead of looking hung.
		OnActivity: func(pkg manifest.Package, line string) { renderer.Activity(pkg, line) },
	})

	// Decide first, then show it, then ask. Nothing is touched before the user
	// has seen what would be touched.
	ctx, stop := interruptContext()
	defer stop()
	plan, err := eng.BuildPlan(ctx, m, "install")
	if err != nil {
		return err
	}
	plan.Source = manifestPath
	renderer.Plan(plan)

	format, _ := cmd.Flags().GetString("format")
	quiet := format == "json" || format == "silent"

	if dryRun {
		if !quiet {
			fmt.Fprintln(os.Stderr, "  试运行：以上只是计划，没有改动任何软件。去掉 --dry-run 即按此执行。")
		}
		logger.Info("试运行结束", "todo", plan.ToDo(), "skipped", plan.Skipped())
		return nil
	}

	if plan.ToDo() == 0 {
		if !quiet {
			fmt.Fprintf(os.Stderr, "  没有需要安装的软件：清单里 %d 项都已安装。\n", plan.Total())
			fmt.Fprintln(os.Stderr, "  想重新安装，去掉 --skip-existing 或加 --skip-existing=false。")
		} else if format == "json" {
			// 「没事可做」也要给出一份 JSON：空输出让调用方分不清
			// 「没活干」和「进程根本没跑起来」。
			renderer.Summary(&engine.Summary{Total: plan.Total(), Skipped: plan.Total()})
		}
		return nil
	}

	if !yes {
		switch askYes(fmt.Sprintf("  按计划安装 %d 个软件？", plan.ToDo())) {
		case consentNo:
			if !quiet {
				fmt.Fprintln(os.Stderr, "  已取消，没有改动任何软件。")
			}
			logger.Info("用户取消安装", "todo", plan.ToDo())
			return nil
		case consentUnavailable:
			// 没有能回答的人：管道、CI、快捷方式。以前这里直接开装，理由是"安装
			// 可重复、可撤销"——但一次装 18 个软件不是无感的操作，而 uninstall 在
			// 同样情况下是拒绝执行。两条命令行为相反会让脚本难以预测，所以统一成
			// "非交互必须显式 --yes"。
			return usageErrorf("非交互环境下安装需要 --yes\n\n先用 --dry-run 查看计划，确认无误后加 --yes 执行")
		}
	}

	renderer.Header(plan.ToDo(), manifestPath, "正在安装")
	eng.OnProgress(func(index int, total int, result engine.Result) {
		renderer.Progress(index, total, result.Package, result)
	})

	// Run, then offer to retry only what failed. Re-running the whole manifest to
	// fix two failures wastes the user's time on the ones that already worked.
	summary, err := eng.Install(ctx, m)
	if err != nil {
		return err
	}
	renderer.Summary(summary)

	for round := 0; round < 2 && summary.Failed > 0 && !yes && canAsk(); round++ {
		ids := summary.FailedIDs()
		if len(ids) == 0 {
			break
		}
		if askYes(fmt.Sprintf("  有 %d 项失败，只重试这 %d 项？", summary.Failed, len(ids))) != consentYes {
			break
		}
		subset := manifestSubset(m, ids)
		if subset == nil {
			break
		}
		logger.Info("只重试失败项", "count", len(ids))
		renderer.Header(len(subset.Packages), manifestPath, "正在重试失败项")
		summary, err = eng.Install(ctx, subset)
		if err != nil {
			return err
		}
		renderer.Summary(summary)
	}

	// Look again. A package manager can report success for something that did
	// not land; without this check nothing in the run would ever say so.
	verifyAfterRun(ctx, be, summary, quiet)

	if summary.Failed > 0 {
		// 全失败和部分失败对脚本意味着不同的事：前者通常是环境坏了，
		// 后者一般重试就能好。
		return withCode(exitCodeForSummary(summary.Succeeded, summary.Failed),
			fmt.Errorf("%d 个软件包安装失败（可用 `sis logs` 查看原因）", summary.Failed))
	}
	return nil
}

// manifestSubset narrows a manifest to the given package IDs, keeping the
// settings so a retry behaves exactly like the original run.
func manifestSubset(m *manifest.Manifest, ids []string) *manifest.Manifest {
	keep := make(map[string]bool, len(ids))
	for _, id := range ids {
		keep[strings.ToLower(id)] = true
	}
	subset := *m
	subset.Packages = nil
	for _, p := range m.Packages {
		if keep[strings.ToLower(p.ID)] {
			subset.Packages = append(subset.Packages, p)
		}
	}
	if len(subset.Packages) == 0 {
		return nil
	}
	return &subset
}
