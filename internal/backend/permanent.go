package backend

import (
	"errors"
	"strings"
)

// permanentNeedles 是「再试一百次也一样」的输出片段。
//
// 这些失败不是网络抖动、也不是文件被占用，而是「这个东西在源里根本不存在」
// 或者「必须换一种调用方式」。引擎据此跳过重试——否则用户要对着「重试中…」
// 白等 RetryCount × RetryDelay 秒，最后看到的还是同一句话。
var permanentNeedles = []string{
	// winget：源里没有匹配的包
	"no package found matching",
	"no installed package found",
	// winget：同一个包装了多个版本，必须指定 --version 或 --all-versions
	"multiple versions",
	// brew：formula / cask 不存在
	"no available formula",
	"no formulae found",
	"no formula with",
	"no cask with this name",
	"no available cask",
}

// IsPermanent 判断错误是不是「重试也不会改变」的那一类。
//
// 与 IsUnavailable（这台机器没有包管理器）、IsRebootRequired（重启后才能继续）
// 同属「重试没意义」，但原因不同：这里是「目标不存在」或「调用方式不对」。
//
// 判定优先看退出码再看文本：winget 的 0x8A150014 这类码是 locale 无关的，
// 而中文 Windows 上 stderr 是中文（「找不到与输入条件匹配的包」），
// 只靠英文片段会漏掉整台中文系统。
func IsPermanent(err error) bool {
	if err == nil {
		return false
	}

	var wingetErr *wingetExitError
	if errors.As(err, &wingetErr) && wingetEmptyResultCodes[wingetErr.ExitCode] {
		return true
	}

	var brewErr *brewExitError
	text := err.Error()
	if errors.As(err, &brewErr) {
		text = brewErr.Stderr + " " + text
	}
	text = strings.ToLower(text)
	for _, needle := range permanentNeedles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}
