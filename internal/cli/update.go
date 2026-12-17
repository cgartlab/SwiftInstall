package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/update"
	"github.com/spf13/cobra"
)

// updateCheckOnlyFlag and similar are read inside runUpdate; they exist so the
// same command can both ask and act, as `sis update --check` promises.
func newUpdateCmd(version string) *cobra.Command {
	// The GUI's /api/update-check reads the version from the update package;
	// recording it here means both surfaces agree on what "current" is.
	update.SetCurrentVersion(version)

	cmd := &cobra.Command{
		Use:   "update",
		Short: "检查并升级 sis 自身",
		Long: `检查 GitHub 上是否有新的 SwiftInstall 版本，并在确认后下载、校验并替换当前程序。

  默认：检查 → 询问 → 下载 → SHA256 校验 → 替换
  --check  只检查，不下载也不改动任何文件
  --yes    非交互环境（脚本、CI、快捷方式）下直接升级

替换时会把当前程序改名为 sis.exe.old-<时间戳>，再把新版本写到原位置，
重启后生效；任何一步失败都会把原程序恢复回去。` + "\n\n" +
			`检查失败（断网、代理不通、GitHub 限流）会如实报错并以非零退出码结束，
不会把「查不到」说成「已是最新」。`,
		// update 不接受位置参数：`sis update 不是子命令` 以前会照样跑升级，
		// 把多余的那个词静默丢掉。NoArgs 让 humanizeError 接上并给 ExitUsage。
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(cmd, version)
		},
	}
	cmd.Flags().Bool("check", false, "只检查是否有新版本，不下载也不改动任何文件")
	cmd.Flags().Bool("yes", false, "非交互环境直接升级（不再询问）")
	cmd.Flags().String("proxy", "", "使用指定代理 (例: http://127.0.0.1:10809)")
	return cmd
}

// updateOptionsFrom is where a check or an upgrade gets its settings. A
// package-level var so tests can point at a local fake release server and a
// temporary executable instead of GitHub and the real one.
var updateOptionsFrom = func(version, proxy string) update.Options {
	return update.Options{CurrentVersion: version, Proxy: proxy}
}

func runUpdate(cmd *cobra.Command, version string) error {
	format, _ := cmd.Flags().GetString("format")
	checkOnly, _ := cmd.Flags().GetBool("check")
	assumeYes, _ := cmd.Flags().GetBool("yes")
	proxy, _ := cmd.Flags().GetString("proxy")

	out := cmd.OutOrStdout()
	errOut := cmd.ErrOrStderr()
	jsonOut := format == "json"
	silent := format == "silent"

	// Best effort: remove .old-* backups a previous upgrade left behind. The
	// one made by this run is kept (it may be the only copy of the running
	// program until the user restarts).
	update.CleanupOldFiles("")

	opts := updateOptionsFrom(version, proxy)
	ctx := context.Background()

	res, err := update.Check(ctx, opts)
	if err != nil {
		// Already a readable Chinese sentence; returning it keeps the exit code
		// non-zero so a script does not read a failed check as "nothing to do".
		return err
	}

	if checkOnly {
		switch {
		case jsonOut:
			return writeUpdateJSON(out, res)
		case silent:
			return nil
		}
		printUpdateCheck(out, res)
		return nil
	}

	if !res.Comparable {
		// A local `go build` reports "dev". Guessing a comparison here is how a
		// development binary gets silently downgraded to the last release.
		if jsonOut {
			return writeUpdateJSON(out, res)
		}
		printUpdateCheck(out, res)
		return fmt.Errorf("当前版本 %q 是本地构建，不是发布版本，无法与新版本比较，已停止以免误降级；如需覆盖安装请从 https://github.com/%s/%s/releases 手动下载", res.Current, update.RepoOwner, update.RepoName)
	}

	if !res.HasUpdate {
		switch {
		case jsonOut:
			return writeUpdateJSON(out, res)
		case silent:
			return nil
		}
		fmt.Fprintf(out, "已是最新版本（%s）。\n", res.Current)
		if res.Warning != "" {
			fmt.Fprintf(out, "提示：%s\n", res.Warning)
		}
		return nil
	}

	if !silent && !jsonOut {
		printUpdateCheck(out, res)
	}

	if !assumeYes {
		// Same rule as install/uninstall: with nobody able to answer (a pipe, CI,
		// a shortcut), refusing is the only honest response. Replacing the
		// program itself is not something to do unasked.
		if !canAsk() {
			return usageErrorf("当前环境没有可交互的终端，升级需要显式加 --yes（例如：sis update --yes）")
		}
		switch askYes(fmt.Sprintf("下载并升级到 %s ？", res.Latest)) {
		case consentYes:
			// continue
		case consentNo:
			fmt.Fprintln(errOut, "已取消，未做任何更改。")
			return nil
		default:
			return fmt.Errorf("没能读到你的回答，已取消；确认升级请加 --yes")
		}
	}

	if !silent && !jsonOut {
		fmt.Fprintf(errOut, "正在下载并校验 %s …\n", res.Latest)
	}
	report, err := update.Apply(ctx, opts, res)
	if err != nil {
		return err
	}

	if jsonOut {
		return writeUpdateJSON(out, map[string]any{
			"ok":              true,
			"applied":         true,
			"previous":        report.Previous,
			"latest":          report.Latest,
			"target":          report.Target,
			"backup":          report.OldPath,
			"restartRequired": report.RestartRequired,
		})
	}
	if silent {
		return nil
	}
	fmt.Fprintf(out, "\n已升级到 %s。\n", report.Latest)
	if report.OldPath != "" {
		fmt.Fprintf(out, "原版本保留在 %s（下次启动会自动清理）。\n", report.OldPath)
	}
	fmt.Fprintln(out, "请关闭并重新打开 sis（或桌面窗口）以使用新版本。")
	return nil
}

// writeUpdateJSON prints one JSON object, indented so a human can read it too.
func writeUpdateJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// printUpdateCheck is the human-readable form. Release notes are shown up to a
// screenful; the rest lives on the release page, which is always printed.
func printUpdateCheck(w io.Writer, res *update.Result) {
	fmt.Fprintf(w, "\n当前版本  %s\n", res.Current)
	fmt.Fprintf(w, "最新版本  %s\n", res.Latest)
	switch {
	case !res.Comparable:
		fmt.Fprintf(w, "状态      ! %s\n", res.Warning)
	case res.HasUpdate:
		fmt.Fprintln(w, "状态      ↑ 有新版本可用")
	case res.Warning != "":
		fmt.Fprintf(w, "状态      ○ %s\n", res.Warning)
	default:
		fmt.Fprintln(w, "状态      ✓ 已是最新版本")
	}

	if notes := strings.TrimRight(res.Notes, "\r\n"); notes != "" {
		lines := strings.Split(notes, "\n")
		const maxLines = 40
		if len(lines) > maxLines {
			lines = append(lines[:maxLines], "…（说明较长，完整内容见发行页）")
		}
		fmt.Fprintln(w, "\n更新说明")
		fmt.Fprintln(w, "--------")
		for _, line := range lines {
			fmt.Fprintln(w, line)
		}
	}
	if res.HTMLURL != "" {
		fmt.Fprintf(w, "\n发行页    %s\n", res.HTMLURL)
	}
	fmt.Fprintln(w)
}
