package cli

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// cobra 的报错是英文，而且经常把 Go 内部错误直接抛出来：
//
//	unknown command "不存在的命令" for "sis"
//	unknown flag: --不存在的参数
//	invalid argument "abc" for "--retry" flag: strconv.ParseInt: parsing "abc": invalid syntax
//	requires at least 1 arg(s), only received 0
//
// 这个产品面向不熟悉命令行的人，英文报错等于"出错了但你不知道为什么"。
// 这里把它们翻成人话，并且每条都告诉用户下一步该敲什么。
var (
	reUnknownCommand = regexp.MustCompile(`^unknown command "([^"]*)" for "([^"]*)"`)
	reUnknownFlag    = regexp.MustCompile(`^unknown (?:shorthand )?flag: (.+)$`)
	reInvalidArg     = regexp.MustCompile(`^invalid argument "([^"]*)" for "([^"]*)" flag: (.+)$`)
	reNeedsArgs      = regexp.MustCompile(`^requires at least (\d+) arg\(s\), only received (\d+)$`)
	reAcceptsArgs    = regexp.MustCompile(`^accepts (?:at most )?(\d+) arg\(s\), received (\d+)$`)
)

// humanizeError 把 cobra / Go 的英文报错翻成中文。
//
// 翻不了的原样返回——宁可显示英文，也不要塞一句糊弄人的话。
func humanizeError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()

	// 这一整段认出来的都是「命令写错了」这一类问题：未知命令、未知参数、
	// 参数个数不对。它们统一带 ExitUsage，脚本据此就知道「别重试，改命令」。
	if m := reUnknownCommand.FindStringSubmatch(msg); m != nil {
		cmd, parent := m[1], m[2]
		return usageErrorf("没有这个命令或参数：%s\n\n用 %s --help 查看可用命令", cmd, parent)
	}
	if m := reUnknownFlag.FindStringSubmatch(msg); m != nil {
		return usageErrorf("没有这个参数：%s\n\n用 sis --help 查看可用参数", strings.TrimSpace(m[1]))
	}
	if m := reInvalidArg.FindStringSubmatch(msg); m != nil {
		value, flag := m[1], m[2]
		return usageErrorf("%s 的值 %q 不合法\n\n用 sis --help 查看这个参数接受什么", flag, value)
	}
	if m := reNeedsArgs.FindStringSubmatch(msg); m != nil {
		return usageErrorf("需要至少 %s 个参数，但只给了 %s 个\n\n用 sis --help 查看用法", m[1], m[2])
	}
	if m := reAcceptsArgs.FindStringSubmatch(msg); m != nil {
		// 这条正则同时匹配「给了太多」和「给得太少」（ExactArgs 两个方向都用
		// 同一句 accepts N arg(s), received M）。以前不分方向一律说「参数太多」，
		// 于是 `sis preset show`（少给参数）会被告知「参数太多，给了 0 个」。
		want, _ := strconv.Atoi(m[1])
		got, _ := strconv.Atoi(m[2])
		if got < want {
			return usageErrorf("缺少参数：这个命令需要 %s 个，只给了 %s 个\n\n用 sis --help 查看用法", m[1], m[2])
		}
		return usageErrorf("参数太多：这个命令最多接受 %s 个，给了 %s 个", m[1], m[2])
	}
	if strings.HasPrefix(msg, "flag needs an argument") {
		return usageErrorf("%s\n\n用 sis --help 查看用法", msg)
	}
	return err
}

// flagError 让参数解析错误也走同一套翻译。
func flagError(_ *cobra.Command, err error) error { return humanizeError(err) }
