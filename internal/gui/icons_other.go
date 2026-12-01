//go:build !windows

package gui

import "os"

// 非 Windows 平台没有「从已装程序提取图标」这条路：
// 首版桌面窗口只面向 Windows，其它平台仍走图标库。
func installedIconPaths(id string) []string { return nil }

func installedIconFile(dir, id string) string { return "" }

func extractIconPNG(path string) ([]byte, error) { return nil, os.ErrNotExist }
