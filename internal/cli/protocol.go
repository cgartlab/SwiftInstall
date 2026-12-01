package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// sis:// 协议：网页上的「导入这份清单」直接交给客户端。
//
// 注册在 HKCU 下，不需要管理员权限；卸载时按同一个键删掉即可。
// 命令格式：sis://import?url=https%3A%2F%2F...
const protocolName = "sis"

func newProtocolCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "protocol",
		Short: "注册 sis:// 链接协议（网页一键导入清单）",
		Long: `注册 sis:// 链接协议。

注册后，网页上的「导入这份清单」可以直接唤起客户端并导入，
不用先下载文件再手动选择。协议写在当前用户下（HKCU），无需管理员。`,
	}
	var remove bool
	install := &cobra.Command{
		Use:   "install",
		Short: "注册 sis:// 协议",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if remove {
				return unregisterProtocol()
			}
			return registerProtocol()
		},
	}
	install.Flags().BoolVar(&remove, "remove", false, "移除已注册的 sis:// 协议")
	cmd.AddCommand(install, &cobra.Command{
		Use:   "remove",
		Short: "移除 sis:// 协议",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return unregisterProtocol()
		},
	})
	return cmd
}

// protocolTarget 返回应当被唤起的可执行文件与参数模板。
func protocolTarget() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	// 优先用带窗口的那份：双击 / 网页唤起都应该开窗口。
	desktop := filepath.Join(dir, "sis-desktop.exe")
	if _, err := os.Stat(desktop); err == nil {
		return desktop, nil
	}
	if strings.Contains(strings.ToLower(filepath.Base(exe)), "desktop") {
		return exe, nil
	}
	return exe, nil
}

func registerProtocol() error {
	exe, err := protocolTarget()
	if err != nil {
		return err
	}
	args := `"app" "%1"`
	if strings.EqualFold(filepath.Base(exe), "sis-desktop.exe") {
		args = `"app" "%1"`
	}
	if err := writeProtocolKey(exe, args); err != nil {
		return err
	}
	fmt.Printf("✓ 已注册 %s:// 协议 → %s\n", protocolName, exe)
	fmt.Println("  现在网页上的「导入这份清单」可以直接唤起客户端了。")
	return nil
}

func unregisterProtocol() error {
	if err := removeProtocolKey(); err != nil {
		return err
	}
	fmt.Printf("✓ 已移除 %s:// 协议\n", protocolName)
	return nil
}

// handleProtocolArg 从命令行参数里取出 sis:// 链接。
//
// 直接双击是 `app`，网页唤起是 `app "sis://import?url=..."`。
func handleProtocolArg(args []string) string {
	for _, a := range args {
		if strings.HasPrefix(strings.ToLower(a), protocolName+"://") {
			return a
		}
	}
	return ""
}
