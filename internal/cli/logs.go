package cli

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/spf13/cobra"
)

// logPath 返回当前日志文件路径。
//
// 「sis logs」刻意不初始化日志器（读日志的命令不该往日志里写东西），所以
// logger.Path() 在这条命令里是空串。直接打印它会得到空行、--format json 里是
// 空字符串、反馈包里的 logPath 也是空——反馈包最关键的两个字段全空，等于白打包。
func logPath() string {
	if p := logger.Path(); p != "" {
		return p
	}
	return logger.DefaultPath()
}

// logRunID 返回「最近一次运行」的 run id。
//
// `sis logs` 刻意不初始化日志器，所以 logger.RunID() 在这条命令里是空串——
// 反馈包里最关键的 runId 于是一直是空的，拿到包的人没法定位到具体哪次运行。
// 这里回退到日志尾部最后一条记录的 id。
func logRunID(bundleLogPath string) string {
	if id := logger.RunID(); id != "" {
		return id
	}
	path := bundleLogPath
	if path == "" {
		path = logPath()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if m := runIDPattern.FindStringSubmatch(lines[i]); m != nil {
			return m[1]
		}
	}
	return ""
}

// runIDPattern 匹配日志行里的 run id：`... INFO  [2bpp] ...`。
var runIDPattern = regexp.MustCompile(`\[([0-9a-z]{4})\]`)

func newLogsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logs",
		Short: "查看运行日志；出问题时打包一份用于反馈",
		Long: `SwiftInstall 每次运行都会写一份日志，记录执行了什么命令、对哪些软件做了什么、
后端返回了什么，以及任何错误。排查问题时先看这里。

  sis logs                查看最近 30 行与日志文件位置
  sis logs --tail 200     查看最近 200 行
  sis logs --path         只打印日志文件路径
  sis logs --bundle       打包一份压缩包（日志 + 环境信息），用于反馈

日志默认在系统应用日志目录下；可用环境变量 SIS_LOG_FILE 指定位置，
SIS_LOG_LEVEL=debug|info|warn|error|off 调整详细程度。`,
		Args: cobra.NoArgs,
		RunE: runLogs,
	}
	cmd.Flags().Int("tail", 30, "显示最近多少行")
	cmd.Flags().Bool("path", false, "只打印日志文件路径")
	cmd.Flags().Bool("bundle", false, "打包日志与环境信息（用于反馈问题）")
	return cmd
}

func runLogs(cmd *cobra.Command, args []string) error {
	pathOnly, _ := cmd.Flags().GetBool("path")
	bundle, _ := cmd.Flags().GetBool("bundle")
	tail, _ := cmd.Flags().GetInt("tail")

	if bundle {
		out, err := writeLogBundle()
		if err != nil {
			return err
		}
		fmt.Printf("已生成反馈包：%s\n", out)
		fmt.Println("把它发给我，或附在 issue 里；里面不含任何账号密码，API key 已脱敏。")
		return nil
	}

	if pathOnly {
		fmt.Println(logPath())
		return nil
	}

	if format, _ := cmd.Flags().GetString("format"); format == "json" {
		lines, err := logger.Tail(tail)
		if err != nil {
			return fmt.Errorf("读取日志失败: %w", err)
		}
		errs, warns := logger.Counts()
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{
			"path":   logPath(),
			"lines":  lines,
			"errors": errs,
			"warns":  warns,
		})
	}

	fmt.Printf("日志文件：%s\n", logPath())
	lines, err := logger.Tail(tail)
	if err != nil {
		return fmt.Errorf("读取日志失败: %w", err)
	}
	if len(lines) == 0 {
		fmt.Println("（还没有日志。运行任意命令后就会有。）")
		return nil
	}
	if errs, warns := logger.Counts(); errs > 0 || warns > 0 {
		fmt.Printf("本次运行记录：%d 条错误，%d 条警告\n", errs, warns)
	}
	fmt.Println()
	for _, l := range lines {
		fmt.Println(l)
	}
	return nil
}

