package manifest

import (
	"strings"
	"testing"
)

// 同一个 id 出现两次时，Dedupe 只留第一条。两条 source 不同的话，被丢掉的
// 是另一个意图，不是重复输入——必须警告，不能静默丢掉。
func TestParseWarnsOnDuplicateIDWithDifferentSource(t *testing.T) {
	const src = `packages:
  - id: ripgrep
    source: winget
  - id: ripgrep
    source: npm
`
	m, err := parseYAML([]byte(src))
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	found := false
	for _, w := range m.Warnings {
		if strings.Contains(w, "source 不同") && strings.Contains(w, "ripgrep") {
			found = true
		}
	}
	if !found {
		t.Errorf("没有对「同 id 不同 source」给出警告，实际 warnings=%v", m.Warnings)
	}
}

// 完全重复（同 id 同 source）也要说一声，但措辞不同。
func TestParseWarnsOnExactDuplicate(t *testing.T) {
	const src = `packages:
  - id: git
  - id: git
`
	m, err := parseYAML([]byte(src))
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	found := false
	for _, w := range m.Warnings {
		if strings.Contains(w, "重复") && strings.Contains(w, "git") {
			found = true
		}
	}
	if !found {
		t.Errorf("没有对完全重复的条目给出警告，实际 warnings=%v", m.Warnings)
	}
}

// 没有重复时不能凭空冒警告——否则警告会变成噪音，用户学会忽略它。
func TestParseNoDuplicateWarningWhenClean(t *testing.T) {
	const src = `packages:
  - id: git
  - id: ripgrep
`
	m, err := parseYAML([]byte(src))
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	for _, w := range m.Warnings {
		if strings.Contains(w, "重复") || strings.Contains(w, "source 不同") {
			t.Errorf("干净的清单不该出现重复警告：%q", w)
		}
	}
}
