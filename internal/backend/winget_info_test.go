package backend

import (
	"strings"
	"testing"
)

// 这段是这台机器上 `winget show --id Git.Git --exact` 的真实输出（zh-CN Windows）：
// 标题是「已找到」、说明字段叫「描述」且跨多行缩进、许可证写作「许可证」。
const wingetShowGitZH = `已找到 Git [Git.Git]
版本: 2.56.1
发布者: The Git Development Community
发布服务器 URL: https://gitforwindows.org/
发布服务器支持 URL: https://github.com/git-for-windows/git/issues
绰号: git
描述:
  Git 是一个免费开源的分布式版本控制系统,旨在快速高效地处理从小型到超大型的各种项目。
  Git for Windows 的重点是提供一套轻量级的本地工具,将 Git SCM 的全部功能集引入 Windows。
主页: https://gitforwindows.org/
许可证: GPL-2.0
许可证 URL: https://github.com/git-for-windows/build-extra/blob/HEAD/LICENSE.txt
版权所有: Copyright (C) Free Software Foundation, Inc.
发行说明:
  2.56.1
`

func TestParseWingetShowRealChineseOutput(t *testing.T) {
	info := parseWingetShow(wingetShowGitZH)
	if info.Version != "2.56.1" {
		t.Errorf("版本 = %q", info.Version)
	}
	if !strings.HasPrefix(info.Desc, "Git 是一个免费开源") {
		t.Errorf("描述应取自多行 描述 字段，得到 %q", info.Desc)
	}
	if !strings.Contains(info.Desc, "Git SCM") {
		t.Errorf("多行描述应完整拼接，得到 %q", info.Desc)
	}
	if strings.Contains(info.Desc, "2.56.1") {
		t.Errorf("发行说明不应混入描述：%q", info.Desc)
	}
	if info.Homepage != "https://gitforwindows.org/" {
		t.Errorf("主页 = %q", info.Homepage)
	}
}

func TestParseWingetShowEnglish(t *testing.T) {
	out := `Found Git [Git.Git]
Version: 2.47.1
Publisher: The Git Project
Summary: Fast distributed version control.
Homepage: https://git-scm.com
`
	e := parseWingetShow(out)
	if e.Version != "2.47.1" || e.Homepage != "https://git-scm.com" {
		t.Errorf("英文输出解析失败: %+v", e)
	}
	if e.Desc != "Fast distributed version control." {
		t.Errorf("英文摘要应作为描述兜底，得到 %q", e.Desc)
	}
}

// 完整描述比一行摘要更有用：即使摘要先出现，描述也必须覆盖它。
func TestParseWingetShowPrefersDescription(t *testing.T) {
	out := `版本: 1.0
摘要: 一行摘要
描述: 这是完整的说明文字，比摘要长得多。
`
	if got := parseWingetShow(out).Desc; got != "这是完整的说明文字，比摘要长得多。" {
		t.Errorf("说明应覆盖摘要，得到 %q", got)
	}
}

// 值里带冒号（URL）时必须保留第一个冒号之后的全部内容。
func TestParseWingetShowKeepsColonInValue(t *testing.T) {
	if got := parseWingetShow("主页: https://example.com/a:b\n").Homepage; got != "https://example.com/a:b" {
		t.Errorf("Homepage = %q", got)
	}
}

// 空输出或无关输出不能 panic，也不能凭空造出内容。
func TestParseWingetShowEmpty(t *testing.T) {
	for _, in := range []string{"", "\n\n", "未找到与输入匹配的包"} {
		info := parseWingetShow(in)
		if info == nil || info.Desc != "" || info.Version != "" {
			t.Fatalf("输入 %q 应返回空信息，得到 %+v", in, info)
		}
	}
}

// 拉丁文的多行值要用空格而非直接粘连，中文则不加空格。
func TestJoinWingetLines(t *testing.T) {
	if got := joinWingetLines([]string{"Git is a", "version control system."}); got != "Git is a version control system." {
		t.Errorf("拉丁文拼接 = %q", got)
	}
	if got := joinWingetLines([]string{"这是一句中文，", "下一行继续。"}); got != "这是一句中文，下一行继续。" {
		t.Errorf("中文拼接 = %q", got)
	}
}
