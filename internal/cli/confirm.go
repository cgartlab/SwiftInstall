package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// consent is what a question produced. The three cases must stay distinct:
// "the user said no" is a successful, intentional stop, while "nobody could be
// asked" is a refusal to act and must not look like success.
type consent int

const (
	consentYes consent = iota
	consentNo
	consentUnavailable
)

// stdin is read once for the whole process: a second prompt must not discard
// what the first reader buffered.
var stdin = bufio.NewReader(os.Stdin)

// canAsk reports whether there is a terminal to put a question to. It is only a
// cheap pre-check: what finally decides is whether a line can actually be read
// (see readConsent).
func canAsk() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// askYes asks a yes/no question with yes as the default (Enter accepts).
func askYes(question string) consent {
	fmt.Fprintf(os.Stderr, "%s [Y/n] ", question)
	return readConsent(func(answer string) bool {
		switch strings.ToLower(answer) {
		case "", "y", "yes", "是", "好", "确认":
			return true
		}
		return false
	})
}

// askNo asks a yes/no question with no as the default (a stray Enter cancels).
//
// 凡是「做了就回不去」的动作都用这个，而不是 askYes：弹一句 [Y/n] 然后手一抖
// 按回车就删掉，和没有确认没区别。
func askNo(question string) consent {
	fmt.Fprintf(os.Stderr, "%s [y/N] ", question)
	return readConsent(func(answer string) bool {
		switch strings.ToLower(answer) {
		case "y", "yes", "是", "好", "确认":
			return true
		}
		return false
	})
}

// askWord asks the user to type a word. Used where a stray Enter must not be
// enough — anything that cannot be undone.
func askWord(question, word string) consent {
	fmt.Fprint(os.Stderr, question)
	return readConsent(func(answer string) bool { return answer == word })
}

// emptyAnswerConsent 决定「用户只按了回车」算哪种回答。
//
// terminal=false 表示 stdin 不是终端（管道、CI、快捷方式），此时没有人能回答；
// terminal=true 就按提示里的默认值走：askYes 的空串在 accept 里返回 true（[Y/n] → 同意），
// askWord 的空串返回 false（必须打字才算同意 → 取消）。
func emptyAnswerConsent(accept func(string) bool, terminal bool) consent {
	if !terminal {
		return consentUnavailable
	}
	if accept("") {
		return consentYes
	}
	return consentNo
}
func readConsent(accept func(string) bool) consent {
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		// End of input: there is no one to answer, which is not a "no".
		fmt.Fprintln(os.Stderr)
		return consentUnavailable
	}
	answer := strings.TrimSpace(strings.TrimRight(line, "\r\n"))
	if answer == "" {
		// 空行有两种完全不同的含义，必须分开处理：
		//  - 在终端里：用户按了回车 → 按提示里的默认值回答（install 的 [Y/n] 即同意）；
		//  - 在管道里：没有人能回答 → 不能当成任何一方的意愿。
		// 以前一律当成「没人回答」，导致人在终端按回车也被判成非交互，
		// 报出「非交互环境需要 --yes」这种自相矛盾的话。
		return emptyAnswerConsent(accept, canAsk())
	}
	if accept(answer) {
		return consentYes
	}
	return consentNo
}
