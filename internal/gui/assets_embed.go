//go:build !packedassets

package gui

import (
	"embed"
	"io/fs"
)

// The UI's files, straight from the tree: a development and test build reads
// them as they are, so editing a page and reloading shows the change without a
// build step. A release build opts into the packed form (assets_packed.go) and
// embeds the same files as one zip, a quarter of their size — for Windows and
// Linux, where the download is the bare binary.
//
//go:embed assets
var assetsTree embed.FS

// assetsFS is what both the pages and their handlers read through, whichever
// form this build embedded. Paths are rooted at "assets/".
var assetsFS fs.FS = assetsTree
