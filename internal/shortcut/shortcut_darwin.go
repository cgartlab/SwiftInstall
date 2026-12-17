//go:build darwin

package shortcut

import (
	"fmt"
	"os"
	"path/filepath"
)

// NeedsWindowBinary 见 shortcut_windows.go：macOS 的入口是一层 .app 包装，
// 里面执行 `sis gui` 就够，不需要另一个窗口版二进制。
func NeedsWindowBinary() bool { return false }

// Create 在 ~/Applications 下建一个 SwiftInstall.app。
//
// macOS 上「能点开的东西」就是一个 .app 包。这里不做代码签名——本地生成的包
// 不带 quarantine 属性，Gatekeeper 不会拦它；真正需要签名的是从网上下载的
// 安装包，那是发布链路的事。包装层只有两个文件：Info.plist 与一个 exec 脚本。
//
// iconPath 在这个平台上不用：.app 的图标来自 Resources/*.icns，而仓库里只有
// .ico。缺图标时 macOS 显示默认应用图标，不影响打开。
func Create(exePath, iconPath string) (*Result, error) {
	if _, err := os.Stat(exePath); err != nil {
		return nil, fmt.Errorf("找不到要启动的程序 %s：%w", exePath, err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("找不到用户主目录：%w", err)
	}
	// ~/Applications 不需要管理员权限，Finder 的「应用程序」侧栏也会显示它。
	// 注意 Go 不会展开 "~"，必须自己拼主目录。
	apps := filepath.Join(home, "Applications")
	bundle := filepath.Join(apps, appBundleName+".app")
	macOS := filepath.Join(bundle, "Contents", "MacOS")
	if err := os.MkdirAll(macOS, 0o755); err != nil {
		return nil, fmt.Errorf("创建 %s 失败：%w", macOS, err)
	}
	if err := os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte(infoPlist()), 0o644); err != nil {
		return nil, fmt.Errorf("写入 Info.plist 失败：%w", err)
	}
	launcher := filepath.Join(macOS, appBundleName)
	if err := os.WriteFile(launcher, []byte(launcherScript(exePath)), 0o755); err != nil {
		return nil, fmt.Errorf("写入启动脚本失败：%w", err)
	}
	// WriteFile 的权限受 umask 影响，显式再设一次，否则可能不可执行。
	if err := os.Chmod(launcher, 0o755); err != nil {
		return nil, fmt.Errorf("设置可执行权限失败：%w", err)
	}
	return &Result{Created: []string{bundle}}, nil
}

// Remove 删除 ~/Applications/SwiftInstall.app。
func Remove() (*Result, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("找不到用户主目录：%w", err)
	}
	bundle := filepath.Join(home, "Applications", appBundleName+".app")
	if _, err := os.Stat(bundle); err != nil {
		return &Result{}, nil
	}
	if err := os.RemoveAll(bundle); err != nil {
		return nil, fmt.Errorf("删除 %s 失败：%w", bundle, err)
	}
	return &Result{Removed: []string{bundle}}, nil
}
