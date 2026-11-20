//go:build darwin && desktop

// Wails' darwin backend references UTType without declaring the
// UniformTypeIdentifiers framework, so the link would fail. This file only
// exists to add that framework.
package desktop

// #cgo LDFLAGS: -framework UniformTypeIdentifiers
import "C"
