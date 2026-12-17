package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/cgartlab/SwiftInstall/internal/residue"
	"github.com/spf13/cobra"
)

func newResidueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "residue",
		Short: "查找已卸载软件留下的目录（默认只报告，--purge 可删）",
		Long: `按清单找出已被卸载、但数据目录还在的软件，列出可能残留的路径与占用大小。

默认只报告、不删除：匹配只看目录名，同名目录可能属于别的软件。

加 --purge 才会删除，而且要输入「删除残留」四个字确认；删除范围被限制在
本次扫描的目录内部，受保护的系统/用户目录一律拒绝。删除不可撤销。

先用 sis status 看哪些已卸载，再用这里看它们的痕迹落到了哪里。`,
		Example: `  sis residue                检查清单里已卸载软件的残留
  sis residue --all          检查清单里所有软件的目录占用
  sis residue --format json  输出机器可读的路径与大小
  sis residue --purge        确认后删除这些残留目录（需输入「删除残留」）`,
		Args: cobra.NoArgs,
		RunE: runResidue,
	}
	cmd.Flags().Bool("all", false, "检查清单里所有软件（不只已卸载的）")
	cmd.Flags().Bool("purge", false, "删除找到的残留目录（会要求输入「删除残留」确认）")
	return cmd
}

func runResidue(cmd *cobra.Command, args []string) error {
	all, _ := cmd.Flags().GetBool("all")
	format, _ := cmd.Flags().GetString("format")
	purge, _ := cmd.Flags().GetBool("purge")

	// --purge 要人工输入「删除残留」才动手，而 json / silent 恰恰是「没有人在
	// 看着」的输出模式。以前这两个开关凑在一起时，代码在写 JSON 之后就直接
	// return，--purge 被静默丢弃：一个文件都没删，退出码还是 0。
	// 与其猜用户想要哪一个，不如让它报错。
	if purge && format != "table" {
		return fmt.Errorf("--purge 需要人工确认，不能与 --format %s 一起用\n\n"+
			"只看报告：sis residue --format %s\n执行删除：sis residue --purge", format, format)
	}

	manifestPath, err := manifestPathFrom(cmd)
	if err != nil {
		return err
	}
	m, err := loadManifest(manifestPath)
	if err != nil {
		return fmt.Errorf("解析清单文件失败: %w", err)
	}

	be, berr := backend.ForCurrentOS()
	installed := map[string]bool{}
	if berr == nil {
		if derr := be.Detect(); derr == nil {
			if provider, ok := be.(backend.InstalledSetProvider); ok {
				if set, serr := provider.InstalledSet(context.Background()); serr == nil {
					installed = set
				}
			}
		}
	}
	if len(installed) == 0 {
		// Without knowing what is installed, the "uninstalled only" view would
		// be wrong for every package, so scan them all and say why.
		all = true
	}

	var candidates []manifest.Package
	for _, p := range m.Packages {
		isInstalled := installed[p.ID] || installed[strings.ToLower(p.ID)]
		if all || !isInstalled {
			candidates = append(candidates, p)
		}
	}

	ids := make([]string, 0, len(candidates))
	for _, p := range candidates {
		ids = append(ids, p.ID)
	}
	entries, err := residue.Scan(ids, residue.Options{})
	if err != nil {
		return fmt.Errorf("扫描残留失败: %w", err)
	}
	logger.Info("残留检查完成", "packages", len(ids), "found", len(entries))

	if format == "json" {
		type jsonEntry struct {
			Package string `json:"package"`
			Path    string `json:"path"`
			Kind    string `json:"kind"`
			Size    int64  `json:"sizeBytes"`
			Human   string `json:"size"`
			Reason  string `json:"reason"`
		}
		out := struct {
			Source  string      `json:"source"`
			Scanned int         `json:"scanned"`
			All     bool        `json:"all"`
			Entries []jsonEntry `json:"entries"`
		}{Source: manifestPath, Scanned: len(ids), All: all}
		for _, e := range entries {
			out.Entries = append(out.Entries, jsonEntry{
				Package: e.Package, Path: e.Path, Kind: e.Kind,
				Size: e.Size, Human: residue.HumanSize(e.Size), Reason: e.Reason,
			})
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	if format == "silent" {
		return nil
	}

	printResidue(manifestPath, len(ids), all, purge, entries)

	if purge {
		return purgeResidue(entries)
	}
	return nil
}

// purgeResidue 删除扫描出的残留目录。
//
// 这是整套产品里唯一真正删用户数据的动作，所以要求：列出将要删什么、说明不可撤销、
// 必须输对「删除残留」四个字。非交互环境（没有能回答的人）一律不动手。
func purgeResidue(entries []residue.Entry) error {
	if len(entries) == 0 {
		fmt.Fprintln(os.Stderr, "  没有找到可删除的残留。")
		return nil
	}

	var total int64
	for _, e := range entries {
		total += e.Size
	}
	fmt.Fprintf(os.Stderr, "\n  将要删除 %d 个目录，合计 %s。\n", len(entries), residue.HumanSize(total))
	fmt.Fprintln(os.Stderr, "  删除不可撤销：里面的数据、配置、缓存都会消失。")
	fmt.Fprintln(os.Stderr, "  只删上面列出的路径；受保护的系统/用户目录会被拒绝。")

	switch askWord("  输入「删除残留」确认：", "删除残留") {
	case consentYes:
		res := residue.Remove(entries, residue.DefaultRoots())
		if len(res.Paths) > 0 {
			fmt.Fprintf(os.Stderr, "\n  已删除 %d 个目录，释放约 %s。\n", len(res.Paths), residue.HumanSize(res.Freed))
			for _, p := range res.Paths {
				fmt.Fprintln(os.Stderr, "    · "+p)
				logger.Info("删除残留", "path", p)
			}
		}
		if len(res.Refused) > 0 {
			fmt.Fprintf(os.Stderr, "\n  出于安全考虑跳过了 %d 项：\n", len(res.Refused))
			for _, r := range res.Refused {
				fmt.Fprintln(os.Stderr, "    · "+r)
				logger.Warn("跳过残留删除", "reason", r)
			}
		}
		if len(res.Failed) > 0 {
			fmt.Fprintf(os.Stderr, "\n  %d 项删除失败：\n", len(res.Failed))
			for _, f := range res.Failed {
				fmt.Fprintln(os.Stderr, "    · "+f)
			}
		}
		if len(res.Paths) == 0 && len(res.Failed) == 0 {
			return fmt.Errorf("没有任何目录被删除")
		}
		return nil

	case consentNo:
		fmt.Fprintln(os.Stderr, "  已取消，没有删除任何文件。")
		return nil

	default:
		fmt.Fprintln(os.Stderr, "  没有收到确认输入，已停止。")
		fmt.Fprintln(os.Stderr, "  非交互环境不支持 --purge；请先在终端里运行，或手动删除上面列出的目录。")
		// 与 install/uninstall 保持一致：没执行的事不能以退出码 0 结束。
		return usageErrorf("非交互环境下 --purge 需要人工确认")
	}
}

func printResidue(source string, scanned int, all, purge bool, entries []residue.Entry) {
	fmt.Fprintf(os.Stderr, "\n  残留检查 · %s\n", source)
	fmt.Fprintf(os.Stderr, "  %s\n", strings.Repeat("─", 56))

	scope := "已卸载"
	if all {
		scope = "清单内"
	}
	if len(entries) == 0 {
		fmt.Fprintf(os.Stderr, "  在%s的 %d 项里没有发现同名数据目录，挺干净。\n\n", scope, scanned)
		return
	}

	fmt.Fprintf(os.Stderr, "  %s的 %d 项里找到 %d 处同名目录：\n\n", scope, scanned, len(entries))

	// Group by package so several folders of one app read together.
	current := ""
	for _, e := range entries {
		if e.Package != current {
			current = e.Package
			fmt.Fprintf(os.Stderr, "    %s\n", e.Package)
		}
		fmt.Fprintf(os.Stderr, "      %s  ·  %s  ·  %s\n", e.Path, e.Kind, residue.HumanSize(e.Size))
		// 理由要写出来：--purge 会真删数据，用户得知道这条是怎么匹配上的。
		if e.Reason != "" {
			fmt.Fprintf(os.Stderr, "        匹配依据：%s\n", e.Reason)
		}
	}

	fmt.Fprintf(os.Stderr, "\n  只按名称匹配，同名目录可能属于别的软件。\n")
	if purge {
		// 以前这里无条件写「不会删除任何文件」，可 --purge 紧接着就要删——
		// 在破坏性操作之前说这句话，等于把用户往反方向推。
		fmt.Fprintf(os.Stderr, "  加 --purge 并确认后，上面列出的条目会被真的删除，不可撤销。\n\n")
	} else {
		fmt.Fprintf(os.Stderr, "  SwiftInstall 不会删除任何文件，请确认后自行清理。\n\n")
	}
}
