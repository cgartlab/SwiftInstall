package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func initTemp(t *testing.T, cfg Config) string {
	t.Helper()
	dir := t.TempDir()
	cfg.Path = filepath.Join(dir, "sis.log")
	if cfg.Level == 0 && cfg.MaxSize == 0 {
		cfg.Level = LevelDebug
	}
	if err := Init(cfg); err != nil {
		t.Fatalf("Init: %v", err)
	}
	t.Cleanup(Close)
	return cfg.Path
}

func readLog(t *testing.T, path string) string {
	t.Helper()
	Close()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	return string(b)
}

func TestLevelsAndCounts(t *testing.T) {
	path := initTemp(t, Config{Level: LevelInfo})
	Error("boom", "id", "git")
	Warn("meh")
	Info("ok", "n", 3)
	Debug("hidden")

	got := readLog(t, path)
	if !strings.Contains(got, "ERROR") || !strings.Contains(got, "boom") {
		t.Errorf("error line missing:\n%s", got)
	}
	if !strings.Contains(got, "WARN") {
		t.Errorf("warn line missing:\n%s", got)
	}
	if !strings.Contains(got, "INFO") {
		t.Errorf("info line missing:\n%s", got)
	}
	if strings.Contains(got, "hidden") {
		t.Errorf("debug line should be filtered at LevelInfo:\n%s", got)
	}
	errs, warns := Counts()
	if errs != 1 || warns != 1 {
		t.Errorf("counts = %d/%d, want 1/1", errs, warns)
	}
}

func TestDebugReachesFileAtDebugLevel(t *testing.T) {
	path := initTemp(t, Config{Level: LevelDebug})
	Debug("detail", "arg", "--id Git.Git")
	got := readLog(t, path)
	if !strings.Contains(got, "detail") || !strings.Contains(got, "--id Git.Git") {
		t.Errorf("debug line missing or unquoted:\n%s", got)
	}
}

func TestRunIDIsSharedAndNonEmpty(t *testing.T) {
	path := initTemp(t, Config{Level: LevelInfo})
	id := RunID()
	if len(id) != 4 {
		t.Fatalf("run id %q, want 4 chars", id)
	}
	Info("a")
	Info("b")
	got := readLog(t, path)
	if n := strings.Count(got, "["+id+"]"); n < 3 { // 启动 + a + b
		t.Errorf("run id appears %d times, want >=3:\n%s", n, got)
	}
}

func TestRotationKeepsBoundedFiles(t *testing.T) {
	path := initTemp(t, Config{Level: LevelInfo, MaxSize: 512, Keep: 2})
	// Write well past several rotations.
	for i := 0; i < 200; i++ {
		Info("filler line to push the file over the rotation threshold", "i", i)
	}
	Close()
	if fi, err := os.Stat(path); err != nil || fi.Size() == 0 {
		t.Fatalf("current log missing or empty: %v", err)
	}
	if fi, err := os.Stat(path + ".1"); err != nil || fi.Size() == 0 {
		t.Fatalf("first rotation missing: %v", err)
	}
	// Keep=2 means at most .1 and .2 survive; .3 must not exist.
	if _, err := os.Stat(path + ".3"); err == nil {
		t.Errorf("rotation went past Keep")
	}
}

func TestRedact(t *testing.T) {
	cases := []struct{ in, wantNot string }{
		{"https://api.example.com/v1?token=abc123secret&x=1", "abc123secret"},
		{"Authorization: Bearer sk-live-abcdefghijkl", "sk-live-abcdefghijkl"},
		{"key is sk-proj-1234567890abcdef", "sk-proj-1234567890abcdef"},
	}
	for _, c := range cases {
		got := Redact(c.in)
		if strings.Contains(got, c.wantNot) {
			t.Errorf("Redact(%q) = %q, still contains %q", c.in, got, c.wantNot)
		}
	}
	// Non-secret text is untouched.
	if got := Redact("plain message about git"); got != "plain message about git" {
		t.Errorf("Redact mangled plain text: %q", got)
	}
}

func TestSecret(t *testing.T) {
	if got := Secret(""); got != "" {
		t.Errorf("Secret(empty) = %q, want empty", got)
	}
	if got := Secret("short"); got != "••••" {
		t.Errorf("Secret(short) = %q", got)
	}
	long := Secret("sk-1234567890abcdefghij")
	if strings.Contains(long, "1234567890") {
		t.Errorf("Secret leaked the middle: %q", long)
	}
	if !strings.Contains(long, "sk-1") {
		t.Errorf("Secret should keep a recognisable prefix: %q", long)
	}
}

func TestTextifyQuotesSpaces(t *testing.T) {
	if got := Textify("two words"); got != `"two words"` {
		t.Errorf("Textify = %q, want quoted", got)
	}
	if got := Textify("plain"); got != "plain" {
		t.Errorf("Textify = %q, want bare", got)
	}
	if got := Textify(nil); got != "-" {
		t.Errorf("Textify(nil) = %q", got)
	}
}

func TestJSONMode(t *testing.T) {
	path := initTemp(t, Config{Level: LevelInfo, JSON: true})
	Info("hello", "n", 2, "ok", true)
	got := readLog(t, path)
	line := strings.TrimSpace(got)
	if !strings.HasPrefix(line, `{"t":"`) {
		t.Fatalf("not JSON: %s", line)
	}
	if !strings.Contains(line, `"msg":"hello"`) || !strings.Contains(line, `"n":2`) {
		t.Errorf("fields missing: %s", line)
	}
}

func TestLoggingDisabledIsSafe(t *testing.T) {
	Close()
	e0, w0 := Counts()
	// Every entry point must be a no-op rather than a panic.
	Error("x")
	Info("y", "k", "v")
	Debug("z")
	e1, w1 := Counts()
	if e1 != e0 || w1 != w0 {
		t.Errorf("counts changed while disabled: %d/%d -> %d/%d", e0, w0, e1, w1)
	}
	if Path() != "" {
		t.Errorf("Path while disabled = %q", Path())
	}
}

func TestErrReturnsSameError(t *testing.T) {
	initTemp(t, Config{Level: LevelInfo})
	base := os.ErrNotExist
	if got := Err(base, "ctx"); got != base {
		t.Errorf("Err returned a different error")
	}
	if got := Err(nil, "ctx"); got != nil {
		t.Errorf("Err(nil) = %v, want nil", got)
	}
}
