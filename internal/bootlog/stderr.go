package bootlog

import (
	"os"
	"path/filepath"
)

// StderrPath 是重定向 stdout/stderr 的位置；与 boot.log 同目录。
func StderrPath() string {
	d := dir()
	if d == "" {
		return ""
	}
	return filepath.Join(d, "stderr.log")
}

// Dir 暴露日志目录，供外部（测试/诊断命令）使用。
func Dir() string { return dir() }

var _ = os.Getenv
