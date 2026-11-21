package toollist

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckBrewTokens(t *testing.T) {
	mux := http.NewServeMux()
	ok := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}
	disabled := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"disabled":true}`))
	}
	deprecated := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"deprecated":true,"deprecation_reason":"renamed"}`))
	}

	mux.HandleFunc("/cask/ok.json", ok)
	mux.HandleFunc("/cask/old.json", disabled)
	mux.HandleFunc("/cask/legacy.json", deprecated)
	mux.HandleFunc("/formula/cli.json", ok)
	// 其余 cask/formula 一律 404
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cats := map[string]*Catalog{
		"mac": {
			ID: "mac", Platform: PlatformMacOS,
			Items: []Item{
				{Name: "OK", Brew: "ok"},
				{Name: "Disabled", Brew: "old"},
				{Name: "Deprecated", Brew: "legacy"},
				{Name: "CLI", Brew: "cli"},
				{Name: "Gone", Brew: "gone"},
			},
		},
		"win": {
			ID: "win", Platform: PlatformWindows,
			Items: []Item{{Name: "NotChecked", Brew: "gone"}},
		},
	}

	issues, checked := CheckBrewTokens(context.Background(), srv.URL, cats)
	if checked != 5 {
		t.Fatalf("checked = %d, want 5（Windows 清单不应计入）", checked)
	}
	if len(issues) != 3 {
		t.Fatalf("issues = %d, want 3 (%+v)", len(issues), issues)
	}
	got := map[string]string{}
	for _, is := range issues {
		got[is.Token] = is.Status
	}
	if got["old"] != "disabled" || got["legacy"] != "deprecated" || got["gone"] != "missing" {
		t.Fatalf("unexpected statuses: %+v", got)
	}
	if _, ok := got["win"]; ok {
		t.Fatal("Windows 清单不应被检查")
	}
}

// brew 侧网络失败不能报成 missing：那会让 252 个真实 token 被整体判死。
func TestCheckBrewTokensNetworkError(t *testing.T) {
	cats := map[string]*Catalog{
		"mac": {ID: "mac", Platform: PlatformMacOS, Items: []Item{
			{Name: "A", Brew: "some-token"},
			{Name: "B", Brew: "another-token"},
		}},
	}
	issues, checked := CheckBrewTokens(context.Background(), "http://127.0.0.1:1", cats)
	if checked != 2 {
		t.Fatalf("checked = %d, want 2", checked)
	}
	if len(issues) != 2 {
		t.Fatalf("issues = %d, want 2", len(issues))
	}
	for _, is := range issues {
		if is.Status != "error" {
			t.Fatalf("网络不可达应为 error，got %+v", is)
		}
	}
}
