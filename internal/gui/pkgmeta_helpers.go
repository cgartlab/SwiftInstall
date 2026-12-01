package gui

import (
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/cgartlab/SwiftInstall/internal/pkgmeta"
)

// displayName 决定一行显示什么名字。
//
// 优先级：清单里用户自己写的 name > 内置中文表 > 从 ID 推导。
// 绝不把 Git.Git 这种东西直接摆在正文位置上——那对不熟悉包管理器的人没有意义。
func displayName(p manifest.Package) string {
	if s := strings.TrimSpace(p.Name); s != "" {
		return s
	}
	return pkgmeta.Display(p.ID)
}

// purposeOf 返回一句话中文用途；没有就返回空串，界面据此不渲染那一行。
func purposeOf(p manifest.Package) string {
	if s := strings.TrimSpace(p.Purpose); s != "" {
		return s
	}
	return pkgmeta.Purpose(p.ID)
}

// pkgViews 把清单转成界面用的视图。
//
// 两个入口（当前清单、加载预设）都必须走这里：以前它们各写一遍转换，
// 加了 name/purpose 之后只改一处，另一个入口就会继续把 Git.Git 摆给用户看。
func pkgViews(m *manifest.Manifest) []pkgView {
	if m == nil {
		return []pkgView{}
	}
	out := make([]pkgView, 0, len(m.Packages))
	for _, p := range m.Packages {
		out = append(out, pkgView{
			ID:       p.ID,
			Name:     displayName(p),
			Purpose:  purposeOf(p),
			Category: p.Category,
			Kind:     p.Kind,
			Optional: p.Optional,
		})
	}
	return out
}
