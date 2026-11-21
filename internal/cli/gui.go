package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/desktop"
	"github.com/cgartlab/SwiftInstall/internal/gui"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/spf13/cobra"
)

func newGUICmd(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gui",
		Short: "启动本地图形界面（浏览器窗口）",
		Long: `启动 SwiftInstall 的本地图形界面，在浏览器窗口中浏览清单、
勾选软件并一键安装或卸载，安装状态与进度实时更新。

界面默认只监听本机回环地址（127.0.0.1），不会暴露到网络。
使用 --lan 可监听所有网卡（0.0.0.0），供同一局域网内的设备预览；
此时安装/卸载会真实修改本机软件，请仅在可信网络使用。按 Ctrl+C 关闭。`,
		RunE: func(cmd *cobra.Command, args []string) error { return runGUI(cmd, args, version) },
	}

	cmd.Flags().Bool("no-open", false, "启动后不自动打开浏览器")
	cmd.Flags().Bool("lan", false, "监听所有网卡（0.0.0.0），供同一局域网内的设备预览/访问")
	cmd.Flags().Int("port", 0, "监听端口（默认 0 = 随机端口）")
	cmd.Flags().Bool("native", false, "用原生窗口启动（macOS 应用内使用；不监听端口）")
	cmd.Flags().String("host", "web", "宿主模式：web（本地网页）或 cloud（云端服务）")
	cmd.Flags().String("proxy", "", "使用指定代理 (例: http://127.0.0.1:10809)")
	cmd.Flags().Int("retry", 0, "失败重试次数")
	cmd.Flags().Int("retry-delay", 3, "重试间隔秒数")

	return cmd
}

func runGUI(cmd *cobra.Command, args []string, version string) error {
	manifestPath, err := manifestPathFrom(cmd)
	firstRun := false
	var m *manifest.Manifest
	if err != nil {
		// No manifest is fine: fall back to a first-run, audit-only session.
		presetName, _ := cmd.Flags().GetString("preset")
		fileFlag, _ := cmd.Flags().GetString("file")
		if presetName == "" && fileFlag == "" && resolveManifest() == "" {
			m = &manifest.Manifest{}
			manifestPath = ""
			firstRun = true
		} else {
			return err
		}
	} else {
		m, err = manifest.ParseManifest(manifestPath)
		if err != nil {
			return fmt.Errorf("解析清单文件失败: %w", err)
		}
		if err := manifest.Validate(m); err != nil {
			return fmt.Errorf("清单文件校验失败: %w", err)
		}
	}

	be, err := backend.ForCurrentOS()
	if err != nil {
		return err
	}
	if err := be.Detect(); err != nil {
		return err
	}

	proxy, _ := cmd.Flags().GetString("proxy")
	retryCount, _ := cmd.Flags().GetInt("retry")
	retryDelay, _ := cmd.Flags().GetInt("retry-delay")
	if m.Settings.Proxy != "" && !cmd.Flags().Changed("proxy") {
		proxy = m.Settings.Proxy
	}
	if m.Settings.RetryCount > 0 && !cmd.Flags().Changed("retry") {
		retryCount = m.Settings.RetryCount
	}
	if m.Settings.RetryDelay > 0 && !cmd.Flags().Changed("retry-delay") {
		retryDelay = m.Settings.RetryDelay
	}

	open, _ := cmd.Flags().GetBool("no-open")
	lan, _ := cmd.Flags().GetBool("lan")
	port, _ := cmd.Flags().GetInt("port")

	// Loopback by default; --lan binds all interfaces for LAN preview.
	host := "127.0.0.1"
	if lan {
		host = "0.0.0.0"
	}
	addr := fmt.Sprintf("%s:%d", host, port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	source := manifestPath
	if pn, _ := cmd.Flags().GetString("preset"); pn != "" && !cmd.Flags().Changed("file") {
		// 与 session 内切换保持一致：显示 preset: <name> 而不是绝对路径。
		source = "preset: " + pn
	}
	openPath := ""
	if firstRun {
		openPath = "/audit"
	}
	hostMode, _ := cmd.Flags().GetString("host")
	if hostMode == "" {
		hostMode = "web"
	}

	opts := gui.Options{
		Manifest:     m,
		Source:       source,
		Backend:      be,
		Proxy:        proxy,
		RetryCount:   retryCount,
		RetryDelay:   retryDelay,
		SkipExisting: true,
		Addr:         addr,
		Open:         !open,
		OpenPath:     openPath,
		Host:         hostMode,
		Version:      version,
		FirstRun:     firstRun,
	}

	// 原生窗口：不监听端口，把同一个 handler 挂进 WebView。
	// UI 与网页端是同一份资源，只有宿主标记不同。
	if native, _ := cmd.Flags().GetBool("native"); native {
		opts.Host = "native"
		h, err := gui.NewHandler(opts)
		if err != nil {
			return err
		}
		return desktop.Run(desktop.Options{Title: "SwiftInstall", Version: version, Handler: h})
	}
	return gui.Run(ctx, opts)
}
