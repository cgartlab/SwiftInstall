// Package desktop opens SwiftInstall in its own window, with the same pages and
// the same handler that `sis web` serves to a browser.
//
// The window is a real one — title bar, taskbar, Alt-Tab, no address bar — and
// what it renders is the webview the operating system already ships: WebView2
// on Windows, WKWebView on macOS, WebKitGTK on Linux. No browser is bundled, so
// the window costs the binary a megabyte or two, not a hundred.
//
// It is optional. A build without the `gui` tag has no desktop dependency at
// all: Available reports false and the CLI keeps working, pointing at `sis web`.
// That keeps the terminal binary small and cross-compiling anywhere.
package desktop

import (
	"context"
	"errors"

	"github.com/cgartlab/SwiftInstall/internal/gui"
)

// ErrUnavailable is what Run returns in a build without the `gui` tag.
var ErrUnavailable = errors.New("此构建不含桌面窗口")

// Run shows the window and blocks until it is closed or ctx is cancelled.
func Run(ctx context.Context, opts gui.Options) error { return run(ctx, opts) }
