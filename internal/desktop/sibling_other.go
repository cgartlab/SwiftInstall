//go:build !windows

package desktop

// LaunchSibling has nothing to launch on platforms where a single binary carries
// the window: the `gui` build is the same file, and the plain build has no
// separate desktop artifact next to it.
func LaunchSibling(args []string) (bool, error) {
	return false, nil
}
