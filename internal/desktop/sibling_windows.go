//go:build windows

package desktop

import (
	"github.com/cgartlab/SwiftInstall/internal/execx"
	"os"
	"path/filepath"
)

// siblingName is the desktop-enabled build an installation puts next to the
// console binary.
const siblingName = "sis-desktop.exe"

// LaunchSibling runs the desktop build that sits next to this executable,
// forwarding the original command line.
//
// The console build cannot open a window itself, but an installation that ships
// both binaries should not send the user hunting: someone who installed SwiftInstall
// and types `sis app` wants a window, not an explanation about build tags.
//
// It reports false when there is no such file, so the caller can explain instead.
func LaunchSibling(args []string) (bool, error) {
	exe, err := os.Executable()
	if err != nil {
		return false, nil
	}
	cand := filepath.Join(filepath.Dir(exe), siblingName)
	if fi, statErr := os.Stat(cand); statErr != nil || fi.IsDir() {
		return false, nil
	}
	cmd := execx.CommandBackground(cand, args...)
	if wd, err := os.Getwd(); err == nil {
		cmd.Dir = wd
	}
	if err := cmd.Start(); err != nil {
		return true, err
	}
	// Reap the child so it does not linger as a zombie when invoked from a
	// long-lived shell; the parent does not wait for the window to close.
	go func() { _ = cmd.Wait() }()
	return true, nil
}
