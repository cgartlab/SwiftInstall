//go:build windows

package shortcut

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/execx"
)

// psCreate 用 WScript.Shell 建 .lnk。
//
// NeedsWindowBinary 说明 Windows 的入口必须指向一个窗口版可执行文件：
// .lnk 直接指 exe，控制台版点了只会弹一个黑框，所以调用方要先去找
// sis-desktop.exe。macOS / Linux 的入口是一层包装，里面执行 `sis gui` 就够。
func NeedsWindowBinary() bool { return true }

// psCreate 用 WScript.Shell 建 .lnk。
//
// 为什么借 PowerShell 而不是自己写 .lnk：.lnk 是二进制格式（Shell Link 头、
// 目标、图标位置、工作目录等多段结构），自己拼容易在别的 Windows 版本上出问题。
// 参数通过环境变量传入，不受路径里的空格与引号影响。
//
// 每个目录单独 try/catch：写不进公共桌面（需要管理员）不应该让开始菜单的
// 快捷方式也一起失败——第一版就是被这个整成"一个都没建成"。
const psCreate = `
$ErrorActionPreference = 'Stop'
$ws = New-Object -ComObject WScript.Shell
foreach ($dir in ($env:SIS_LNK_DIRS -split ';' | Where-Object { $_ })) {
  try {
    if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Path $dir -Force | Out-Null }
    $path = Join-Path $dir 'SwiftInstall.lnk'
    $s = $ws.CreateShortcut($path)
    $s.TargetPath = $env:SIS_LNK_EXE
    $s.Arguments = 'app'
    $s.WorkingDirectory = Split-Path $env:SIS_LNK_EXE -Parent
    $s.Description = 'SwiftInstall — 一键装好常用软件'
    if ($env:SIS_LNK_ICON -and (Test-Path $env:SIS_LNK_ICON)) {
      $s.IconLocation = "$($env:SIS_LNK_ICON),0"
    }
    $s.Save()
    Write-Output "OK|$path"
  } catch {
    Write-Output "ERR|$dir|$($_.Exception.Message)"
  }
}
`

const psRemove = `
$ErrorActionPreference = 'SilentlyContinue'
foreach ($dir in ($env:SIS_LNK_DIRS -split ';' | Where-Object { $_ })) {
  $path = Join-Path $dir 'SwiftInstall.lnk'
  if (Test-Path $path) {
    try { Remove-Item $path -Force; Write-Output "OK|$path" } catch { Write-Output "ERR|$path|$($_.Exception.Message)" }
  }
}
`

// targets 返回要放置快捷方式的目录。
//
// 桌面用**当前用户**的桌面，不用公共桌面：写公共桌面需要管理员权限，
// 而普通用户安装根本不该提权。
func targets() []string {
	var dirs []string
	if appData := os.Getenv("APPDATA"); appData != "" {
		dirs = append(dirs, filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs"))
	}
	if profile := os.Getenv("USERPROFILE"); profile != "" {
		dirs = append(dirs, filepath.Join(profile, "Desktop"))
	} else if public := os.Getenv("PUBLIC"); public != "" {
		dirs = append(dirs, filepath.Join(public, "Desktop"))
	}
	return dirs
}

// runPS 执行一段 PowerShell，解析 "OK\t路径" / "ERR\t路径\t原因" 两种行。
func runPS(script, exePath, iconPath string) (*Result, error) {
	dirs := targets()
	if len(dirs) == 0 {
		return nil, fmt.Errorf("无法确定开始菜单目录（APPDATA 未设置）")
	}
	cmd := execx.CommandBackground("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(),
		"SIS_LNK_EXE="+exePath,
		"SIS_LNK_ICON="+iconPath,
		"SIS_LNK_DIRS="+strings.Join(dirs, ";"),
	)
	out, err := cmd.CombinedOutput()
	res := &Result{}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Split(strings.TrimRight(line, "\r"), "|")
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "OK":
			if exePath == "" {
				res.Removed = append(res.Removed, fields[1])
			} else {
				res.Created = append(res.Created, fields[1])
			}
		case "ERR":
			reason := fields[1]
			if len(fields) > 2 {
				reason += "：" + fields[2]
			}
			res.Skipped = append(res.Skipped, reason)
		}
	}
	if err != nil && len(res.Created)+len(res.Removed) == 0 {
		return res, fmt.Errorf("创建快捷方式失败: %w（%s）", err, strings.TrimSpace(string(out)))
	}
	return res, nil
}

// Create 创建开始菜单与桌面快捷方式。
//
// exePath 指向**带窗口的**二进制；iconPath 为空时用程序自带图标。
func Create(exePath, iconPath string) (*Result, error) {
	if _, err := os.Stat(exePath); err != nil {
		return nil, fmt.Errorf("找不到程序文件 %s", exePath)
	}
	res, err := runPS(psCreate, exePath, iconPath)
	if res != nil && len(res.Created) > 0 {
		refreshShellIcons()
	}
	return res, err
}

// refreshShellIcons 让资源管理器重新读一遍图标缓存。
//
// 为什么需要：图标文件换了、快捷方式也重建了，桌面和任务栏仍可能显示旧图。
// Windows 把图标缓存在 iconcache_*.db 里，而 .lnk 的图标位置还是同一个路径
// （<安装目录>\SwiftInstall.ico），它据此判断「没变化」。实测换掉 .ico 里的
// 美术之后，快捷方式继续显示旧图标，就是这个原因。
//
// ie4uinit.exe -show 是官方留的刷新入口，不用重启 explorer（重启会把用户所有
// 窗口关掉）。失败无所谓：快捷方式本身已经建好了。
func refreshShellIcons() {
	_ = execx.CommandBackground("ie4uinit.exe", "-show").Run()
}

// Remove 删除本项目创建的快捷方式。
func Remove() (*Result, error) {
	return runPS(psRemove, "", "")
}
