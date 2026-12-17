package cli

import (
	"context"
	"fmt"
	"github.com/cgartlab/SwiftInstall/internal/bootlog"
	logger "github.com/cgartlab/SwiftInstall/internal/log"
	"os"
	"os/signal"
	"syscall"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/desktop"
	"github.com/cgartlab/SwiftInstall/internal/gui"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/spf13/cobra"
)

// guiOptionsFrom resolves everything a GUI session needs from the command's
// flags and the manifest, so the window and the browser cannot disagree about
// what is being installed.
//
// A missing manifest is fine: it becomes a first-run, audit-only session.
func guiOptionsFrom(cmd *cobra.Command) (gui.Options, error) {
	manifestPath, err := manifestPathFrom(cmd)
	firstRun := false
	emptyManifest := false
	var m *manifest.Manifest
	if err != nil {
		presetName, _ := cmd.Flags().GetString("preset")
		fileFlag, _ := cmd.Flags().GetString("file")
		if presetName == "" && fileFlag == "" && resolveManifest() == "" {
			m = &manifest.Manifest{}
			manifestPath = ""
			firstRun = true
		} else {
			return gui.Options{}, err
		}
	} else {
		m, err = loadManifest(manifestPath)
		if err != nil {
			return gui.Options{}, fmt.Errorf("解析清单文件失败: %w", err)
		}
		if err := manifest.Validate(m); err != nil {
			// 空清单等价于「还没有清单」：窗口照开，先做环境体检。
			// 以前这里直接报错，用户把清单条目删光后 `sis app` 窗口根本不出现，
			// 只在终端留一行错误——而「清单文件不存在」却能正常进首次启动态。
			// 真正的校验错误（kind / source 写错）仍然要拦。
			if len(m.Packages) == 0 {
				emptyManifest = true
			} else {
				return gui.Options{}, fmt.Errorf("清单文件校验失败: %w", err)
			}
		}
	}

	be, err := backend.ForCurrentOS()
	if err != nil {
		// 没有包管理器的平台（目前是 Linux）上，界面仍然有用：能看清单、
		// 能看环境体检、能查某个软件是什么。以前这里直接 return，于是
		// `sis web` 连页面都打不开——而 README 恰恰把它推荐给 WSL 和服务器，
		// 发布矩阵里也有 linux/amd64。真正要装东西时后端自己会报清楚原因。
		be = backend.Unsupported{Reason: err.Error()}
	} else if err := be.Detect(); err != nil {
		// 找到了后端却检测不到它（Windows 上 winget 被卸载或不在 PATH）：
		// 与「这个平台没有后端」同样处理——界面照样能开，看清单、做体检、
		// 查软件是什么都不需要包管理器，真要装东西时后端自己会报清楚原因。
		// 以前这里直接返回错误，用户只看到终端一行字，窗口根本不出现。
		be = backend.Unsupported{Reason: err.Error()}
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
	lanWrite, _ := cmd.Flags().GetBool("lan-write")
	port, _ := cmd.Flags().GetInt("port")
	// 端口范围先在这里挡掉。交给 net.Listen 会拿到一句英文的
	// "listen tcp: address 99999: invalid port"，然后按「运行时失败」以退出码 1
	// 结束——可这明明是参数写错了，应该是 ExitUsage(2)，脚本据此就知道该改命令。
	if port < 0 || port > 65535 {
		return gui.Options{}, usageErrorf("--port 的值 %d 不合法：端口范围是 1–65535（0 表示让系统挑一个空闲端口）", port)
	}

	// Loopback by default; --lan binds all interfaces for LAN preview.
	host := "127.0.0.1"
	if lan {
		host = "0.0.0.0"
	}

	source := manifestPath
	openPath := ""
	if firstRun {
		source = "首次启动 · 环境体检"
		openPath = "/audit"
	} else if emptyManifest {
		// 文件在、但一条软件都没有：同样先打开体检页，但来源保留真实路径，
		// 不假装成「首次启动」。
		openPath = "/audit"
	}

	return gui.Options{
		Manifest:     m,
		Source:       source,
		Backend:      be,
		Proxy:        proxy,
		RetryCount:   retryCount,
		RetryDelay:   retryDelay,
		SkipExisting: true,
		Version:      logger.BuildVersion,
		Commit:       logger.BuildCommit,
		Date:         logger.BuildDate,
		Addr:         fmt.Sprintf("%s:%d", host, port),
		Open:         !open,
		OpenPath:     openPath,
		LanWrite:     lan && lanWrite,
	}, nil
}

// addServeFlags are what the browser mode takes: where to listen, and whether to
// open the browser at all (a server has no screen).
func addServeFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("no-open", false, "启动后不自动打开浏览器")
	cmd.Flags().Bool("lan", false, "监听所有网卡（0.0.0.0），供同一局域网内的设备浏览（默认只读）")
	cmd.Flags().Bool("lan-write", false, "允许局域网内的设备发起安装/卸载（配合 --lan；该模式没有身份校验，仅限可信网络）")
	cmd.Flags().Int("port", 0, "监听端口（默认 0 = 随机端口）")
}

