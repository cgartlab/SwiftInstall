// Package logger is sis's diagnostic log: one file per machine, rotated, with a
// per-run id that ties every line of one command together.
//
// It exists for two jobs. The first is support: when something fails on someone
// else's machine, the file says what was run, against what, and what came back.
// The second is repair: errors are counted as they happen, so `sis doctor` can
// report "this run logged 3 errors" and `sis logs bundle` can hand over
// everything needed to reproduce it.
//
// It is deliberately small and dependency-free: a program that installs other
// software must not fail because its own logger did. Every write is best-effort
// — a write error is dropped, never raised.
package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Level is how much detail a line carries. The file gets everything the
// configured level allows; the terminal only gets what the user asked for.
type Level int

const (
	LevelError Level = iota
	LevelWarn
	LevelInfo
	LevelDebug
)

func (l Level) String() string {
	switch l {
	case LevelError:
		return "ERROR"
	case LevelWarn:
		return "WARN"
	case LevelDebug:
		return "DEBUG"
	default:
		return "INFO"
	}
}

// Config is what Init needs.
type Config struct {
	// Path is the log file. Empty picks the OS's place for application logs.
	Path string
	// Level is the lowest level written to the file.
	Level Level
	// Console also writes to stderr, at the same level.
	Console bool
	// MaxSize rotates the file once it grows past this many bytes.
	MaxSize int64
	// Keep is how many rotated files to keep.
	Keep int
	// JSON writes one JSON object per line instead of text.
	JSON bool
}

const (
	defaultMaxSize = 4 << 20 // 4 MB
	defaultKeep    = 3
)

type state struct {
	mu      sync.Mutex
	f       *os.File
	cfg     Config
	path    string
	written int64
	runID   string
	started time.Time
}

// Counts live on the process, not on the file, so `sis doctor` can still report
// what this run saw after the log was closed.
var (
	errs  atomic.Int64
	warns atomic.Int64
)

var (
	current atomic.Pointer[state]
	// active reports whether Init succeeded; before that, logging is a no-op
	// rather than an error, so a read-only log directory never breaks a run.
	active atomic.Bool
)

// DefaultPath is where logs live for this OS, without needing any config.
func DefaultPath() string {
	return filepath.Join(DefaultDir(), "sis.log")
}

// DefaultDir is the directory holding sis's logs.
func DefaultDir() string {
	switch runtime.GOOS {
	case "windows":
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
			return filepath.Join(dir, "sis", "logs")
		}
	case "darwin":
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, "Library", "Logs", "sis")
		}
	default:
		if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
			return filepath.Join(dir, "sis", "logs")
		}
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, ".local", "state", "sis", "logs")
		}
	}
	return filepath.Join(os.TempDir(), "sis-logs")
}

// Init opens the log file. Calling it twice replaces the previous file.
//
// A failure to open the file is returned but is not fatal to the caller: the
// program keeps working with logging disabled, which is the right trade for a
// tool whose job is installing things, not writing diaries.
func Init(cfg Config) error {
	if cfg.MaxSize <= 0 {
		cfg.MaxSize = defaultMaxSize
	}
	if cfg.Keep <= 0 {
		cfg.Keep = defaultKeep
	}
	path := cfg.Path
	if path == "" {
		path = DefaultPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建日志目录失败: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %w", err)
	}
	st := &state{
		f:       f,
		cfg:     cfg,
		path:    path,
		runID:   newRunID(),
		started: time.Now(),
	}
	if info, err := f.Stat(); err == nil {
		st.written = info.Size()
	}
	current.Store(st)
	active.Store(true)
	// A new run starts with empty counters: `sis doctor` reports this run, not
	// every run this process ever had.
	errs.Store(0)
	warns.Store(0)
	Info("进程启动", "version", BuildVersion, "os", runtime.GOOS, "arch", runtime.GOARCH, "pid", os.Getpid())
	return nil
}

// BuildVersion is set by the CLI so the first log line names the build.
var BuildVersion = "dev"

// BuildCommit / BuildDate 同样由 CLI 注入：只报版本号时，无法判断手上的二进制
// 到底对应哪次提交（审计时就因为这个把「已修」当成了「没修」）。
var (
	BuildCommit = "none"
	BuildDate   = "unknown"
)

