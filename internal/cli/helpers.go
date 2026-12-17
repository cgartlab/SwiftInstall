package cli

import (
	"fmt"
	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"os"
	"path/filepath"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/preset"
	"github.com/cgartlab/SwiftInstall/internal/ui"
	"github.com/spf13/cobra"
)

// resolveManifest searches for a manifest file in the current directory.
// Returns the first found path, or empty string if none exist.
func resolveManifest() string {
	candidates := []string{
		"sis.yaml",
		"sis.yml",
		"software_list.txt",
		"packages.txt",
	}
	for _, name := range candidates {
		if _, err := os.Stat(name); err == nil {
			return name
		}
	}
	// 当前目录没有时，再看程序自己所在的目录。
	// 从开始菜单、任务栏或快捷方式启动时，工作目录不一定是安装目录，
	// 只按 cwd 找会让用户看到一个空清单，以为软件坏了。
	if self, err := os.Executable(); err == nil {
		dir := filepath.Dir(self)
		for _, name := range candidates {
			cand := filepath.Join(dir, name)
			if _, err := os.Stat(cand); err == nil {
				return cand
			}
		}
	}
	// 最后看用户配置目录。一键安装脚本会把一份起步清单放在这里，
	// 否则新机器上 `sis install` 第一句话就是「未找到清单文件」——
	// 装完却没有东西可装，等于没装（AGENTS.md「装完必须有入口」）。
	if base, err := os.UserConfigDir(); err == nil {
		dir := filepath.Join(base, "sis")
		for _, name := range candidates {
			cand := filepath.Join(dir, name)
			if _, err := os.Stat(cand); err == nil {
				return cand
			}
		}
	}
	return ""
}

// manifestPathFrom resolves the effective manifest path for a command, in this
// order of precedence: --preset (a saved preset) > --file > auto-discovery.
func manifestPathFrom(cmd *cobra.Command) (string, error) {
	if name, _ := cmd.Flags().GetString("preset"); name != "" {
		p, err := preset.Path(name)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(p); err != nil {
			return "", usageErrorf("预设 %q 不存在（用 sis preset list 查看已保存的预设）", name)
		}
		return p, nil
	}
	path, _ := cmd.Flags().GetString("file")
	if path == "" {
		path = resolveManifest()
	}
	if path == "" {
		return "", withCode(ExitEnv, fmt.Errorf("未找到清单文件\n\n"+
			"请使用 -f 指定文件路径、--preset 指定预设，或在当前目录创建 sis.yaml / software_list.txt"))
	}
	// 显式指定的文件必须真的在：以前这里直接放行，错误在更深处以「解析清单
	// 失败」的形式冒出来，用户看不出是路径写错了。
	if info, err := os.Stat(path); err != nil {
		return "", withCode(ExitEnv, fmt.Errorf("清单文件不存在：%s", path))
	} else if info.IsDir() {
		// 传进来一个目录时，os.ReadFile 会给 "Incorrect function." 这种看不懂的
		// Windows 原生错误；直接说清楚它是个目录。
		return "", usageErrorf("这是个目录，不是清单文件：%s", path)
	}
	return path, nil
}

// currentBackend 选后端并完成探测，失败时标成「环境缺失」。
//
// 这一句在 install/uninstall/status/search/tui 里各写过一遍，退出码改造顺手
// 收到一处：漏掉一处，那个命令在没装包管理器的机器上就还是退出码 1。
// currentBackend 挑当前平台的包管理器。
//
// 做成变量是为了让测试能塞一个假后端进来：验证「非交互环境下 uninstall
// 必须拒绝」这件事，需要「有东西可卸」的状态，而那在真实机器上意味着真的
// 有已装软件——不能用真实环境验。换成假后端之后，测试可以断言「拒绝时
// Uninstall 一次都没被调用」，这比只断言退出码更有意义。
var currentBackend = func() (backend.Backend, error) {

	be, err := backend.ForCurrentOS()
	if err != nil {
		return nil, withCode(ExitEnv, err)
	}
	if err := be.Detect(); err != nil {
		return nil, withCode(ExitEnv, err)
	}
	return be, nil
}

// newEngine builds an Engine with the default backend plus any extra
// per-source backends (npm, github) detected on this machine.
func newEngine(be backend.Backend, opts engine.Options) *engine.Engine {
	eng := engine.New(be, opts)
	eng.SetBackends(backend.ExtraBackends())
	return eng
}

// newRenderer creates the appropriate Renderer based on CLI flags.
func newRenderer(cmd *cobra.Command) ui.Renderer {
	format, _ := cmd.Flags().GetString("format")
	noColor, _ := cmd.Flags().GetBool("no-color")

	switch format {
	case "json":
		return ui.NewJSONRenderer()
	case "silent":
		return ui.NewSilentRenderer()
	default:
		return ui.NewTerminalRenderer(!noColor)
	}
}

// loadManifest reads a manifest and reports anything in the file that was not
// understood. The warnings go to the terminal and the log: a field that is
// ignored in silence is how a manifest appears to work and does nothing.
func loadManifest(path string) (*manifest.Manifest, error) {
	m, err := manifest.ParseManifest(path)
	if err != nil {
		// 文件不见了是环境问题（路径写错、清单没放对地方）；
		// 文件在但解析不了是清单本身写错了，属于用法问题。
		if os.IsNotExist(err) {
			return nil, withCode(ExitEnv, err)
		}
		return nil, withCode(ExitUsage, err)
	}
	// 空清单会让 sis install「成功地什么也不做」，用户分不清是文件没读到还是
	// 本来就空。给一句明确的话，走 stderr（不污染 --format json 的 stdout）。
	if len(m.Packages) == 0 {
		fmt.Fprintf(os.Stderr, "  ⚠ 清单里没有任何软件：%s\n", path)
	}

	for _, w := range m.Warnings {
		fmt.Fprintf(os.Stderr, "  ⚠ %s\n", w)
		logger.Warn("清单告警", "file", path, "detail", w)
	}

	return m, nil
}
