package gui

import (
	"strings"
	"testing"
)

// 提示词的两条纪律，钉住它们：
//  1. 只有 formula / cask 才能说是 Homebrew 的（Windows 上后端是 winget，
//     以前会拼出「（Homebrew app）」，模型于是回答「这是 Homebrew 软件包」）
//  2. 必须明说「不确定就说不知道」，否则模型会编一个听起来很真的介绍
func TestAIPromptDoesNotClaimHomebrewForApps(t *testing.T) {
	p := aiPrompt("No.Such.Package.Xyz", "app")
	if strings.Contains(p, "Homebrew") {
		t.Errorf("kind=app 时不该提 Homebrew：%s", p)
	}
	if strings.Contains(p, "Homebrew") {
		t.Errorf("kind 为空时也不该提 Homebrew：%s", aiPrompt("x", ""))
	}
}

func TestAIPromptMentionsHomebrewForBrewKinds(t *testing.T) {
	for _, kind := range []string{"formula", "cask"} {
		p := aiPrompt("git", kind)
		if !strings.Contains(p, "Homebrew") {
			t.Errorf("kind=%s 时应说明来自 Homebrew：%s", kind, p)
		}
	}
}

func TestAIPromptTellsModelToAdmitIgnorance(t *testing.T) {
	if p := aiPrompt("x", "app"); !strings.Contains(p, "暂无资料") {
		t.Errorf("提示词没有给模型「不知道就说不知道」的出口：%s", p)
	}
}
