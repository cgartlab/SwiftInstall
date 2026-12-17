package cli

import (
	"io"
	"testing"
)

// 父命令收到未知子命令时必须报错，不能静默退出 0。
//
// 不给父命令 RunE 时，Cobra 遇到未知子命令会打印帮助并返回 flag.ErrHelp，
// 而 ErrHelp 被当成「正常退出」。于是 `sis preset sav work`（手滑）返回
// exit=0，脚本据此以为保存成功了。实测 6 个父命令里有 5 个是这样。
//
// 必须从**根命令**进入：直接对父命令调 Execute()，Cobra 的 Find 会先失败并
// 返回普通的 "unknown command" 错误（退出码 1），走不到父命令的 RunE。
func TestParentCommandsRejectUnknownSubcommand(t *testing.T) {
	parents := []string{"preset", "toollist", "mirror", "llm", "update"}
	for _, p := range parents {
		root := newRootCmd("test", "none", "unknown")
		root.SetArgs([]string{p, "这个子命令不存在"})
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		// main 的链路是 Execute -> humanizeError -> ExitCodeOf；这里照做，
		// 否则 update 那条（Cobra 自己抛的 unknown command）拿不到 ExitUsage。
		err := humanizeError(root.Execute())
		if err == nil {
			t.Errorf("sis %s 这个子命令不存在 → 没有报错（exit=0），脚本会以为成功了", p)
			continue
		}
		if code := ExitCodeOf(err); code != ExitUsage {
			t.Errorf("sis %s 这个子命令不存在 → 退出码 %d, want %d（ExitUsage）",
				p, code, ExitUsage)
		}
	}
}
