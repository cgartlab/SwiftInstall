package mirror

import (
	"strings"
	"testing"
)

// mirror.env 是 `sis mirror apply` 写出来的 shell 片段。sis 自己 spawn brew 时
// 要能读它——从 Finder / 桌面图标启动时 shell rc 不会被 source。
func TestParseEnvFile(t *testing.T) {
	src := strings.Join([]string{
		"# Managed by `sis mirror apply`. Do not edit; use `sis mirror restore`.",
		`export HOMEBREW_API_DOMAIN="https://mirrors.ustc.edu.cn/homebrew-bottles/api"`,
		`export HOMEBREW_BOTTLE_DOMAIN="https://mirrors.ustc.edu.cn/homebrew-bottles"`,
		`export SIS_GH_PROXY='https://ghfast.top/'`,
		"",
		"   ",
		"junk line without equals",
		"export ",
		`export EMPTY=""`,
		"# trailing comment",
	}, "\r\n")

	got := parseEnvFile(src)
	want := []string{
		"HOMEBREW_API_DOMAIN=https://mirrors.ustc.edu.cn/homebrew-bottles/api",
		"HOMEBREW_BOTTLE_DOMAIN=https://mirrors.ustc.edu.cn/homebrew-bottles",
		"SIS_GH_PROXY=https://ghfast.top/",
		"EMPTY=",
	}
	if len(got) != len(want) {
		t.Fatalf("解析出 %d 条，want %d：%v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("第 %d 条 = %q，want %q", i, got[i], want[i])
		}
	}
}

func TestParseEnvFileEmpty(t *testing.T) {
	if got := parseEnvFile(""); len(got) != 0 {
		t.Errorf("空内容应当解析出 0 条，got %v", got)
	}
}
