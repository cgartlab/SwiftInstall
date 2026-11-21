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

// 同名 token 在 formula 里存在、cask 里不存在时，声明 kind: cask 必须报 missing，
// 否则会把 CLI 包当成 GUI 应用放行（Handbrake 的真实教训）。
func TestCheckBrewTokensHonorsKind(t *testing.T) {
	mux := http.NewServeMux()
	ok := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}
	mux.HandleFunc("/formula/handbrake-app.json", ok) // 只有 formula 存在
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cats := map[string]*Catalog{
		"auto": {
			ID: "auto", Platform: PlatformMacOS,
			Items: []Item{{Name: "Auto", Brew: "handbrake-app"}},
		},
		"cask": {
			ID: "cask", Platform: PlatformMacOS,
			Items: []Item{{Name: "Cask", Brew: "handbrake-app", Kind: "cask"}},
		},
	}
	issues, checked := CheckBrewTokens(context.Background(), srv.URL, cats)
	if checked != 2 {
		t.Fatalf("checked = %d, want 2", checked)
	}
	if len(issues) != 1 {
		t.Fatalf("issues = %+v, want 1（只有声明 cask 的那条应失败）", issues)
	}
	if issues[0].Status != "missing" || issues[0].Name != "Cask" {
		t.Fatalf("issue = %+v, want missing/Cask", issues[0])
	}
}

// 平替目标同样会被安装，它的 token 与声明 kind 必须一起核验。
func TestCheckBrewTokensCoversEquivalenceTargets(t *testing.T) {
	mux := http.NewServeMux()
	ok := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}
	mux.HandleFunc("/formula/eq-cli.json", ok)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cats := map[string]*Catalog{
		"mac": {
			ID: "mac", Platform: PlatformMacOS,
			Equivalences: []Equivalence{{
				From: []string{"Paid"}, FromRole: "x",
				To:  To{Name: "EqCLI", Brew: "eq-cli", Kind: "cask", License: "oss"},
				Why: "x", VerifiedAt: "2026-11-21", FreeTierEnough: true,
			}},
		},
	}
	issues, checked := CheckBrewTokens(context.Background(), srv.URL, cats)
	if checked != 1 {
		t.Fatalf("checked = %d, want 1", checked)
	}
	if len(issues) != 1 || issues[0].Status != "missing" {
		t.Fatalf("equivalence 目标未被核验: %+v", issues)
	}
}
