// Package bootlog 记录进程启动过程中的关键节点。
//
// 为什么单独一份：桌面版是 GUI 子系统程序，没有控制台。如果进程在日志器初始化
// **之前**就退出（早退、panic、被外部终止），`sis.log` 里会一行都不留——用户看到
// 的就是"点一下，窗口闪了一下就没了"，而事后没有任何线索。
//
// 这里在 main() 的第一行就开始写一份独立的 boot.log：只追加、不轮转、不做任何
// 可能失败的操作。它的作用不是产品功能，而是让"启动失败"永远有据可查。
package bootlog

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

// dir 返回日志目录。取不到就返回空串，调用方静默跳过。
func dir() string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return filepath.Join(v, "sis", "logs")
	}
	if v, err := os.UserCacheDir(); err == nil {
		return filepath.Join(v, "sis", "logs")
	}
	return ""
}

// Path 是启动日志文件的位置（可能为空：环境里没有任何可写目录时）。
func Path() string {
	d := dir()
	if d == "" {
		return ""
	}
	return filepath.Join(d, "boot.log")
}

// Mark 追加一条阶段记录。任何失败都被吞掉：记录启动过程本身绝不能成为
// 启动失败的原因。
func Mark(stage string, args ...any) {
	p := Path()
	if p == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	msg := stage
	if len(args) > 0 {
		msg = fmt.Sprintf(stage, args...)
	}
	fmt.Fprintf(f, "%s pid=%d %s\n",
		time.Now().Format("2006-01-02T15:04:05.000"), os.Getpid(), msg)
}

// Catch 在 defer 里调用，把 panic 连同堆栈写进启动日志。
//
// GUI 程序 panic 时，堆栈默认写到 stderr——而 stderr 没有去处，等于没有。
// 用了这个之后，用户报"闪退"，我们至少能看到是哪一行。
func Catch() {
	r := recover()
	if r == nil {
		return
	}
	Mark("PANIC: %v\n%s", r, debug.Stack())
	// 让进程照常退出（panic 的语义），只是先留下证据。
	panic(r)
}
