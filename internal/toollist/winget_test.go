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

// 网络失败 / 5xx / 非限流的 403 不能算 missing，否则一次抖动会把所有真实 id 判死。
func TestCheckWingetTokensClassifiesFailures(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/microsoft/winget-pkgs/contents/manifests/e/Err/Server", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	mux.HandleFunc("/repos/microsoft/winget-pkgs/contents/manifests/f/Forbidden/Odd", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "4999")
		w.WriteHeader(http.StatusForbidden)
	})
	mux.HandleFunc("/repos/microsoft/winget-pkgs/contents/manifests/t/Too/Many", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cats := map[string]*Catalog{
		"win": {ID: "win", Platform: PlatformWindows, Items: []Item{
			{Name: "Server", Winget: "Err.Server"},
			{Name: "Forbidden", Winget: "Forbidden.Odd"},
			{Name: "TooMany", Winget: "Too.Many"},
		}},
	}
	issues, _ := CheckWingetTokens(context.Background(), srv.URL, cats)
	got := map[string]string{}
	for _, is := range issues {
		got[is.ID] = is.Status
	}
	if got["Err.Server"] != "error" {
		t.Fatalf("500 应为 error，got %+v", got)
	}
	if got["Forbidden.Odd"] != "error" {
		t.Fatalf("403 但额度充足应为 error，got %+v", got)
	}
	if got["Too.Many"] != "rate-limited" {
		t.Fatalf("429 应为 rate-limited，got %+v", got)
	}
}

// 连接层失败必须报 error，而不是"不存在"。
func TestCheckWingetTokensNetworkFailureIsError(t *testing.T) {
	cats := map[string]*Catalog{
		"win": {ID: "win", Platform: PlatformWindows, Items: []Item{
			{Name: "A", Winget: "Some.Pkg"},
			{Name: "B", Winget: "Other.Pkg"},
		}},
	}
	issues, checked := CheckWingetTokens(context.Background(), "http://127.0.0.1:1", cats)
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

// 不是 Publisher.Package 形式应报 invalid（内容问题），不是 missing。
func TestCheckWingetTokensInvalidID(t *testing.T) {
	cats := map[string]*Catalog{
		"win": {ID: "win", Platform: PlatformWindows, Items: []Item{{Name: "Bad", Winget: "nopublisher"}}},
	}
	issues, _ := CheckWingetTokens(context.Background(), "http://127.0.0.1:1", cats)
	if len(issues) != 1 || issues[0].Status != "invalid" {
		t.Fatalf("单段 id 应为 invalid，got %+v", issues)
	}
}
