package gui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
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

// upgradingFake 是只实现升级能力的假后端。Upgrade 像真的 winget 一样：
// 上下文一取消就立刻放弃（半升级状态就是这么来的）。
type upgradingFake struct {
	fakeBackend
	calls chan string
}

func (u *upgradingFake) Upgrade(ctx context.Context, id string) (*backend.Output, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	u.calls <- id
	return &backend.Output{}, nil
}

// 升级和安装一样，不能跟着 HTTP 请求的生命周期走。
//
// 用户关掉页面时 r.Context() 会被取消；如果把它的取消一路传给 winget upgrade，
// 包会停在半升级状态。主安装/卸载路径早就为此改成了 WithoutCancel（注释写着
// 「页面只是订阅者」），升级路径漏了。这条测试把「上下文已取消，升级仍要执行」
// 钉住。
func TestRunUpgradeSurvivesRequestCancellation(t *testing.T) {
	up := &upgradingFake{calls: make(chan string, 4)}
	s := &server{opts: Options{
		Manifest: &manifest.Manifest{Packages: []manifest.Package{{ID: "git"}}},
		Source:   "test.yaml",
		Backend:  up,
	}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 模拟页面已经关掉

	req := httptest.NewRequest(http.MethodGet, "/api/run", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	s.runUpgrade(rec, req, []string{"git"})

	select {
	case got := <-up.calls:
		if got != "git" {
			t.Errorf("Upgrade 收到 %q，want git", got)
		}
	default:
		t.Fatal("请求上下文已取消时 Upgrade 没有被调用——关掉页面会打断升级")
	}
}

// 升级改变了本机已安装状态（版本变了），必须像安装/卸载一样清掉状态缓存。
// 之前漏了这一步：升完级，/api/status 在 60 秒 TTL 内仍回旧数据，
// 列表里刚升好的包还挂着「有更新」。
func TestRunUpgradeInvalidatesStatusCache(t *testing.T) {
	up := &upgradingFake{calls: make(chan string, 4)}
	s := &server{opts: Options{
		Manifest: &manifest.Manifest{Packages: []manifest.Package{{ID: "git"}}},
		Source:   "test.yaml",
		Backend:  up,
	}}
	// 先塞一份缓存，模拟「刚刚查过状态」。
	s.statusMu.Lock()
	s.statusCache = map[string]bool{"git": true}
	s.statusCacheAt = time.Now()
	s.statusSource = "test.yaml"
	s.statusMu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/api/run", nil)
	s.runUpgrade(httptest.NewRecorder(), req, []string{"git"})

	s.statusMu.Lock()
	cached := s.statusCache
	s.statusMu.Unlock()
	if cached != nil {
		t.Error("升级之后状态缓存没清掉：/api/status 会在 60 秒内继续回旧数据")
	}
}

// 升级流的 done 载荷必须和安装/卸载那条流同名同义。
// 前端摘要行读的是 d.duration（人类可读的「1.2 秒」），而升级这里以前发的是
// duration_ms，于是升完级界面显示「用时 undefined」。
func TestRunUpgradeDonePayloadMatchesClientContract(t *testing.T) {
	up := &upgradingFake{calls: make(chan string, 4)}
	s := &server{opts: Options{
		Manifest: &manifest.Manifest{Packages: []manifest.Package{{ID: "git"}}},
		Source:   "test.yaml",
		Backend:  up,
	}}
	rec := httptest.NewRecorder()
	s.runUpgrade(rec, httptest.NewRequest(http.MethodGet, "/api/run", nil), []string{"git"})

	// 找到 done 事件后面那一行 data。
	body := rec.Body.String()
	const marker = "event: done\ndata: "
	i := strings.Index(body, marker)
	if i < 0 {
		t.Fatalf("没有 done 事件，实际输出:\n%s", body)
	}
	rest := body[i+len(marker):]
	if j := strings.Index(rest, "\n"); j >= 0 {
		rest = rest[:j]
	}
	var done map[string]any
	if err := json.Unmarshal([]byte(rest), &done); err != nil {
		t.Fatalf("done 载荷不是合法 JSON: %v (%q)", err, rest)
	}

	dur, ok := done["duration"]
	if !ok {
		t.Fatalf("done 里没有 duration 字段——前端会显示「用时 undefined」。实际字段: %v", done)
	}
	if str, isStr := dur.(string); !isStr || strings.TrimSpace(str) == "" {
		t.Errorf("duration 应当是非空字符串，实际 %#v", dur)
	}
	if _, bad := done["duration_ms"]; bad {
		t.Error("升级流不该发 duration_ms——前端读的是 duration，两个名字只会再次跑偏")
	}
}
