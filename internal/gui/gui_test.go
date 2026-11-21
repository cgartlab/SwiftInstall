package gui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"runtime"
	"strings"
	"sync"
)

// fakeBackend implements backend.Backend plus backend.InstalledSetProvider so
// the GUI handlers can be exercised without touching Homebrew.
type fakeBackend struct{ installed map[string]bool }

func (f fakeBackend) Name() string  { return "fake" }
func (f fakeBackend) Detect() error { return nil }

func (f fakeBackend) IsInstalled(_ context.Context, id string) (bool, error) {
	return f.installed[id], nil
}

func (f fakeBackend) Install(context.Context, string, backend.InstallOptions) (*backend.Output, error) {
	return &backend.Output{}, nil
}

func (f fakeBackend) Uninstall(context.Context, string) (*backend.Output, error) {
	return &backend.Output{}, nil
}

func (f fakeBackend) InstalledSet(context.Context) (map[string]bool, error) {
	return f.installed, nil
}

func testServer() *server {
	m := &manifest.Manifest{Packages: []manifest.Package{
		{ID: "git", Category: "Dev", Kind: "formula"},
		{ID: "figma", Category: "Design", Kind: "cask"},
	}}
	return &server{opts: Options{
		Manifest: m,
		Source:   "test.yaml",
		Backend:  fakeBackend{installed: map[string]bool{"git": true}},
	}}
}

