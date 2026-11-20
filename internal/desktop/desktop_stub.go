//go:build !desktop

package desktop

import (
	"errors"
	"net/http"
)

// Options mirrors the tagged build so callers compile without the desktop tag.
type Options struct {
	Title   string
	Version string
	Handler http.Handler
}

// ErrNotBuilt is returned when the binary was built without -tags desktop,production.
var ErrNotBuilt = errors.New("本二进制未内置原生窗口；请用 make app 构建（-tags desktop,production）")

// Run always fails in the non-desktop build.
func Run(Options) error { return ErrNotBuilt }