func addInstallFlags(cmd *cobra.Command) {
	cmd.Flags().String("proxy", "", "使用指定代理 (例: http://127.0.0.1:10809)")
	cmd.Flags().Int("retry", 0, "失败重试次数")
	cmd.Flags().Int("retry-delay", 3, "重试间隔秒数")
}

// newAppCmd opens the desktop window: the product's own window, not a browser
// tab. Builds without the `gui` tag say so and point at `sis web`.
func newAppCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app",
		Short: "打开桌面窗口（原生窗口，不是浏览器标签页）",
		Long: `在自己的窗口里打开 SwiftInstall：浏览清单、勾选软件、一键安装或卸载，
进度实时更新。窗口用的是系统自带的内核（Windows 的 WebView2、macOS 的
WKWebView），不额外打包浏览器，因此体积和内存都很轻。

用 Ctrl+C 或关闭窗口退出。若当前版本不含桌面窗口，会提示改用 sis web。`,
		RunE: runApp,
	}
	addInstallFlags(cmd)
	return cmd
}

func runApp(cmd *cobra.Command, args []string) error {
	bootlog.Mark("runApp: begin available=%v", desktop.Available())
	if !desktop.Available() {
		// A normal installation ships both binaries side by side. When the desktop
		// one is there, use it: `sis app` should open a window, not explain why
		// this particular executable cannot.
		if launched, err := desktop.LaunchSibling(os.Args[1:]); launched {
			if err != nil {
				return fmt.Errorf("启动桌面版失败: %w", err)
			}
			fmt.Fprintln(os.Stderr, "已用桌面版打开窗口。")
			return nil
		}
		return fmt.Errorf("%w\n改用 `sis web` 在浏览器中打开；或安装带桌面窗口的版本（sis-desktop.exe）", desktop.ErrUnavailable)
	}
	bootlog.Mark("runApp: desktop available, resolving options")
	opts, err := guiOptionsFrom(cmd)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	bootlog.Mark("runApp: calling desktop.Run")
	if err := desktop.Run(ctx, opts); err != nil {
		// 桌面版是 GUI 子系统程序：stdout/stderr 没有去处，用户只会觉得"点了没反应"。
		logger.Error("桌面窗口启动失败", "err", err)
		desktop.ReportFatal(err.Error())
		return err
	}
	return nil
}

// newWebCmd serves the same pages to a browser on a loopback port. It is the
// path for machines without a desktop — WSL, a server over SSH — and for
// previewing from another device on the LAN.
func newWebCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "web",
		Short: "在浏览器中打开图形界面（本机回环地址）",
		Long: `启动 SwiftInstall 的本地图形界面，在浏览器窗口中浏览清单、
勾选软件并一键安装或卸载，安装状态与进度实时更新。

界面默认只监听本机回环地址（127.0.0.1），不会暴露到网络。
使用 --lan 可监听所有网卡（0.0.0.0），供同一局域网内的设备浏览——默认只读，
别的设备只能看，装/卸仍要在这台机器上点。确实需要远程写入时再加 --lan-write：
那个模式没有任何身份校验，同网段的任何设备都能装任意软件，仅限完全可信的网络。
按 Ctrl+C 关闭。`,
		RunE: runWeb,
	}
	addServeFlags(cmd)
	addInstallFlags(cmd)
	return cmd
}

func runWeb(cmd *cobra.Command, args []string) error {
	opts, err := guiOptionsFrom(cmd)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return gui.Run(ctx, opts)
}

// newGUICmd is the original entry point, kept so existing habits and scripts
// keep working: it opens the window when this build has one, and the browser
// otherwise. New work should prefer `app` or `web`, which say which they do.
func newGUICmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gui",
		Short: "打开图形界面（有桌面窗口则开窗口，否则开浏览器）",
		Long: `打开 SwiftInstall 的图形界面。

这一版含桌面窗口时，等同 sis app；否则等同 sis web（在浏览器中打开）。
需要明确指定请直接用 sis app 或 sis web。`,
		RunE: runGUI,
	}
	addServeFlags(cmd)
	addInstallFlags(cmd)
	return cmd
}

func runGUI(cmd *cobra.Command, args []string) error {
	if desktop.Available() {
		// --lan/--port only mean something to a server; say so rather than
		// silently ignoring what the user asked for.
		if lan, _ := cmd.Flags().GetBool("lan"); lan {
			fmt.Fprintln(cmd.ErrOrStderr(), "提示：桌面窗口模式下 --lan 不适用；如需局域网访问请用 `sis web --lan`")
		}
		if cmd.Flags().Changed("port") {
			fmt.Fprintln(cmd.ErrOrStderr(), "提示：桌面窗口模式下 --port 不适用；如需指定端口请用 `sis web --port`")
		}
		return runApp(cmd, args)
	}
	return runWeb(cmd, args)
}
