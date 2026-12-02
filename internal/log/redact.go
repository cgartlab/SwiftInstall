package logger

import (
	"regexp"
	"strings"
)

// Secret renders a credential for the log: enough to tell two keys apart, never
// enough to use one. An empty value stays empty so "not configured" is visible.
func Secret(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	switch {
	case len(r) <= 8:
		// Too short to keep a prefix safely: show only that something is set.
		return "••••"
	case len(r) <= 16:
		return string(r[:2]) + "••••"
	default:
		return string(r[:4]) + "••••" + string(r[len(r)-2:])
	}
}

// A key in a URL's query string, or an Authorization header value: the two
// shapes that leak by accident when a request is logged wholesale.
var (
	reQueryKey = regexp.MustCompile(`(?i)([?&](?:api[-_]?key|key|token|access[-_]?token|secret)=)[^&\s]+`)
	reBearer   = regexp.MustCompile(`(?i)(bearer\s+)\S+`)
	reSkKey    = regexp.MustCompile(`\b(sk|pk|ak)-[A-Za-z0-9_\-]{8,}`)

	// 命令行参数里的凭据。`sis llm set --api-key xxx` 会被整条 argv 记进日志，
	// 而 xxx 不一定带 sk- 前缀（有的供应商给的是随机十六进制），所以必须按
	// **参数名**脱敏，不能只靠值的形状。
	reFlagSecret = regexp.MustCompile(`(?i)(--?(?:api[-_]?key|apikey|key|token|access[-_]?token|password|passwd|secret|auth|authorization)(?:=|\s+))("[^"]*"|'[^']*'|[^\s"']+)`)

	// key=value / key: value 形式（配置文件回显、错误信息里带出来的整行）。
	reKVSecret = regexp.MustCompile(`(?i)(\b(?:api[-_]?key|apikey|token|access[-_]?token|password|passwd|secret|authorization)\b\s*[=:]\s*)("[^"]*"|'[^']*'|[^\s,"']+)`)
)

// Redact scrubs credentials out of a line of text that came from somewhere that
// does not know it is being logged (an error message, a URL, a backend's output).
//
// It is a backstop, not a permission to log whatever you like: pass secrets
// through Secret, and keep URLs' credentials out of the record in the first
// place.
func Redact(s string) string {
	if s == "" {
		return s
	}
	s = reQueryKey.ReplaceAllString(s, "${1}••••")
	s = reBearer.ReplaceAllString(s, "${1}••••")
	s = reFlagSecret.ReplaceAllString(s, "${1}••••")
	s = reKVSecret.ReplaceAllString(s, "${1}••••")
	s = reSkKey.ReplaceAllStringFunc(s, func(m string) string { return Secret(m) })
	return s
}

// Stringer is implemented by values that must render differently in a log than
// they do on screen.
type Stringer interface{ LogString() string }

// Var logs v, honouring Stringer, and redacting anything textual on the way out.
func Var(v any) any {
	if s, ok := v.(Stringer); ok {
		return s.LogString()
	}
	switch t := v.(type) {
	case string:
		return Redact(t)
	case error:
		return Redact(t.Error())
	default:
		return v
	}
}

// JoinKV normalises an odd-length key/value list so the formatter never reads
// past the end: a trailing key gets an empty value.
func JoinKV(kv []any) []any {
	if len(kv)%2 == 0 {
		return kv
	}
	return append(kv, "")
}

// Truncate caps a long text field (backend output, SQL, a URL) so one line
// cannot swallow the file.
func Truncate(s string, max int) string {
	s = strings.TrimRight(s, "\r\n")
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
