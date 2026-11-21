package toollist

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Lint 检查的是"内容质量"，不是结构合法性（那是 Validate 的职责）。
// 目标：拦住"格式全对但等于没说"的迁移指导。
type LintIssue struct {
	Catalog string `json:"catalog"`
	Where   string `json:"where"`
	Level   string `json:"level"` // error | warn
	Msg     string `json:"msg"`
}

const (
	// 低于这个字数基本不可能说清"什么能过去、什么过不去"。
	minFidelityRunes = 90
	// 达到这个字数才算达标，介于两者之间给警告。
	goodFidelityRunes = 120
)

var vaguePhrases = []string{
	"基本兼容", "可能不完全", "需核对", "需要核对", "视情况",
	"大致可用", "基本可用", "差不多", "一般够用", "应该可以",
}

// normalizeForVagueCheck 去掉空白与零宽字符，避免"基本 兼容"这类写法绕过词表。
func normalizeForVagueCheck(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\n', '\r', '\u00a0', '\u200b', '\u200c', '\u200d', '\ufeff':
			return -1
		}
		return r
	}, s)
}

// Lint 对一份清单做内容质量检查；catalogID 用于输出定位。
func Lint(catalogID string, c *Catalog) []LintIssue {
	if c == nil {
		return nil
	}
	var out []LintIssue
	add := func(where, level, msg string) {
		out = append(out, LintIssue{Catalog: catalogID, Where: where, Level: level, Msg: msg})
	}

	for i := range c.Equivalences {
		eq := &c.Equivalences[i]
		if eq.Playbook == nil {
			continue
		}
		where := fmt.Sprintf("equivalences[%d] %s → %s", i, strings.Join(eq.From, "/"), eq.To.Name)
		body := strings.TrimSpace(eq.Playbook.DataFidelity)
		n := utf8.RuneCountInString(body)

		switch {
		case n < minFidelityRunes:
			add(where, "error", fmt.Sprintf("data_fidelity 只有 %d 字，低于底线 %d：必须写清格式与丢失项", n, minFidelityRunes))
		case n < goodFidelityRunes:
			add(where, "warn", fmt.Sprintf("data_fidelity 只有 %d 字，建议补到 %d 字以上", n, goodFidelityRunes))
		}

		// 空话检查套用到所有用户会读的文字，不只是 data_fidelity。
		for _, field := range []struct{ name, text string }{
			{"data_fidelity", body},
			{"summary", eq.Playbook.Summary},
		} {
			normalized := normalizeForVagueCheck(field.text)
			for _, p := range vaguePhrases {
				if strings.Contains(normalized, p) {
					add(where, "error", fmt.Sprintf("%s 含空话「%s」：换成具体的核对对象或直接说明会丢什么", field.name, p))
				}
			}
		}
		for j, st := range eq.Playbook.Steps {
			normalized := normalizeForVagueCheck(st.Detail)
			for _, p := range vaguePhrases {
				if strings.Contains(normalized, p) {
					add(fmt.Sprintf("%s.steps[%d]", where, j), "error",
						fmt.Sprintf("步骤说明含空话「%s」：写成可照做的动作", p))
				}
			}
			// 站点根目录不报警：本项目的来源标准允许"官方首页"（见 docs/I18N 之外的编辑规范），
			// 实测 82 条合法来源都是官网首页，报警会淹没有效信息。
		}
	}
	return out
}
