package cli

import (
	"fmt"
	"github.com/cgartlab/SwiftInstall/internal/bootlog"
	"github.com/cgartlab/SwiftInstall/internal/desktop"
	"github.com/cgartlab/SwiftInstall/internal/update"
	"os"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/spf13/cobra"
)

// Execute is the main entry point for the CLI.
func Execute(version, commit, date string) error {
	bootlog.Mark("cli.Execute: build version")
	logger.BuildVersion = version
	logger.BuildCommit = commit
	logger.BuildDate = date
	// 自动更新要知道当前版本；顺手清掉上次升级留下的 .old-* / .new-* 文件。
	update.SetCurrentVersion(version)
	update.CleanupOldFiles("")
	disableMousetrapIfDesktop()
	rootCmd := newRootCmd(version, commit, date)
	bootlog.Mark("cli.Execute: command tree built")
	err := rootCmd.Execute()
	bootlog.Mark("cli.Execute: Execute returned err=%v", err)
	if err != nil {
		// cobra 的报错是英文，还可能带 Go 内部细节；翻译成中文再往上抛。
		err = humanizeError(err)
		// The one line that makes a failed run findable in the log after the
		// terminal has scrolled away.
		logger.Error("命令失败", "error", err)
	}
	logger.Close()
	return err
}

// disableMousetrapIfDesktop 关掉 cobra 在 Windows 上的「老鼠陷阱」。
//
// cobra 有一条 preExecHook：检测到进程是从资源管理器启动的，就打印
// 「This is a command line tool.」然后 os.Exit(1)。这对命令行工具是善意提醒，
// 对我们却是致命的——双击开始菜单/桌面快捷方式本来就是唯一入口，结果就是
// 用户看到「窗口闪一下就没了」，而且任何日志都来不及写。
//
// 只对桌面构建与 app/gui 启动关闭：纯 CLI 构建被双击时，那句提醒仍然有用。
func disableMousetrapIfDesktop() {
	if desktop.Available() || launchedForDesktop(os.Args[1:]) {

		cobra.MousetrapHelpText = ""
	}
}

// launchedForDesktop 判断参数里是否要求打开桌面窗口。
//
// 只要出现 app / gui 就算——不去猜哪个参数是 flag 的值（`sis --format json app`
// 里 json 是值不是命令，严格解析很容易写错）。放宽是安全的：这个开关只在
// 「进程由资源管理器启动」时才起作用，终端里的正常用法完全不受影响。
func launchedForDesktop(args []string) bool {
	for _, a := range args {
		if a == "app" || a == "gui" {
			return true
		}
	}
	return false
}

// startLogging opens the run's log file. A failure here never stops the command:
// the tool still does its job, it just cannot be diagnosed as easily, and it
// says so once.
func startLogging(cmd *cobra.Command, args []string) {
	bootlog.Mark("logging: begin cmd=%s", cmd.Name())
	verbose, _ := cmd.Flags().GetBool("verbose")
	level := logger.LevelInfo
	if verbose {
		level = logger.LevelDebug
	}
	switch strings.ToLower(os.Getenv("SIS_LOG_LEVEL")) {
	case "debug":
		level = logger.LevelDebug
	case "info":
		level = logger.LevelInfo
	case "warn":
		level = logger.LevelWarn
	case "error":
		level = logger.LevelError
	case "off", "none":
		return
	}
	// `sis logs` exists to read the log; logging itself would push the lines the
	// user came to read off the tail.
	if cmd.Name() == "logs" {
		return
	}

	cfg := logger.Config{
		Path:    os.Getenv("SIS_LOG_FILE"),
		Level:   level,
		Console: verbose,
		JSON:    os.Getenv("SIS_LOG_JSON") == "1",
	}
	if err := logger.Init(cfg); err != nil {
		// Say it on stderr but keep going; the command itself is unaffected.
		if verbose {
			fmt.Fprintf(cmd.ErrOrStderr(), "提示：日志未能写入（%v），本次运行不影响功能\n", err)
		}
		return
	}
	cwd, _ := os.Getwd()
	argv := os.Args
	if len(argv) > 0 {
		argv = argv[1:]
	}
	logger.Info("执行命令", "cmd", cmd.CommandPath(), "argv", strings.Join(argv, " "), "cwd", cwd)
}

