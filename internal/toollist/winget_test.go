package toollist

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckWingetTokens(t *testing.T) {
	mux := http.NewServeMux()
	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
	limited := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.WriteHeader(http.StatusForbidden)
	}
	mux.HandleFunc("/repos/microsoft/winget-pkgs/contents/manifests/m/Microsoft/PowerToys", ok)
	mux.HandleFunc("/repos/microsoft/winget-pkgs/contents/manifests/g/Google/Chrome", ok)
	// 多段 id：Adobe.Acrobat.Reader.64-bit → a/Adobe/Acrobat/Reader/64-bit
	mux.HandleFunc("/repos/microsoft/winget-pkgs/contents/manifests/a/Adobe/Acrobat/Reader/64-bit", ok)
	mux.HandleFunc("/repos/microsoft/winget-pkgs/contents/manifests/r/Rate/Limit", limited)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cats := map[string]*Catalog{
		"win": {
			ID: "win", Platform: PlatformWindows,
			Items: []Item{
				{Name: "PowerToys", Winget: "Microsoft.PowerToys"},
				{Name: "Chrome", Winget: "Google.Chrome"},
				{Name: "Acrobat", Winget: "Adobe.Acrobat.Reader.64-bit"},
				{Name: "Gone", Winget: "Nope.Missing"},
				{Name: "Rate", Winget: "Rate.Limit"},
				{Name: "NoWinget", Brew: "git"},
			},
		},
		"mac": {
			ID: "mac", Platform: PlatformMacOS,
			Items: []Item{{Name: "ShouldSkip", Winget: "Nope.Missing"}},
		},
	}

	issues, checked := CheckWingetTokens(context.Background(), srv.URL, cats)
	if checked != 5 {
		t.Fatalf("checked = %d, want 5（macOS 清单与无 winget 字段的条目不计）", checked)
	}
	got := map[string]string{}
	for _, is := range issues {
		got[is.ID] = is.Status
	}
	if len(issues) != 2 {
		t.Fatalf("issues = %d, want 2: %+v", len(issues), issues)
	}
	if got["Nope.Missing"] != "missing" {
		t.Fatalf("缺失 id 应报 missing，got %+v", got)
	}
	if got["Rate.Limit"] != "rate-limited" {
		t.Fatalf("403 且额度为 0 应报 rate-limited，got %+v", got)
	}
}

func TestWingetPathMapping(t *testing.T) {
	cases := map[string]string{
		"Microsoft.PowerToys":         "m/Microsoft/PowerToys",
		"Adobe.Acrobat.Reader.64-bit": "a/Adobe/Acrobat/Reader/64-bit",
	}
	for id, want := range cases {
		parts := splitID(id)
		if parts != want {
			t.Errorf("splitID(%q) = %q, want %q", id, parts, want)
		}
	}
}
