package toollist

import (
	"strings"
	"testing"
)

func lintCatalog(fidelity string) *Catalog {
	return &Catalog{
		ID: "t",
		Equivalences: []Equivalence{{
			From: []string{"Old"},
			To:   To{Name: "New", License: "oss"},
			Playbook: &Playbook{
				Summary:      "s",
				DataFidelity: fidelity,
				VerifiedAt:   "2026-11-21",
			},
		}},
	}
}

func TestLintFidelityTooShort(t *testing.T) {
	issues := Lint("t", lintCatalog("导出后格式一致。"))
	if len(issues) == 0 || issues[0].Level != "error" {
		t.Fatalf("过短的 data_fidelity 应报 error，got %+v", issues)
	}
}

func TestLintVaguePhrase(t *testing.T) {
	long := "这是一段足够长的说明，用来占位以通过长度检查。" + strings.Repeat("格式细节。", 12)
	issues := Lint("t", lintCatalog(long+"基本兼容，需核对。"))
	found := false
	for _, is := range issues {
		if is.Level == "error" && strings.Contains(is.Msg, "空话") {
			found = true
		}
	}
	if !found {
		t.Fatalf("含空话应报 error，got %+v", issues)
	}
}

func TestLintCleanPlaybook(t *testing.T) {
	long := strings.Repeat("这是具体的迁移说明，写明了格式与丢失项。", 8)
	if issues := Lint("t", lintCatalog(long)); len(issues) != 0 {
		t.Fatalf("达标的内容不应有问题，got %+v", issues)
	}
}

// 空白与零宽字符不能绕过空话词表（"基本 兼容"、"需 核 对"）。
func TestLintVaguePhraseWithSpaces(t *testing.T) {
	long := strings.Repeat("这是具体的迁移说明，写明了格式与丢失项。", 8)
	for _, body := range []string{
		long + "基本 兼容。",
		long + "需 核 对。",
		long + "视\u200b情\u200b况。",
	} {
		issues := Lint("t", lintCatalog(body))
		found := false
		for _, is := range issues {
			if is.Level == "error" && strings.Contains(is.Msg, "空话") {
				found = true
			}
		}
		if !found {
			t.Errorf("%q 应命中空话检查，got %+v", body[len(body)-12:], issues)
		}
	}
}

func TestNormalizeForVagueCheck(t *testing.T) {
	if got := normalizeForVagueCheck("基 本\u200b兼 容"); got != "基本兼容" {
		t.Fatalf("normalize = %q, want 基本兼容", got)
	}
}
