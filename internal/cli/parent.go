package cli

import "github.com/spf13/cobra"

// parentRun 给「只有子命令、自己不能执行」的父命令当 RunE。
//
// 不给父命令 RunE 时，Cobra 遇到未知子命令会打印帮助并返回 flag.ErrHelp，
// 而 ErrHelp 被当成「正常退出」——于是 `sis preset sav work` 这种手滑返回
// exit=0，脚本据此以为保存成功了。实测 6 个父命令里有 5 个是这样：
//
//	sis preset 不是子命令     exit=0
//	sis toollist 不是子命令   exit=0
//	sis mirror 不是子命令     exit=0
//	sis llm 不是子命令        exit=0
//	sis completion 不是shell  exit=0   ← 仍开着，见下
//
// 根命令没有这个问题，因为它有 RunE 且 humanizeError 会把 Cobra 的
// 「unknown command」转成 ExitUsage。
//
// completion 是 Cobra 自动生成的命令，没有 RunE，所以仍然 exit=0。改它要
// 关掉默认实现再自己写一套 bash/zsh/fish/powershell 生成器——为了一个退出码
// 去动四个能正常工作的生成器不值得，留着。
func parentRun(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usageErrorf("没有这个命令：%s（用 %s --help 查看可用子命令）",
			args[0], cmd.CommandPath())
	}
	return cmd.Help()
}
