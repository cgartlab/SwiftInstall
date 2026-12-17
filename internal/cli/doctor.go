package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/audit"
	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/llm"
	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/cgartlab/SwiftInstall/internal/toollist"
	"github.com/spf13/cobra"
)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "自检：包管理器 / 已装扫描 / 软件清单新鲜度 / LLM 配置",
		Long: `一次性检查运行环境是否正常，帮助你自行诊断问题：

  · 平台与包管理器（Homebrew / winget）是否可用
  · 是否能否扫描到本机已安装的软件
  · 内置软件清单的数量与资料新鲜度（有几项需要复核）
  · AI / LLM 是否已配置`,
		RunE: runDoctor,
	}
}

func runDoctor(cmd *cobra.Command, args []string) error {
	format, _ := cmd.Flags().GetString("format")

	pmName := ""
	var pmErr error
	if be, err := backend.ForCurrentOS(); err != nil {
		pmErr = err
	} else {
		pmName = be.Name()
		if derr := be.Detect(); derr != nil {
			pmErr = derr
		}
	}

	// 静默模式下退出码就是全部信息：脚本用它判断「这台机器能不能装东西」。
	// 以前这里直接 return nil，于是环境坏了也是 0。
	if format == "silent" {
		return doctorExit(pmErr)
	}

	instCount := 0
	var instErr error
	if names, err := (audit.SystemLister{}).Installed(context.Background()); err != nil {
		instErr = err
	} else {
		instCount = len(names)
	}

	listNames, listErr := toollist.AvailableNames()
	total, fresh, aging, stale := 0, 0, 0, 0
	if listErr == nil {
		total, fresh, aging, stale = summarizeFreshness(listNames, time.Now())
	}
	cfg, _ := llm.Load()

	if format == "json" {
		pm := map[string]any{"name": pmName, "ok": pmErr == nil}
		if pmErr != nil {
			pm["error"] = pmErr.Error()
		}
		inst := map[string]any{"ok": instErr == nil}
		if instErr != nil {
			inst["error"] = instErr.Error()
		} else {
			inst["count"] = instCount
			// 扫描成功但为 0 时显式标注，避免下游把 0 误读为正常空环境。
			inst["empty"] = instCount == 0
		}
		var tl map[string]any
		if listErr != nil {
			tl = map[string]any{"ok": false, "error": listErr.Error()}
		} else {
			tl = map[string]any{"ok": true, "lists": len(listNames), "items": total, "fresh": fresh, "aging": aging, "stale": stale}
		}
		out := map[string]any{
			"os": runtime.GOOS, "arch": runtime.GOARCH,
			"package_manager": pm, "installed": inst, "toollists": tl,
			"llm": map[string]any{"configured": cfg.Configured(), "model": cfg.Model},
		}
		return json.NewEncoder(os.Stdout).Encode(out)
	}

	fmt.Printf("\nSwiftInstall 自检（%s/%s）\n\n", runtime.GOOS, runtime.GOARCH)
	if pmErr != nil {
		fmt.Printf("  包管理器        ✗ %v\n", pmErr)
	} else {
		// 名字放在 ✓ 之后，别放进标签列：标签列固定 16 列宽（8 列文字 + 8 空格），
		// `%-8s` 把 "winget" 塞进去会让这一行的 ✓ 比其它行右移两列。
		fmt.Printf("  包管理器        ✓ %s\n", pmName)
	}
	if instErr != nil {
		fmt.Printf("  已装扫描        ✗ %v\n", instErr)
	} else if instCount == 0 {
		// 扫描成功但一个应用都没识别到：不当作成功（避免误导性的绿色 ✓），
		// 如实提示扫描可能不可用或受限。
		fmt.Printf("  已装扫描        ! 未识别到任何已装应用（扫描可能不可用或受限，结果不可信）\n")
	} else {
		fmt.Printf("  已装扫描        ✓ 识别到 %d 条已装记录（同一软件可能同时有包 ID 与显示名）\n", instCount)
	}
	if listErr != nil {
		fmt.Printf("  软件清单        ✗ %v\n", listErr)
	} else {
		fmt.Printf("  软件清单        ✓ %d 份，共 %d 项（含平替）\n", len(listNames), total)
		fmt.Printf("    新鲜 %d · 较久 %d · 需复核 %d\n", fresh, aging, stale)
		if stale > 0 {
			fmt.Printf("    提示：有 %d 项资料超过一年未复核，可用 `sis toollist verify` 查看。\n", stale)
		}
	}
	if cfg.Configured() {
		fmt.Printf("  AI / LLM        ✓ 已配置（%s）\n", cfg.Model)
	} else {
		fmt.Printf("  AI / LLM        ○ 未配置（`sis llm set` 可启用 AI 补全）\n")
	}
	// Where to look when something goes wrong, and whether this run already had
	// trouble. A user who reports "it didn't work" can be asked for this file.
	if logger.Enabled() {
		errs, warns := logger.Counts()
		state := "本次运行没有错误"
		if errs > 0 {
			state = fmt.Sprintf("本次运行 %d 条错误、%d 条警告", errs, warns)
		} else if warns > 0 {
			state = fmt.Sprintf("本次运行 %d 条警告", warns)
		}
		fmt.Printf("  运行日志        ✓ %s\n", state)
		fmt.Printf("    位置 %s\n", logger.Path())
		fmt.Printf("    出问题可运行 `sis logs --bundle` 打包一份用于反馈。\n")
	} else {
		fmt.Printf("  运行日志        ! 未启用（日志写入失败，功能不受影响）\n")
	}
	fmt.Println()
	return doctorExit(pmErr)
}

// doctorExit 把体检结果翻成退出码。
//
// 只有「包管理器不可用」算环境不可用：已装扫描失败可能只是权限或临时故障，
// 把它也算成失败会让这条命令在正常机器上误报。返回的 error 由 main 映射成
// ExitEnv（3），脚本写 `sis doctor || 修环境` 才成立。
func doctorExit(pmErr error) error {
	if pmErr == nil {
		return nil
	}
	return withCode(ExitEnv, fmt.Errorf("包管理器不可用：%w", pmErr))
}

// summarizeFreshness counts items + equivalences across the named toollists by
// freshness state. Kept pure for testing.
func summarizeFreshness(names []string, now time.Time) (total, fresh, aging, stale int) {
	for _, n := range names {
		c, err := toollist.LoadBuiltinNamed(n)
		if err != nil {
			continue
		}
		add := func(verifiedAt string) {
			total++
			switch st, _ := toollist.Staleness(verifiedAt, now); st {
			case toollist.FreshnessFresh:
				fresh++
			case toollist.FreshnessAging:
				aging++
			case toollist.FreshnessStale:
				stale++
			}
		}
		for _, it := range c.Items {
			add(it.VerifiedAt)
		}
		for i := range c.Equivalences {
			add(c.Equivalences[i].VerifiedAt)
		}
	}
	return
}
