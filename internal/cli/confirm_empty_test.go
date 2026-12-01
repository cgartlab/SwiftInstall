package cli

import (
	"strings"
	"testing"
)

// 回车在终端里是「按默认值回答」，在管道里是「没有人回答」。
// 以前两者被混成一件事：人在终端按回车会被判成非交互并退出 1。
func TestEmptyAnswerConsent(t *testing.T) {
	yesDefault := func(a string) bool {
		switch strings.ToLower(a) {
		case "", "y", "yes":
			return true
		}
		return false
	}
	wordOnly := func(a string) bool { return a == "卸载" }

	cases := []struct {
		name     string
		accept   func(string) bool
		terminal bool
		want     consent
	}{
		{"终端+安装提示", yesDefault, true, consentYes},
		{"终端+输入词提示", wordOnly, true, consentNo},
		{"管道+安装提示", yesDefault, false, consentUnavailable},
		{"管道+输入词提示", wordOnly, false, consentUnavailable},
	}
	for _, c := range cases {
		if got := emptyAnswerConsent(c.accept, c.terminal); got != c.want {
			t.Errorf("%s：得到 %v，期望 %v", c.name, got, c.want)
		}
	}
}
