package cli

import "testing"

// cobra 的「老鼠陷阱」对我们是致命的：双击快捷方式本来是唯一入口，
// 一旦被它拦下就是"窗口闪一下就没了"。这个判定决定要不要关掉它。
func TestLaunchedForDesktop(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{[]string{"app"}, true},
		{[]string{"gui"}, true},
		{[]string{"--verbose", "app"}, true},
		{[]string{"--format", "json", "app"}, true},
		{[]string{"-f", "清单.yaml", "app"}, true},
		{[]string{"install"}, false},
		{[]string{"web", "--no-open"}, false},
		{[]string{}, false},
		{[]string{"--help"}, false},
	}
	for _, c := range cases {
		if got := launchedForDesktop(c.args); got != c.want {
			t.Errorf("launchedForDesktop(%v) = %v，期望 %v", c.args, got, c.want)
		}
	}
}
