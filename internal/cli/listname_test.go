package cli

import (
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// 列表里的名字：清单自己写的 > 内置中文表 > 包 ID。
// 以前直接打 ID，商店包显示成 9pktq5699m62，用户认不出那是 iCloud。
func TestListNamePrecedence(t *testing.T) {
	cases := []struct {
		name string
		pkg  manifest.Package
		want string
	}{
		{"清单里的 name 优先", manifest.Package{ID: "Gyan.FFmpeg", Name: "我的转码器"}, "我的转码器"},
		{"没有 name 时用内置表", manifest.Package{ID: "Gyan.FFmpeg"}, "FFmpeg"},
		{"内置表没有时从 ID 推导", manifest.Package{ID: "No.Such.Package.Zzz"}, "Zzz"},
		{"空白 name 当作没有", manifest.Package{ID: "Gyan.FFmpeg", Name: "   "}, "FFmpeg"},
	}
	for _, tc := range cases {
		if got := displayName(tc.pkg); got != tc.want {
			t.Errorf("%s: displayName(%+v) = %q, want %q", tc.name, tc.pkg, got, tc.want)
		}
	}
}
