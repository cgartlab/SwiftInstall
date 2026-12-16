package pkgmeta

import "testing"

// 从 ID 推导名字时，末尾的版本号残段不能当名字。
// 实测 Microsoft.VCRedist.2015+.x64 曾显示成 "2015+"，面板标题完全认不出来。
func TestDeriveNameSkipsVersionLikeTail(t *testing.T) {
	cases := []struct{ id, want string }{
		{"Microsoft.VCRedist.2015+.x64", "VCRedist"},
		{"Microsoft.VCRedist.2015+.x86", "VCRedist"},
		{"Some.Package.999", "Package"},
		{"Git.Git", "Git"},
	}
	for _, tc := range cases {
		if got := DeriveName(tc.id); got != tc.want {
			t.Errorf("DeriveName(%q) = %q, want %q", tc.id, got, tc.want)
		}
	}
}

// 名字里本来就带数字的包不能被误伤。
func TestDeriveNameKeepsDigitsInsideName(t *testing.T) {
	cases := []struct{ id, want string }{
		{"Google.Chrome.1234", "Chrome"}, // 纯数字尾巴是版本号
		{"7-Zip.7zip", "7zip"},           // 数字打头的名字保留
		{"Microsoft.WindowsTerminal", "Windows Terminal"},
	}
	for _, tc := range cases {
		if got := DeriveName(tc.id); got != tc.want {
			t.Errorf("DeriveName(%q) = %q, want %q", tc.id, got, tc.want)
		}
	}
}
