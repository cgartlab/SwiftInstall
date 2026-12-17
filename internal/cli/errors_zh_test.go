package cli

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// 参数个数不对时，文案要分清「给少了」还是「给多了」。
//
// Cobra 的 ExactArgs 两个方向都用同一句 `accepts N arg(s), received M`，
// 以前不分方向一律翻成「参数太多」。于是 `sis preset show`（少给参数）会被告知
// 「参数太多：这个命令最多接受 1 个，给了 0 个」——反的。
func TestArgCountMessageDirection(t *testing.T) {
	cases := []struct {
		msg  string
		want string
	}{
		{"accepts 1 arg(s), received 0", "缺少参数"},
		{"accepts 1 arg(s), received 3", "参数太多"},
		{"accepts at most 2 arg(s), received 0", "缺少参数"},
		{"accepts at most 2 arg(s), received 5", "参数太多"},
	}
	for _, c := range cases {
		got := humanizeError(fmt.Errorf("%s", c.msg)).Error()
		if !strings.Contains(got, c.want) {
			t.Errorf("humanizeError(%q) = %q, want 含 %q", c.msg, got, c.want)
		}
	}
}

// 端口超出范围是参数写错，不是运行时失败。
//
// 以前直接交给 net.Listen，拿到英文的 "listen tcp: address 99999: invalid port"，
// 按 ExitFailed(1) 结束。脚本据此会以为「重试一下可能就好了」，其实该改命令。
func TestWebRejectsOutOfRangePort(t *testing.T) {
	for _, v := range []string{"99999", "-1", "65536"} {
		root := newRootCmd("test", "none", "unknown")
		root.SetArgs([]string{"web", "--port", v, "--no-open"})
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		err := humanizeError(root.Execute())
		if err == nil {
			t.Fatalf("--port %s 应当被拒绝", v)
		}
		if code := ExitCodeOf(err); code != ExitUsage {
			t.Errorf("--port %s → 退出码 %d, want %d（ExitUsage）", v, code, ExitUsage)
		}
	}
}
