//go:build !gui

package desktop

import (
	"context"
	"fmt"

	"github.com/cgartlab/SwiftInstall/internal/gui"
)

// Available reports whether this build can open a window. Without the `gui`
// tag it cannot, and the CLI falls back to the browser.
func Available() bool { return false }

func run(_ context.Context, _ gui.Options) error {
	return fmt.Errorf("%w。用 `sis web` 在浏览器中打开，或使用带桌面窗口的发行版", ErrUnavailable)
}
