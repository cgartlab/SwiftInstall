package backend

import (
	"io"
	"regexp"
	"strings"
	"sync"
)

// LineSink receives one line of a running command's output, already cleaned of
// control sequences and trimmed. It is how "it has been stuck for four minutes"
// becomes "downloading 47%".
//
// It is called from the goroutine reading the process output, so an
// implementation must not assume it is the only caller.
type LineSink func(line string)

// ansiEscape matches the colour/cursor sequences that programmes emit when they
// think they are talking to a terminal. They must not reach a log file or be
// counted as content.
var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// StripANSI removes terminal control sequences from a line of output.
func StripANSI(s string) string {
	if !strings.ContainsRune(s, 0x1b) {
		return s
	}
	return ansiEscape.ReplaceAllString(s, "")
}

// streamLines reads r, calling sink for every line as it arrives. Lines are
// split on both \n and \r: progress bars redraw with carriage returns, and
// buffering until a newline would hide them until the command finished — which
// is the situation this exists to fix.
//
// It returns when r is exhausted. Read errors end the stream quietly: the
// command's exit status is the authority on whether it worked, and a broken pipe
// while logging must not turn a success into a failure.
func streamLines(r io.Reader, sink LineSink) {
	if sink == nil {
		_, _ = io.Copy(io.Discard, r)
		return
	}
	br := newLineReader(r)
	for {
		line, err := br.next()
		if line != "" {
			line = strings.TrimSpace(StripANSI(line))
			if line != "" {
				sink(line)
			}
		}
		if err != nil {
			return
		}
	}
}

// lineReader splits on \n and \r without copying the whole stream.
type lineReader struct {
	r   io.Reader
	buf []byte
	cur []byte
	eof bool
}

func newLineReader(r io.Reader) *lineReader {
	return &lineReader{r: r, buf: make([]byte, 4096)}
}

func (l *lineReader) next() (string, error) {
	for {
		// Consume what is already buffered.
		for len(l.cur) > 0 {
			if i := indexBreak(l.cur); i >= 0 {
				line := string(l.cur[:i])
				l.cur = l.cur[i+1:]
				return line, nil
			}
			break
		}
		if l.eof {
			line := string(l.cur)
			l.cur = nil
			if line == "" {
				return "", io.EOF
			}
			return line, nil
		}
		n, err := l.r.Read(l.buf)
		if n > 0 {
			l.cur = append(l.cur, l.buf[:n]...)
		}
		if err != nil {
			l.eof = true
			if err != io.EOF {
				// Keep what we have, then stop; the caller does not need to know.
				_ = err
			}
		}
	}
}

func indexBreak(b []byte) int {
	for i, c := range b {
		if c == '\n' || c == '\r' {
			return i
		}
	}
	return -1
}

// teeWriter writes to the capture buffer and streams complete lines to sink.
// Ordering inside the capture buffer is unchanged, so the Output a caller
// receives is exactly what the command wrote.
type teeWriter struct {
	mu   sync.Mutex
	buf  *strings.Builder
	sink LineSink
	pend []byte
}

func newTeeWriter(sink LineSink) *teeWriter {
	return &teeWriter{buf: &strings.Builder{}, sink: sink}
}

func (t *teeWriter) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf.Write(p)
	if t.sink != nil {
		t.pend = append(t.pend, p...)
		for {
			i := indexBreak(t.pend)
			if i < 0 {
				break
			}
			line := strings.TrimSpace(StripANSI(string(t.pend[:i])))
			t.pend = t.pend[i+1:]
			if line != "" {
				t.sink(line)
			}
		}
	}
	return len(p), nil
}

func (t *teeWriter) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.buf.String()
}

// flush emits a trailing partial line at the end of a command.
func (t *teeWriter) flush() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.sink == nil || len(t.pend) == 0 {
		t.pend = nil
		return
	}
	line := strings.TrimSpace(StripANSI(string(t.pend)))
	t.pend = nil
	if line != "" {
		t.sink(line)
	}
}
