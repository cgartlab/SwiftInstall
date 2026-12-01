package pkgmeta

import "testing"

// 渠道限定词不能当软件名：OpenJS.NodeJS.LTS 叫「LTS」等于没名字。
func TestDeriveNameEditions(t *testing.T) {
	cases := map[string]string{
		"OpenJS.NodeJS.LTS":           "Node JS LTS",
		"Microsoft.PowerToys.Preview": "Power Toys Preview",
		"Some.App.Portable":           "App Portable",
		"Git.Git":                     "Git",
		"Microsoft.VisualStudioCode":  "Visual Studio Code",
		"No.Such.Pkg.999":             "Pkg",
	}
	for id, want := range cases {
		if got := DeriveName(id); got != want {
			t.Errorf("DeriveName(%q) = %q，期望 %q", id, got, want)
		}
	}
}