func TestHandleState(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().handleState(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var out struct {
		Backend  string    `json:"backend"`
		Source   string    `json:"source"`
		Packages []pkgView `json:"packages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Backend != "fake" || out.Source != "test.yaml" {
		t.Errorf("meta = %q/%q", out.Backend, out.Source)
	}
	if len(out.Packages) != 2 || out.Packages[1].Kind != "cask" {
		t.Errorf("packages = %+v", out.Packages)
	}
}

func TestHandleStatusBulk(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().handleStatus(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var out struct {
		Installed map[string]bool `json:"installed"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !out.Installed["git"] {
		t.Error("git should be installed")
	}
	if out.Installed["figma"] {
		t.Error("figma should be missing")
	}
}

func TestHandleRunRejectsBadInput(t *testing.T) {
	cases := []string{
		"/api/run?action=bogus&ids=git",
		"/api/run?action=install", // no ids
	}
	for _, url := range cases {
		rec := httptest.NewRecorder()
		testServer().handleRun(rec, httptest.NewRequest(http.MethodGet, url, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", url, rec.Code)
		}
	}
}

// 清单 JSON 必须带服务端按平台算好的 install_id，前端不再自己猜 brew/winget。
func TestToollistJSONHasInstallID(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().handleToollist(rec, httptest.NewRequest(http.MethodGet, "/api/toollist?toollist=essentials", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var cat struct {
		Items []struct {
			Brew      string `json:"brew"`
			Winget    string `json:"winget"`
			InstallID string `json:"install_id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cat); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(cat.Items) == 0 {
		t.Fatal("清单为空")
	}
	for _, it := range cat.Items {
		want := it.Brew
		if runtime.GOOS == "windows" {
			if it.Winget != "" {
				want = it.Winget
			}
		} else if want == "" {
			want = it.Winget
		}
		if it.InstallID != want {
			t.Fatalf("install_id = %q，期望 %q（brew=%q winget=%q）", it.InstallID, want, it.Brew, it.Winget)
		}
	}
}

// 决策视图的平替目标也要有服务端算好的 install_id，否则保存的清单装不上。
func TestToollistJSONEquivalencesHaveInstallID(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().handleToollist(rec, httptest.NewRequest(http.MethodGet, "/api/toollist?toollist=av", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var cat struct {
		Equivalences []struct {
			To struct {
				Brew      string `json:"brew"`
				Winget    string `json:"winget"`
				InstallID string `json:"install_id"`
			} `json:"to"`
		} `json:"equivalences"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cat); err != nil {
		t.Fatal(err)
	}
	if len(cat.Equivalences) == 0 {
		t.Fatal("没有平替数据")
	}
	for _, eq := range cat.Equivalences {
		want := eq.To.Brew
		if runtime.GOOS == "windows" && eq.To.Winget != "" {
			want = eq.To.Winget
		}
		if want == "" {
			want = eq.To.Winget
		}
		if eq.To.InstallID != want {
			t.Fatalf("to.install_id = %q，期望 %q", eq.To.InstallID, want)
		}
	}
}

// 清单 JSON 必须带 homepage，前端据此渲染「官网 · 域名」。
func TestToollistJSONHasHomepage(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().handleToollist(rec, httptest.NewRequest(http.MethodGet, "/api/toollist?toollist=essentials", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var cat struct {
		Items []struct {
			Name     string `json:"name"`
			Homepage string `json:"homepage"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cat); err != nil {
		t.Fatal(err)
	}
	if len(cat.Items) == 0 {
		t.Fatal("清单为空")
	}
	for _, it := range cat.Items {
		if !strings.HasPrefix(it.Homepage, "https://") {
			t.Fatalf("%s 的 homepage 缺失或不是 https：%q", it.Name, it.Homepage)
		}
	}
}

// 列表行需要官网入口：/api/state 的每个包都应带清单里的 homepage。
func TestStatePackagesHaveHomepage(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().handleState(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var out struct {
		Packages []struct {
			ID       string `json:"id"`
			Homepage string `json:"homepage"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Packages) == 0 {
		t.Fatal("没有 packages")
	}
	for _, p := range out.Packages {
		if !strings.HasPrefix(p.Homepage, "https://") {
			t.Errorf("%s 缺少 https homepage: %q", p.ID, p.Homepage)
		}
	}
}

// 未收录在内置清单里的包不应带 homepage（宁缺毋错，不猜链接）。
func TestStateHomepageOmittedWhenNotCurated(t *testing.T) {
	m := &manifest.Manifest{Packages: []manifest.Package{
		{ID: "git"},
		{ID: "definitely-not-in-any-catalog"},
	}}
	srv := &server{opts: Options{Manifest: m, Backend: fakeBackend{}}}
	rec := httptest.NewRecorder()
	srv.handleState(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))

	var out struct {
		Packages []struct {
			ID       string `json:"id"`
			Homepage string `json:"homepage"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	for _, p := range out.Packages {
		switch p.ID {
		case "git":
			if p.Homepage == "" {
				t.Error("git 应收录且有官网")
			}
		default:
			if p.Homepage != "" {
				t.Errorf("%s 未收录，不应有 homepage，got %q", p.ID, p.Homepage)
			}
		}
	}
}

// 保存并切换到自己的清单后，不再显示"首次启动"。
func TestStateFirstRunClearedAfterPreset(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := &manifest.Manifest{}
	srv := &server{opts: Options{Manifest: m, Source: "", FirstRun: true, Backend: fakeBackend{}}}

	body := strings.NewReader(`{"name":"my-list","packages":[{"id":"git","category":"Dev"}]}`)
	rec := httptest.NewRecorder()
	srv.handlePreset(rec, httptest.NewRequest(http.MethodPost, "/api/preset?action=save", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("save 失败: %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	srv.handleState(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var out struct {
		FirstRun bool   `json:"first_run"`
		Source   string `json:"source"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.FirstRun {
		t.Error("切换到预设后 first_run 仍为 true")
	}
	if !strings.Contains(out.Source, "my-list") {
		t.Errorf("source 未指向预设: %q", out.Source)
	}
}

// 保存/切换预设与前端状态轮询并发时，manifest/source/first_run 的读写必须一致加锁。
// 这个用例在修复前的提交上会触发 DATA RACE（已用父提交 92791e2 反向验证）。
func TestConcurrentStateAndPresetSave(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	srv := &server{opts: Options{Manifest: &manifest.Manifest{}, FirstRun: true, Backend: fakeBackend{}}}

	big := &manifest.Manifest{}
	for i := 0; i < 200; i++ {
		big.Packages = append(big.Packages, manifest.Package{ID: "pkg-" + strings.Repeat("x", 4)})
	}

	var wg sync.WaitGroup
	// 写：三条写路径（保存、切换、直接 loadPreset）+ 大清单替换
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				name := "race-" + string(rune('a'+i))
				body := strings.NewReader(`{"name":"` + name + `","packages":[{"id":"git"}]}`)
				rec := httptest.NewRecorder()
				srv.handlePreset(rec, httptest.NewRequest(http.MethodPost, "/api/preset?action=save", body))

				rec = httptest.NewRecorder()
				srv.handlePreset(rec, httptest.NewRequest(http.MethodGet, "/api/preset?name="+name, nil))

				srv.manMu.Lock()
				srv.opts.Manifest = big
				srv.opts.FirstRun = false
				srv.manMu.Unlock()
			}
		}(i)
	}
	// 读：state 与 presets 轮询
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 30; j++ {
				rec := httptest.NewRecorder()
				srv.handleState(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
				rec = httptest.NewRecorder()
				srv.handlePresets(rec, httptest.NewRequest(http.MethodGet, "/api/presets", nil))
			}
		}()
	}
	wg.Wait()
}

// 自检页的数字要能对上口径：apps + equivalences = items（后者是两者之和）。
func TestHealthTotalsSplit(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().handleHealth(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	var out struct {
		ToollistsTotal struct {
			Items        int `json:"items"`
			Apps         int `json:"apps"`
			Equivalences int `json:"equivalences"`
		} `json:"toollists_total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	tt := out.ToollistsTotal
	if tt.Apps == 0 {
		t.Fatal("apps 为 0，健康检查没有读到清单")
	}
	if tt.Apps+tt.Equivalences != tt.Items {
		t.Fatalf("apps(%d)+equivalences(%d) != items(%d)", tt.Apps, tt.Equivalences, tt.Items)
	}
}
