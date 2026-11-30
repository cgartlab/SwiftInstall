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

// askWord asks the user to type a word. Used where a stray Enter must not be
// enough — anything that cannot be undone.
func askWord(question, word string) consent {
	fmt.Fprint(os.Stderr, question)
	return readConsent(func(answer string) bool { return answer == word })
}

func readConsent(accept func(string) bool) consent {
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		// End of input: there is no one to answer, which is not a "no".
		fmt.Fprintln(os.Stderr)
		return consentUnavailable
	}
	answer := strings.TrimRight(line, "\r\n")
	if strings.TrimSpace(answer) == "" && err == nil {
		// A bare Enter on a word prompt is not consent.
		return consentUnavailable
	}
	if accept(strings.TrimSpace(answer)) {
		return consentYes
	}
	return consentNo
}
