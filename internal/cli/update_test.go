package cli

import (
	"runtime"
	"strings"
	"testing"
)

func TestUpdateDownloadConflictsWithFailIfOutdated(t *testing.T) {
	cmd := newRootCmd("0.4.0", "c", "d")
	cmd.SetArgs([]string{"update", "--download", "--fail-if-outdated"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("want a conflict error, got nil")
	}
	if !strings.Contains(err.Error(), "语义冲突") {
		t.Errorf("error = %v, want 语义冲突", err)
	}
}

func TestUpdateDirAndArchRequireDownload(t *testing.T) {
	for _, args := range [][]string{
		{"update", "--dir", "/tmp/x"},
		{"update", "--arch", "arm64"},
	} {
		cmd := newRootCmd("0.4.0", "c", "d")
		cmd.SetArgs(args)
		err := cmd.Execute()
		if err == nil {
			t.Errorf("%v: want error without --download, got nil", args)
			continue
		}
		if !strings.Contains(err.Error(), "--download") {
			t.Errorf("%v: error = %v, want a --download hint", args, err)
		}
	}
}

func TestUpdateDownloadRejectsInvalidArch(t *testing.T) {
	cmd := newRootCmd("0.4.0", "c", "d")
	cmd.SetArgs([]string{"update", "--download", "--arch", "riscv64"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("want invalid arch error, got nil")
	}
	if !strings.Contains(err.Error(), "arm64") || !strings.Contains(err.Error(), "amd64") {
		t.Errorf("error = %v, want the allowed architectures", err)
	}
}

// On a non-macOS host `sis update --download` must fail before any network
// access: dmgs are a macOS artifact.
func TestUpdateDownloadRejectsNonDarwin(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("macOS host: download is supported")
	}
	cmd := newRootCmd("0.4.0", "c", "d")
	cmd.SetArgs([]string{"update", "--download", "--arch", "arm64"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("want macOS-only error on non-darwin, got nil")
	}
	if !strings.Contains(err.Error(), "仅支持 macOS") {
		t.Errorf("error = %v, want 仅支持 macOS", err)
	}
}