// Close flushes and closes the file. Safe to call twice.
func Close() {
	st := current.Swap(nil)
	active.Store(false)
	if st == nil {
		return
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.f != nil {
		_ = st.f.Sync()
		_ = st.f.Close()
		st.f = nil
	}
}

// Path is the file being written, or "" when logging is off.
func Path() string {
	if st := current.Load(); st != nil {
		return st.path
	}
	return ""
}

// RunID identifies this process's lines. Short, and different per run.
func RunID() string {
	if st := current.Load(); st != nil {
		return st.runID
	}
	return ""
}

// Counts reports (errors, warnings) since the process started — what
// `sis doctor` shows so a user can tell whether the last run had trouble.
func Counts() (e, w int64) { return errs.Load(), warns.Load() }

// Enabled reports whether lines are being written.
func Enabled() bool { return active.Load() }

// Error logs a failure. Use it at the point where something is actually wrong,
// not for every branch that returns an error.
func Error(msg string, kv ...any) { log(LevelError, msg, kv...) }

// Warn logs something recoverable or unexpected.
func Warn(msg string, kv ...any) { log(LevelWarn, msg, kv...) }

// Info logs a normal milestone: a command starting, an action taken.
func Info(msg string, kv ...any) { log(LevelInfo, msg, kv...) }

// Debug logs the detail needed to reproduce a problem: exact commands, exit
// codes, timings. It reaches the file when the level allows and the terminal
// only with --verbose.
func Debug(msg string, kv ...any) { log(LevelDebug, msg, kv...) }

// Err logs err and returns it unchanged, so callers can wrap in one line:
//
//	return logger.Err(err, "安装失败", "id", id)
func Err(err error, msg string, kv ...any) error {
	if err == nil {
		return nil
	}
	kv = append(kv, "error", err.Error())
	log(LevelError, msg, kv...)
	return err
}

func log(l Level, msg string, kv ...any) {
	st := current.Load()
	if st == nil {
		return
	}
	if l == LevelError {
		errs.Add(1)
	}
	if l == LevelWarn {
		warns.Add(1)
	}
	// The file's level is the floor; the terminal's is its own gate.
	toFile := l <= st.cfg.Level
	toConsole := st.cfg.Console && l <= st.cfg.Level
	if !toFile && !toConsole {
		return
	}

	line := st.format(l, msg, kv)
	st.mu.Lock()
	defer st.mu.Unlock()
	if toFile && st.f != nil {
		if n, err := st.f.WriteString(line); err == nil {
			st.written += int64(n)
			if st.written >= st.cfg.MaxSize {
				st.rotateLocked()
			}
		}
	}
	if toConsole {
		_, _ = os.Stderr.WriteString(line)
	}
}

// format renders one line. Text form is readable on its own; JSON form is for
// parsing a bundle later.
func (st *state) format(l Level, msg string, kv []any) string {
	ts := time.Now().Format("2006-01-02T15:04:05.000Z07:00")
	if st.cfg.JSON {
		var b strings.Builder
		b.WriteString(`{"t":"`)
		b.WriteString(ts)
		b.WriteString(`","level":"`)
		b.WriteString(l.String())
		b.WriteString(`","run":"`)
		b.WriteString(st.runID)
		b.WriteString(`","msg":`)
		b.WriteString(jsonString(msg))
		for i := 0; i+1 < len(kv); i += 2 {
			k, ok := kv[i].(string)
			if !ok {
				continue
			}
			b.WriteString(",")
			b.WriteString(jsonString(k))
			b.WriteString(":")
			b.WriteString(jsonValue(kv[i+1]))
		}
		b.WriteString("}\n")
		return b.String()
	}

	var b strings.Builder
	b.WriteString(ts)
	b.WriteByte(' ')
	b.WriteString(pad(l.String(), 5))
	b.WriteString(" [")
	b.WriteString(st.runID)
	b.WriteString("] ")
	b.WriteString(oneLine(msg))
	for i := 0; i+1 < len(kv); i += 2 {
		k := fmt.Sprint(kv[i])
		b.WriteByte(' ')
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(Textify(kv[i+1]))
	}
	b.WriteByte('\n')
	return b.String()
}

// Textify renders a value for the text log: values with spaces are quoted, so a
// path or message stays one field and the line can be read field by field.
//
// 这里是所有文本日志的唯一出口，所以凭据脱敏放在这里做：调用方把 `--api-key`
// 这类参数原样传进来（`argv="llm set --api-key xxx"`）时，也能在落盘前被抹掉。
// 之前只有 `Var()` 脱敏，而 `Info(...)` 走的是 Textify，于是明文进了日志、
// 也进了 `sis logs --bundle` 生成的反馈包。
func Textify(v any) string {
	switch t := v.(type) {
	case nil:
		return "-"
	case string:
		t = Redact(t)
		if t == "" {
			return `""`
		}
		// 换行先转义：一条日志只能占一行，否则文件里会出现没有时间戳的孤立行，
		// `grep '^2026-'` / `awk` 之类的解析会把它们丢掉。错误消息最容易带换行
		// （「非交互环境下卸载需要 --yes\n\n先用 --dry-run 查看计划…」）。
		t = oneLine(t)
		if strings.ContainsAny(t, " \t\"=") {
			return `"` + strings.ReplaceAll(t, `"`, `\"`) + `"`
		}
		return t
	case error:
		return Textify(t.Error())
	case time.Duration:
		return t.Round(time.Millisecond).String()
	default:
		return fmt.Sprint(v)
	}
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func jsonValue(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int, int64, int32, uint, uint32, uint64, float64, float32:
		return fmt.Sprint(t)
	case time.Duration:
		return fmt.Sprintf("%d", t.Milliseconds())
	default:
		return jsonString(Textify(v))
	}
}

func pad(s string, n int) string {
	for len(s) < n {
		s += " "
	}
	return s
}

// rotateLocked moves the current file aside and starts a new one. Caller holds
// st.mu.
func (st *state) rotateLocked() {
	if st.f == nil {
		return
	}
	_ = st.f.Close()
	st.f = nil

	// sis.log -> sis.log.1, .1 -> .2, ... oldest dropped.
	for i := st.cfg.Keep - 1; i >= 1; i-- {
		from := fmt.Sprintf("%s.%d", st.path, i)
		to := fmt.Sprintf("%s.%d", st.path, i+1)
		_ = os.Rename(from, to)
	}
	_ = os.Rename(st.path, st.path+".1")

	if f, err := os.OpenFile(st.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		st.f = f
		st.written = 0
	}
}

// newRunID is four lowercase letters/digits: short enough to scan for, unique
// enough to separate runs within one file.
func newRunID() string {
	const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"
	now := time.Now().UnixNano()
	b := make([]byte, 4)
	for i := range b {
		b[i] = alphabet[now%int64(len(alphabet))]
		now /= int64(len(alphabet))
	}
	return string(b)
}

// Tail returns the last n lines of the log file, oldest first. Used by
// `sis logs`; a missing file is an empty result, not an error.
func Tail(n int) ([]string, error) {
	path := Path()
	if path == "" {
		path = DefaultPath()
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if n > 0 && len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines, nil
}

// Files lists the log file and its rotations, newest first — what a bundle
// collects.
func Files() []string {
	path := Path()
	if path == "" {
		path = DefaultPath()
	}
	var out []string
	if _, err := os.Stat(path); err == nil {
		out = append(out, path)
	}
	// Rotations are numbered; collect them in order when they exist.
	for i := 1; i <= defaultKeep+2; i++ {
		p := fmt.Sprintf("%s.%d", path, i)
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// oneLine 把消息里的换行转义成字面的 `\n`，保证一条日志只占一行。
//
// 这个文件的格式是「一行一条」（行尾固定写一个 \n），但调用方传进来的消息
// 里可能带换行——比如 `非交互环境下卸载需要 --yes\n\n先用 --dry-run 查看计划…`。
// 以前原样写出去，日志里就出现没有时间戳的孤立行，`grep '^2026-'` / `awk`
// 之类的解析会把它们丢掉，`sis logs --bundle` 发给维护者的反馈包里也是一样。
// 实测：4896 行的日志里有 63 行没有时间戳。
func oneLine(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", `\n`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	return strings.ReplaceAll(s, "\r", `\n`)
}
