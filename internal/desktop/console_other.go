//go:build gui && !windows

package desktop

// hideOwnConsole is a Windows-only courtesy: elsewhere the window is started
// from a terminal that owns its own tty, and there is nothing to hide.
func hideOwnConsole() {}
