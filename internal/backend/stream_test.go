package backend

import (
	"strings"
	"testing"
)

func TestTeeWriterSplitsOnCRAndLF(t *testing.T) {
	var got []string
	tw := newTeeWriter(func(line string) { got = append(got, line) })

	// A progress bar redraws with \r and finishes with \n: both must produce a
	// line the moment it is complete, not at the end of the command.
	_, _ = tw.Write([]byte("Downloading 10%\rDownloading"))
	_, _ = tw.Write([]byte(" 20%\rDownloading 30%\nInstalling...\n"))
	tw.flush()

	want := []string{"Downloading 10%", "Downloading 20%", "Downloading 30%", "Installing..."}
	if len(got) != len(want) {
		t.Fatalf("got %d lines %q, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
	if full := tw.String(); !strings.Contains(full, "Downloading 30%") || !strings.Contains(full, "Installing") {
		t.Errorf("captured output lost content: %q", full)
	}
}

func TestTeeWriterStripsANSI(t *testing.T) {
	var got []string
	tw := newTeeWriter(func(line string) { got = append(got, line) })
	_, _ = tw.Write([]byte("\x1b[32mok\x1b[0m  설치\n"))
	tw.flush()
	if len(got) != 1 || got[0] != "ok  설치" {
		t.Errorf("got %q", got)
	}
}

func TestTeeWriterFlushEmitsTail(t *testing.T) {
	var got []string
	tw := newTeeWriter(func(line string) { got = append(got, line) })
	// No trailing newline: without flush the last line would be lost.
	_, _ = tw.Write([]byte("last line"))
	if len(got) != 0 {
		t.Fatalf("line emitted too early: %q", got)
	}
	tw.flush()
	if len(got) != 1 || got[0] != "last line" {
		t.Errorf("flush lost the tail: %q", got)
	}
}

func TestStreamLinesReadsEverything(t *testing.T) {
	var got []string
	streamLines(strings.NewReader("a\nb\r\nc"), func(l string) { got = append(got, l) })
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestStreamLinesNilSinkDrains(t *testing.T) {
	// Must not panic and must not block.
	streamLines(strings.NewReader("x\ny\n"), nil)
}

func TestStripANSILeavesPlainTextAlone(t *testing.T) {
	if got := StripANSI("plain text"); got != "plain text" {
		t.Errorf("StripANSI = %q", got)
	}
}
