package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/update"
	"github.com/spf13/cobra"
)

func newUpdateCmd(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "检查更新，或下载并校验新版本 dmg",
		Long: `查询 GitHub 上最新发布的 SwiftInstall，并与当前版本比较。

默认只检查，不下载也不安装；加 --download 则把最新版本的 macOS dmg
下载到本地，并用同一 release 的 SHA256SUMS 校验。下载后不会自动安装
或替换当前应用——未签名开源版请手动挂载 dmg 安装。

设置环境变量 GITHUB_TOKEN 可提高 GitHub API 的调用额度。

退出码：0 = 检查成功（无论是否有新版本）或下载校验成功；
1 = 检查/下载/校验失败，或使用了 --fail-if-outdated 且存在新版本。`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(cmd, version)
		},
	}

	cmd.Flags().Bool("check", false, "只检查是否有更新（默认行为，保留给脚本显式调用）")
	cmd.Flags().Bool("download", false, "下载最新版本的 macOS dmg 并用 SHA256SUMS 校验（不自动安装）")
	cmd.Flags().String("dir", "", "下载目录（默认 ~/Downloads，仅与 --download 同用）")
	cmd.Flags().String("arch", "", "dmg 架构：arm64 或 amd64（默认按当前平台，仅与 --download 同用）")
	cmd.Flags().Bool("fail-if-outdated", false, "有新版本时以退出码 1 结束（供 CI/发布脚本使用）")

	return cmd
}

func runUpdate(cmd *cobra.Command, version string) error {
	format, _ := cmd.Flags().GetString("format")
	download, _ := cmd.Flags().GetBool("download")
	failIfOutdated, _ := cmd.Flags().GetBool("fail-if-outdated")

	if download && failIfOutdated {
		return errors.New("--download 与 --fail-if-outdated 语义冲突：前者下载，后者只检查；请二选一")
	}
	if !download {
		if cmd.Flags().Changed("dir") || cmd.Flags().Changed("arch") {
			return errors.New("--dir 与 --arch 仅在 --download 时有效")
		}
		return runUpdateCheck(cmd, version, format, failIfOutdated)
	}

	dir, _ := cmd.Flags().GetString("dir")
	archFlag, _ := cmd.Flags().GetString("arch")
	return runUpdateDownload(cmd, version, format, dir, archFlag)
}

func runUpdateCheck(cmd *cobra.Command, version, format string, failIfOutdated bool) error {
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

	if failIfOutdated && info.HasUpdate {
		return fmt.Errorf("发现新版本 %s（当前 %s）", info.Latest, info.Current)
	}
	return nil
}

// runUpdateDownload resolves the latest tag, downloads the matching dmg and
// verifies it. The caller's 15-minute budget covers both the version check and
// the transfer; each HTTP request inside update.Download has its own 2-minute
// timeout.
func runUpdateDownload(cmd *cobra.Command, version, format, dir, archFlag string) error {
	arch, err := resolveDownloadArch(archFlag)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), 15*time.Minute)
	defer cancel()

	info, err := update.Check(ctx, update.DefaultAPIBase, update.DefaultRepo, version)
	if err != nil {
		return fmt.Errorf("检查最新版本失败: %w", err)
	}
	if strings.TrimSpace(info.Latest) == "" {
		return errors.New("无法确定最新版本")
	}

	result, err := update.Download(ctx, update.DefaultAPIBase, update.DefaultRepo, info.Latest, arch, dir)
	if err != nil {
		return fmt.Errorf("下载更新失败: %w", err)
	}

	switch format {
	case "silent":
		// exit code only
	case "json":
		if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
			return err
		}
	default:
		printDownloadResult(result)
	}
	return nil
}

// resolveDownloadArch validates --arch and falls back to the running platform.
// The dmg target is macOS-only, so a Linux/Windows build fails before touching
// the network.
func resolveDownloadArch(flagValue string) (string, error) {
	flagValue = strings.ToLower(strings.TrimSpace(flagValue))
	if flagValue != "" && flagValue != "arm64" && flagValue != "amd64" {
		return "", fmt.Errorf("无效的 --arch %q（可选 arm64 | amd64）", flagValue)
	}
	if runtime.GOOS != "darwin" {
		return "", fmt.Errorf("仅支持 macOS：dmg 下载需要 macOS，当前平台是 %s", runtime.GOOS)
	}
	if flagValue != "" {
		return flagValue, nil
	}
	switch runtime.GOARCH {
	case "arm64", "amd64":
		return runtime.GOARCH, nil
	default:
		return "", fmt.Errorf("当前架构 %s 不受支持（仅 arm64 | amd64）", runtime.GOARCH)
	}
}

// printDownloadResult renders the human-readable download result: where the
// file landed, its actual digest and whether SHA256SUMS confirmed it.
func printDownloadResult(r update.DownloadResult) {
	size := ""
	if fi, err := os.Stat(r.Path); err == nil {
		size = fmt.Sprintf("%.1f MB", float64(fi.Size())/(1024*1024))
	}
	verified := "未通过"
	if r.Verified {
		verified = "通过（SHA256SUMS）"
	}

	fmt.Println()
	fmt.Printf("  版本        %s\n", r.Version)
	fmt.Printf("  资产        %s\n", r.Asset)
	fmt.Printf("  保存到      %s\n", r.Path)
	if size != "" {
		fmt.Printf("  文件大小    %s\n", size)
	}
	fmt.Printf("  实际 SHA256 %s\n", r.SHA256)
	fmt.Printf("  校验结果    %s\n", verified)
	fmt.Println()
	fmt.Println("  未自动安装：请手动挂载 dmg 并把 SwiftInstall 拖入 Applications。")
	fmt.Println()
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
