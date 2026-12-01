package update

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// renameFile and removeFile are indirections so tests can simulate a failed
// swap without needing a real file lock.
var (
	renameFile = os.Rename
	removeFile = os.Remove
)

// permHint appends a plain-language hint when the failure is a permissions
// problem: "Access is denied" alone does not tell someone what to do next.
func permHint(err error) string {
	if os.IsPermission(err) {
		return err.Error() + "（可能需要管理员权限，或程序装在受保护的目录）"
	}
	return err.Error()
}

// replaceExecutable swaps newFile into target.
//
// Windows refuses to overwrite a running executable, but it does allow renaming
// it: the image stays mapped while the name is freed. So the current program is
// renamed to <target>.old-<timestamp> and the new file is renamed into place.
// Every failure path restores the old name, because leaving the user without a
// working program is worse than not updating.
func replaceExecutable(target, newFile string) (oldPath string, err error) {
	info, err := os.Stat(target)
	if err != nil {
		return "", fmt.Errorf("替换程序失败：找不到当前程序 %s（%v）", target, err)
	}
	fi, err := os.Stat(newFile)
	if err != nil {
		return "", fmt.Errorf("替换程序失败：新版本文件不可用（%v）", err)
	}
	if fi.Size() == 0 {
		return "", fmt.Errorf("替换程序失败：新版本文件是空的")
	}

	backup := backupPath(target)
	if err := renameFile(target, backup); err != nil {
		// Nothing has happened yet: the program is exactly where it was.
		return "", fmt.Errorf("替换程序失败：无法把当前程序改名为 %s（%s）；程序未被改动，可继续使用", filepath.Base(backup), permHint(err))
	}

	if err := renameFile(newFile, target); err != nil {
		if restoreErr := renameFile(backup, target); restoreErr != nil {
			// Both failed. Say where the program still is, in full, so the user
			// can recover it by hand instead of hunting for it.
			return "", fmt.Errorf("替换程序失败：%v；并且无法把原程序恢复回 %s（%v）。原程序仍在 %s，请手动把它改名为 %s", err, target, restoreErr, backup, filepath.Base(target))
		}
		return "", fmt.Errorf("替换程序失败：%v；原程序已恢复，当前版本仍可正常使用", err)
	}

	// Best effort: Windows ignores the permission bits anyway.
	_ = os.Chmod(target, info.Mode().Perm())
	return backup, nil
}

// backupPath returns an unused <target>.old-<timestamp> path.
func backupPath(target string) string {
	stamp := time.Now().Format("20060102-150405")
	p := target + ".old-" + stamp
	for i := 1; ; i++ {
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			return p
		}
		p = fmt.Sprintf("%s.old-%s-%d", target, stamp, i)
	}
}

// stageFile copies a verified download next to the executable it replaces, so
// the final swap is a same-volume rename rather than a cross-volume copy.
func stageFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("准备新版本文件失败：%v", err)
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return fmt.Errorf("准备新版本文件失败：无法写入 %s（%s）", filepath.Base(dst), permHint(err))
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return fmt.Errorf("准备新版本文件失败：复制中断（%v）", err)
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return fmt.Errorf("准备新版本文件失败：写入磁盘出错（%v）", err)
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return fmt.Errorf("准备新版本文件失败：写入磁盘出错（%v）", err)
	}
	return nil
}

// CleanupOldFiles deletes the .old-* backups and .new-* leftovers earlier
// upgrades left behind, and returns the paths it managed to remove. Failures are
// ignored on purpose: the running program's own backup stays locked on Windows
// until the next start, and leftover cleanup must never break a launch.
//
// An empty exePath means the running executable.
func CleanupOldFiles(exePath string) []string {
	return cleanupLeftovers(exePath, "")
}

// cleanupLeftovers is CleanupOldFiles with one path to keep: the backup of the
// version replaced in this very run. It is the still-running program's file and
// the only copy of it, so sweeping it away right after a successful swap would
// throw away the rollback the user might still need.
func cleanupLeftovers(exePath, keep string) []string {
	p := exePath
	if p == "" {
		self, err := os.Executable()
		if err != nil {
			return nil
		}
		p = self
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return nil
	}
	dir := filepath.Dir(abs)
	base := filepath.Base(abs)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var removed []string
	for _, e := range entries {
		name := e.Name()
		if name == base {
			continue
		}
		if !strings.HasPrefix(name, base+".old-") && !strings.HasPrefix(name, base+".new-") {
			continue
		}
		full := filepath.Join(dir, name)
		if keep != "" && full == keep {
			continue
		}
		if err := removeFile(full); err == nil {
			removed = append(removed, full)
		}
	}
	return removed
}