func newRootCmd(version, commit, date string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sis",
		Short: "SwiftInstall — 跨平台批量软件安装工具",
		Long: fmt.Sprintf(`SwiftInstall (sis) 帮助你在新系统上一键安装所有常用软件。

支持从 YAML 或 TXT 清单文件批量安装/卸载软件包，
内置国内镜像加速和代理支持，开箱即用。

常用命令:
  sis app              桌面窗口：原生窗口内浏览、勾选、一键安装/卸载
  sis shortcut         %s（装完找不到入口时用）
  sis web              浏览器界面（同一套页面，适合 WSL / 服务器 / 局域网预览）
  sis tui              交互式终端界面：浏览清单、勾选、批量安装/卸载
  sis audit            体检本机已装软件，给出免费/开源平替建议
  sis install          从清单批量安装软件
  sis uninstall        从清单批量卸载软件
  sis residue          查看已卸载软件留下的目录（只报告，不删除）
  sis list             查看清单中的软件列表
  sis status           检查各软件的安装状态
  sis doctor           环境自检（含日志位置与本次运行的错误数）
  sis logs             查看日志，或打包一份用于反馈

使用 "sis <command> --help" 查看各命令的详细用法。`, shortcutEntryName()),
		RunE: func(cmd *cobra.Command, args []string) error {
			// 双击 sis-desktop.exe（不带参数）的人想看到窗口，不是一屏帮助。
			if desktop.Available() {
				return runApp(cmd, args)
			}
			return cmd.Help()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	// cobra 的 help 子命令对未知主题会打英文 "Unknown help topic"，且退出码为 0。
	// 这里换成与其它错误一致的中文提示，并给出下一步。
	cmd.SetHelpCommand(&cobra.Command{
		Use:   "help [command]",
		Short: "查看任意命令的帮助",
		Long:  "查看任意命令的帮助。",
		RunE: func(c *cobra.Command, args []string) error {
			if len(args) == 0 {
				return c.Root().Help()
			}
			target, _, err := c.Root().Find(args)
			if target == nil || err != nil || target == c.Root() {
				return usageErrorf("没有这个命令：%s（用 sis --help 查看全部命令）", args[0])
			}
			return target.Help()
		},
	})
	// 未知 flag / 拼错的简写都是用法错误，退出码要能区分出来。
	cmd.SetFlagErrorFunc(flagError)
	// Validate --format early so a typo (e.g. "jsn") fails loudly instead of
	// silently falling back to the table renderer.
	cmd.PersistentPreRunE = func(c *cobra.Command, args []string) error {
		f, _ := c.Flags().GetString("format")
		switch f {
		case "", "table", "json", "silent":
		default:
			return usageErrorf("无效的 --format %q（可选 table | json | silent）", f)
		}
		startLogging(c, args)
		return nil
	}

	// Global flags
	cmd.PersistentFlags().StringP("preset", "p", "", "使用已保存的预设清单（名称；可用 sis preset list 查看）")
	cmd.PersistentFlags().StringP("file", "f", "", "清单文件路径 (默认自动查找 sis.yaml / software_list.txt)")
	cmd.PersistentFlags().String("format", "table", "输出格式: table, json, silent")
	cmd.PersistentFlags().Bool("no-color", false, "禁用彩色输出")
	cmd.PersistentFlags().BoolP("verbose", "v", false, "在终端显示详细日志（同时写入日志文件）")

	// Register subcommands
	cmd.AddCommand(newAppCmd())
	cmd.AddCommand(newShortcutCmd())
	cmd.AddCommand(newProtocolCmd())
	cmd.AddCommand(newGUICmd())
	cmd.AddCommand(newWebCmd())
	cmd.AddCommand(newTUICmd())
	cmd.AddCommand(newSearchCmd())
	cmd.AddCommand(newAuditCmd())
	cmd.AddCommand(newGuideCmd())
	cmd.AddCommand(newToollistCmd())
	cmd.AddCommand(newExplainCmd())
	cmd.AddCommand(newDoctorCmd())
	cmd.AddCommand(newLogsCmd())
	cmd.AddCommand(newResidueCmd())
	cmd.AddCommand(newPresetCmd())
	cmd.AddCommand(newMirrorCmd())
	cmd.AddCommand(newLLMCmd())
	cmd.AddCommand(newInstallCmd())
	cmd.AddCommand(newUninstallCmd())
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newStatusCmd())
	cmd.AddCommand(newVersionCmd(version, commit, date))
	cmd.AddCommand(newUpdateCmd(version))

	return cmd
}
