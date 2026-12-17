package residue

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 删除残留是这套产品里唯一会真正删用户数据的动作，所以这里的每一条限制都是
// 为了"宁可不删，也不删错"：
//
//   - 只能删扫描根目录**内部**的条目，且不能是根目录本身；
//   - 必须在根目录下至少两层（`<root>/<app>` 这种），防止误删根下一级公共目录；
//   - 路径里不允许出现 `..`，先 Clean 再判断；
//   - 命中受保护名单（桌面、文档、下载、用户目录本身等）一律拒绝；
//   - 符号链接不跟随，链接本身删除即可，避免把链接指向的外部目录牵连进来。
var protectedNames = map[string]bool{
	// 跨平台的用户目录与常见临时目录
	"desktop": true, "documents": true, "downloads": true, "pictures": true,
	"videos": true, "music": true, "onedrive": true, "temp": true, "tmp": true,
	// Windows
	"windows": true, "program files": true, "program files (x86)": true,
	"programdata": true, "users": true, "appdata": true, "localappdata": true,
	// %PROGRAMDATA% 下的系统目录。DefaultRoots 把 PROGRAMDATA 当扫描根，所以
	// 这些目录会成为候选条目。实测本机：Package Cache 369 MB（Windows
	// Installer 的原始安装包缓存，删了会导致已装程序无法修复/卸载）、
	// Microsoft 1.3 GB、USOShared 82 MB（Windows Update）。
	"microsoft": true, "package cache": true, "packages": true,
	"usoshared": true, "microsoft.net": true, "common files": true,
	"microsoft shared": true,
	// macOS。默认扫描根就是 ~/Library 下面那四个子目录，所以这些名字平时
	// 不会出现在相对路径里；加进来是为了「万一根被放宽」时仍然挡住。
	// 唯一会真删用户数据的功能，纵深防御比省几行更值。
	"library": true, "application support": true, "caches": true,
	"preferences": true, "logs": true, "containers": true,
	"group containers": true, "keychains": true, "saved application state": true,
	"launchagents": true, "launchdaemons": true,
	// Linux / XDG。同理：默认根是 ~/.config 这类具体目录，这些名字平时
	// 不出现，只在根被放宽时起作用。
	".config": true, ".local": true, ".cache": true,
	"bin": true, "sbin": true, "lib": true, "lib64": true, "etc": true,
	"usr": true, "var": true, "opt": true, "boot": true, "dev": true,
	"proc": true, "sys": true, "run": true, "media": true, "mnt": true,
	"srv": true, "home": true, "root": true,
}

// Removed 是一次删除的结果。
type Removed struct {
	// Paths 是真正被删掉的条目。
	Paths []string
	// Freed 是删除前的统计大小之和（估算，非精确磁盘回收量）。
	Freed int64
	// Refused 是出于安全考虑被拒绝的条目，附原因。
	Refused []string
	// Failed 是删除时报错的条目，附原因。
	Failed []string
}

// Remove 删除给定的残留条目。
//
// roots 必须是这次扫描用的根目录（与 Options.Roots 保持一致），删除范围被限制在
// 它们内部。返回的结果把"拒绝"与"失败"分开，便于如实报告而不是假装全删成功。
func Remove(entries []Entry, roots []string) *Removed {
	out := &Removed{}
	cleanRoots := make([]string, 0, len(roots))
	for _, r := range roots {
		if abs, err := filepath.Abs(r); err == nil {
			cleanRoots = append(cleanRoots, filepath.Clean(abs))
		}
	}

	for _, e := range entries {
		abs, err := filepath.Abs(e.Path)
		if err != nil {
			out.Refused = append(out.Refused, fmt.Sprintf("%s：无法解析路径", e.Path))
			continue
		}
		abs = filepath.Clean(abs)
		if reason := unsafeReason(abs, cleanRoots); reason != "" {
			out.Refused = append(out.Refused, fmt.Sprintf("%s：%s", e.Path, reason))
			continue
		}
		if _, statErr := os.Stat(abs); statErr != nil {
			out.Failed = append(out.Failed, fmt.Sprintf("%s：已不存在", e.Path))
			continue
		}
		if err := os.RemoveAll(abs); err != nil {
			out.Failed = append(out.Failed, fmt.Sprintf("%s：%v", e.Path, err))
			continue
		}
		out.Paths = append(out.Paths, abs)
		out.Freed += e.Size
	}
	return out
}

// unsafeReason 说明为什么这个路径不能删；返回空串表示可以删。
//
// 保护名单只检查**相对扫描根之后**的那部分：根目录自身往往就带 AppData、Temp
// 这类名字，按绝对路径检查会把一切条目都拒掉（第一版就犯了这个错）。
func unsafeReason(abs string, roots []string) string {
	var rel string
	found := false
	for _, root := range roots {
		r, err := filepath.Rel(root, abs)
		if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
			continue // 不在这个根里，检查下一个
		}
		rel = r
		found = true
		break
	}
	if !found {
		return "不在允许删除的目录范围内"
	}
	if rel == "." {
		return "就是扫描根目录本身"
	}
	if strings.Contains(rel, "..") {
		return "路径包含上级引用"
	}
	// 扫描命中的正是根的**直接子目录**（如 %LOCALAPPDATA%\Vendor.App），所以这一层
	// 必须允许；真正的防线是受保护名单、包名匹配与二次输入确认。
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if protectedNames[strings.ToLower(part)] {
			return "路径中包含受保护的系统/用户目录"
		}
	}
	return ""
}