// writeLogBundle collects everything needed to explain a failure on a machine
// someone else owns: this run's log (and its rotations), how sis was built, what
// the environment looks like, and the current command line.
//
// It goes to a temporary directory so nothing is added to the user's folders,
// and it carries no configuration secrets — keys are redacted at the point of
// logging, not here.
func writeLogBundle() (string, error) {
	dir, err := os.MkdirTemp("", "sis-bundle-")
	if err != nil {
		return "", fmt.Errorf("创建临时目录失败: %w", err)
	}
	name := fmt.Sprintf("sis-logs-%s.zip", time.Now().Format("20060102-150405"))
	out := filepath.Join(dir, name)

	f, err := os.Create(out)
	if err != nil {
		return "", fmt.Errorf("创建压缩包失败: %w", err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	addFile := func(name, content string) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(content))
		return err
	}

	for _, p := range logger.Files() {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		// 再脱敏一遍：日志里可能有「脱敏功能上线之前」写下的行——老版本会把
		// `sis llm set --api-key sk-xxx` 的 argv 原样记下来。反馈包是要发给
		// 别人的，所以按行过一遍同一个 Redact，历史行也不会带出凭据。
		b = []byte(redactLines(string(b)))
		w, err := zw.Create("logs/" + filepath.Base(p))
		if err != nil {
			return "", err
		}
		if _, err := w.Write(b); err != nil {
			return "", err
		}
	}

	errs, warns := logger.Counts()
	env, _ := json.MarshalIndent(map[string]any{
		"version":   logger.BuildVersion,
		"os":        runtime.GOOS,
		"arch":      runtime.GOARCH,
		"go":        runtime.Version(),
		"runId":     logRunID(""),
		"logPath":   logPath(),
		"errors":    errs,
		"warnings":  warns,
		"generated": time.Now().Format(time.RFC3339),
		"args":      os.Args,
	}, "", "  ")
	if err := addFile("environment.json", string(env)); err != nil {
		return "", err
	}

	// README 要把包里**实际有什么**说全。
	//
	// 以前只写「版本、系统、运行 id」，但 environment.json 里还有 logPath 和
	// args——两者都含你的用户名和完整路径。这个包是要发给别人的，用户有权
	// 知道自己在分享什么，也有权选择不给。
	note := `SwiftInstall 反馈包

里面有什么：
  logs/            本次及最近几次运行的日志（写入时就脱敏，打包时再脱敏一遍，
                   所以老版本留下的历史行也不会带出凭据）
  environment.json 版本、系统、Go 版本、运行 id、错误/警告计数、生成时间，
                   以及**日志路径和命令行**——这两个含你的用户名与完整路径

不含什么：账号密码、LLM API key、Cookie、访问令牌。

不想分享路径怎么办：从 zip 里删掉 environment.json 再发。日志本身足够定位
绝大多数问题；只有在怀疑「装到了哪个目录」「用的是哪份清单」时才需要它。

怎么用：把整个 zip 附在 issue 或发给维护者。
	`
	// 原始字符串末尾会带上闭合反引号前的那个 tab，去掉再写。
	if err := addFile("README.txt", strings.TrimSpace(note)+"\n"); err != nil {
		return "", err
	}

	if err := zw.Close(); err != nil {
		return "", fmt.Errorf("写入压缩包失败: %w", err)
	}
	return out, nil
}

// redactLines 对整份日志逐行脱敏，保留原有换行结构。
//
// 用于打包反馈包：日志是追加写的，里面可能有「脱敏功能上线之前」的历史行，
// 而反馈包要发给别人。这里按行过一遍同一个 Redact，历史行也不会带出凭据。
func redactLines(s string) string {
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		lines[i] = logger.Redact(ln)
	}
	return strings.Join(lines, "\n")
}
