// Package shortcut 创建与删除桌面快捷方式。
//
// 为什么需要它：装完之后必须有一个"能点开的东西"。没有入口的软件，对不熟悉
// 命令行的人来说等于没装——他会去开始菜单找，找不到就认为装失败了。
package shortcut

import (
	"strings"
)

// Result 描述一次创建/删除的结果，供命令输出。
type Result struct {
	Created []string
	Skipped []string
	Removed []string
}

// appBundleName 是 macOS 上那个 .app 的名字（也是 Info.plist 里的 CFBundleName）。
const appBundleName = "SwiftInstall"

// launcherScript 生成 .app 里那个可执行脚本。
//
// 它只做一件事：exec 已安装的 sis gui —— 有桌面窗口就开窗口，没有就在浏览器里
// 打开。这样升级二进制不需要重建 .app，包装层永远不需要跟着变。
//
// 路径用单引号包住并把内嵌的单引号转义（' → '\”）：用户名里带空格或引号是
// 真实存在的，而一个拼坏的启动脚本表现为「双击没反应」。
func launcherScript(exePath string) string {
	quoted := "'" + strings.ReplaceAll(exePath, "'", `'\''`) + "'"
	return "#!/bin/bash\n" +
		"# 由 `sis shortcut` 生成。删除 SwiftInstall.app 即可去掉这个入口。\n" +
		"exec " + quoted + " gui \"$@\"\n"
}

// infoPlist 生成 .app 的 Info.plist。
//
// 不设 LSUIElement：启动器会打开浏览器，Dock 上留一个图标让用户知道
// 「后台那个本地服务」是它，退出它等于关掉服务。
func infoPlist() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>` + appBundleName + `</string>
	<key>CFBundleDisplayName</key><string>` + appBundleName + `</string>
	<key>CFBundleIdentifier</key><string>com.cgartlab.swiftinstall</string>
	<key>CFBundleExecutable</key><string>` + appBundleName + `</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>1.0</string>
	<key>CFBundleVersion</key><string>1</string>
	<key>LSMinimumSystemVersion</key><string>11.0</string>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
`
}
