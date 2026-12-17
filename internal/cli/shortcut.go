package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/cgartlab/SwiftInstall/internal/desktop"
	"github.com/cgartlab/SwiftInstall/internal/shortcut"
)

// newShortcutCmd 创建或删除开始菜单与桌面快捷方式。
//
// 为什么这个命令必须存在：装完之后没有入口的软件，对不熟悉命令行的人来说等于没装。
// 他会去开始菜单找，找不到就认为装失败了。安装脚本会在装完后自动调它，
// 用户也可以随时自己重建（比如误删了桌面图标）。
// shortcutEntryName 返回这个平台上「能点开的东西」叫什么。
//
// Windows 是开始菜单 + 桌面快捷方式，macOS 是 ~/Applications 下的一个 .app。
// 帮助文案写死 Windows 的说法，Mac 用户会照着去找一个不存在的东西。
func shortcutEntryName() string {
	switch runtime.GOOS {
	case "windows":
		return "开始菜单与桌面快捷方式"
	case "darwin":
		return "~/Applications 里的 SwiftInstall.app"
	}
	return "启动入口"
}
func newShortcutCmd() *cobra.Command {
	var (
		exePath  string
		iconPath string
	)
	cmd := &cobra.Command{
		Use:   "shortcut",
		Short: "创建" + shortcutEntryName(),
		// 用「准备好入口：%s」而不是「创建%s」：macOS 的 %s 以 ~ 开头，
		// 直接拼出来是「创建~/Applications 里的…」，中间缺一个空格，读起来像乱码。
		Long: fmt.Sprintf(`为 SwiftInstall 准备好入口：%s，点击即可打开窗口。

使用 "sis shortcut remove" 可删除。`, shortcutEntryName()),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			exe, err := resolveShortcutTarget(exePath)
			if err != nil {
				return err
			}
			icon := iconPath
			if icon == "" {
				icon = findShortcutIcon(exe)
			}
			res, err := shortcut.Create(exe, icon)
			if err != nil {
				return err
			}
			if len(res.Created) == 0 {
				fmt.Println("没有创建任何快捷方式。")
				return nil
			}
			fmt.Println("已创建快捷方式：")
			for _, p := range res.Created {
				fmt.Println("  " + p)
			}
			fmt.Println("\n现在可以从开始菜单 / 桌面 / 应用程序文件夹打开 SwiftInstall。")
			return nil
		},
	}

	removeCmd := &cobra.Command{
		Use:   "remove",
		Short: "删除" + shortcutEntryName(),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := shortcut.Remove()
			if err != nil {
				return err
			}
			if len(res.Removed) == 0 {
				fmt.Println("没有找到需要删除的快捷方式。")
				return nil
			}
			fmt.Println("已删除：")
			for _, p := range res.Removed {
				fmt.Println("  " + p)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&exePath, "exe", "", "指定要打开的窗口版程序（默认自动查找同目录的 sis-desktop.exe）")
	cmd.Flags().StringVar(&iconPath, "icon", "", "快捷方式图标（默认使用同目录的 SwiftInstall.ico）")
	cmd.AddCommand(removeCmd)
	return cmd
}

// resolveShortcutTarget 决定快捷方式指向哪个程序。
//
// 优先用同目录的窗口版（sis-desktop.exe）：控制台版打开后没有窗口，快捷方式指它
// 等于点了没反应。当前构建自带窗口时退而用自己。
func resolveShortcutTarget(explicit string) (string, error) {
	if explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(abs); err != nil {
			return "", fmt.Errorf("找不到指定的程序: %s", abs)
		}
		return abs, nil
	}

	self, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("无法确定当前程序位置: %w", err)
	}
	self, _ = filepath.Abs(self)
	dir := filepath.Dir(self)

	// macOS / Linux：入口是一层包装（.app / .desktop），里面执行 `sis gui`，
	// 有窗口就开窗口、没有就开浏览器。这种平台不需要另一个「窗口版」二进制。
	if !shortcut.NeedsWindowBinary() {
		return self, nil
	}

	for _, name := range []string{"sis-desktop.exe", "SwiftInstall.exe"} {
		cand := filepath.Join(dir, name)
		if _, err := os.Stat(cand); err == nil {
			return cand, nil
		}
	}
	if desktop.Available() {
		return self, nil
	}
	return "", fmt.Errorf("找不到带窗口的程序（sis-desktop.exe）。\n" +
		"请先安装桌面版，或改用 `sis web` 在浏览器中打开")
}

// findShortcutIcon 找同目录的图标文件；没有就返回空，由系统用程序自带图标。
func findShortcutIcon(exePath string) string {
	dir := filepath.Dir(exePath)
	for _, name := range []string{"SwiftInstall.ico", "app.ico"} {
		cand := filepath.Join(dir, name)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return ""
}
