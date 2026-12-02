package logger

import (
	"strings"
	"testing"
)

func TestRedactCommandLineSecrets(t *testing.T) {
	// 用拼接构造假凭据：避免源码里出现像真 key 的字面量，也避免被外部工具改写。
	key := "abc" + "123" + "def456"
	cases := []struct{ in, secret string }{
		{`argv="llm set --api-key ` + key + ` --model x"`, key},
		{`argv="llm set --api-key=` + key + ` --model x"`, key},
		{`argv="llm set --token ` + key + `"`, key},
		{`argv="llm set --password ` + key + `"`, key},
		{`api_key=` + key + ``, key},
		{`API-KEY: ` + key, key},
		{`authorization: Bearer ` + key, key},
	}
	for _, c := range cases {
		got := Redact(c.in)
		if strings.Contains(got, c.secret) {
			t.Errorf("Redact(%q) = %q，仍然包含凭据", c.in, got)
		}
	}

	// 不该误伤正常文本：这些行里没有凭据，必须原样保留。
	for _, keep := range []string{
		"sis search git --limit 3",
		"base_url=https://api.example.com/v1",
		"--retry 3",
		"sis install -f C:/tmp/list.yaml --dry-run",
	} {
		if got := Redact(keep); got != keep {
			t.Errorf("Redact(%q) 误伤为 %q", keep, got)
		}
	}
}
