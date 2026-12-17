package logger

import (
	"strings"
	"testing"
)

// 一条日志只能占一行。
//
// 这个文件的格式是「一行一条」（行尾固定写一个 \n），但消息和 key=value 的值
// 里都可能带换行——错误消息最容易，比如
// `非交互环境下卸载需要 --yes\n\n先用 --dry-run 查看计划…`。
// 以前原样写出去，日志里就出现没有时间戳的孤立行：`grep '^2026-'` / `awk`
// 之类的解析会把它们丢掉，`sis logs --bundle` 发给维护者的反馈包也一样。
// 实测过：4896 行的日志里有 63 行没有时间戳。
func TestLogEntriesStayOnOneLine(t *testing.T) {
	cases := []string{
		"单行消息",
		"带换行\n的消息",
		"带 Windows 换行\r\n的消息",
		"带孤立回车\r的消息",
		"多个换行\n\n\n连续",
	}
	for _, in := range cases {
		// msg 走 oneLine
		if got := oneLine(in); strings.ContainsAny(got, "\r\n") {
			t.Errorf("oneLine(%q) 仍含换行：%q", in, got)
		}
		// key=value 的值走 Textify
		if got := Textify(in); strings.ContainsAny(got, "\r\n") {
			t.Errorf("Textify(%q) 仍含换行：%q", in, got)
		}
	}

	// 不破坏原内容：换行变成字面的 \n，其余不变。
	if got := oneLine("a\nb"); got != `a\nb` {
		t.Errorf("oneLine(\"a\\nb\") = %q, want `a\\nb`", got)
	}
}
