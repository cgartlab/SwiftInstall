package gui

import (
	"fmt"
	"io/fs"
	"net/http"

	"github.com/cgartlab/SwiftInstall/internal/backend"
)

// NewHandler builds the whole GUI as one http.Handler: the pages, the JSON API
// and the SSE install stream, over the same manifest, backend and engine the
// CLI uses.
//
// One handler, several surfaces. `sis web` serves it from a loopback port and
// opens the browser; the desktop window (internal/desktop) hands the very same
// handler to the webview, so the two can never drift apart in routes, payloads
// or behaviour. Testing takes it directly (see routes_test.go).
func NewHandler(opts Options) (http.Handler, error) {
	srv := &server{
		opts:         opts,
		extra:        backend.ExtraBackends(),
		baseManifest: opts.Manifest,
		baseSource:   opts.Source,
	}
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		return nil, fmt.Errorf("挂载界面资源失败: %w", err)
	}
	// 守卫包在最外层，两种形态（浏览器 / 桌面窗口）走同一份判断，
	// 不会出现「窗口里被保护、浏览器里没有」这种半套安全。
	return srv.guard(srv.routes(sub)), nil
}
