package cli

import (
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

func TestTokenExitStatus(t *testing.T) {
	ok := func(n int) []toollist.WingetIssue {
		out := make([]toollist.WingetIssue, n)
		for i := range out {
			out[i] = toollist.WingetIssue{Status: "rate-limited"}
		}
		return out
	}
	missing := []toollist.WingetIssue{{Status: "missing"}}
	invalid := []toollist.WingetIssue{{Status: "invalid"}}

	cases := []struct {
		name     string
		brew     []toollist.TokenIssue
		wing     []toollist.WingetIssue
		wantCode int
		wantMiss int
	}{
		{"全通过", nil, nil, 0, 0},
		{"只有限流", nil, ok(3), 2, 0},
		{"有缺失", nil, missing, 1, 1},
		{"非法 id 算内容问题", nil, invalid, 1, 1},
		{"brew 问题也算内容问题", []toollist.TokenIssue{{Status: "disabled"}}, nil, 1, 1},
		{"缺失优先于未完成", nil, append(append([]toollist.WingetIssue{}, missing...), ok(2)...), 1, 1},
	}
	for _, c := range cases {
		code, miss, _ := tokenExitStatus(c.brew, c.wing)
		if code != c.wantCode || miss != c.wantMiss {
			t.Errorf("%s: code=%d miss=%d, want %d/%d", c.name, code, miss, c.wantCode, c.wantMiss)
		}
	}
}
