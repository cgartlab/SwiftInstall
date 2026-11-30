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
		Short: "查找已卸载软件留下的目录（只报告，不删除）",
		Long: `按清单找出已被卸载、但数据目录还在的软件，列出可能残留的路径与占用大小。

这是报告，不是清理：匹配只看目录名，同名目录可能属于别的软件，
所以 SwiftInstall 不会删除任何文件，确认后请自行删除。

先用 sis status 看哪些已卸载，再用这里看它们的痕迹落到了哪里。`,
		Example: `  sis residue                检查清单里已卸载软件的残留
  sis residue --all          检查清单里所有软件的目录占用
  sis residue --format json  输出机器可读的路径与大小`,
		Args: cobra.NoArgs,
		RunE: runResidue,
	}
	cmd.Flags().Bool("all", false, "检查清单里所有软件（不只已卸载的）")
	return cmd
}

func runResidue(cmd *cobra.Command, args []string) error {
	all, _ := cmd.Flags().GetBool("all")
	format, _ := cmd.Flags().GetString("format")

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

	printResidue(manifestPath, len(ids), all, entries)
	return nil
}

func printResidue(source string, scanned int, all bool, entries []residue.Entry) {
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
	}

	fmt.Fprintf(os.Stderr, "\n  只按名称匹配，同名目录可能属于别的软件。\n")
	fmt.Fprintf(os.Stderr, "  SwiftInstall 不会删除任何文件，请确认后自行清理。\n\n")
}
