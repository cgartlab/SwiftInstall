// Package gui serves SwiftInstall's local graphical interface: a single-page
// web app embedded in the binary and served on a loopback port, plus a small
// JSON/SSE API over the same manifest, backend and engine the CLI uses.
//
// `sis gui` opens it in the default browser. The design intentionally mirrors
// magpie's calm, minimal single screen: one page, one list, one accent colour.
package gui

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cgartlab/SwiftInstall/internal/verify"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/cgartlab/SwiftInstall/internal/advice"
	"github.com/cgartlab/SwiftInstall/internal/audit"
	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/llm"
	logger "github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"github.com/cgartlab/SwiftInstall/internal/pkgmeta"
	"github.com/cgartlab/SwiftInstall/internal/preset"
	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

// Options configures a GUI session.
type Options struct {
	Manifest     *manifest.Manifest
	Source       string
	Backend      backend.Backend
	Proxy        string
	RetryCount   int
	RetryDelay   int
	SkipExisting bool
	// Version / Commit / Date 用于设置页的「关于」与更新检查：只报版本号时，
	// 用户和我们都无法判断手上的二进制到底对应哪次提交。
	Version string
	Commit  string
	Date    string
	// Addr is the listen address, e.g. "127.0.0.1:0" (loopback, ephemeral port)
	// or "0.0.0.0:8080" (all interfaces, for LAN preview). Empty = loopback.
	Addr string
	// Open asks the server to open the default browser once it is listening.
	Open bool
	// OpenPath is the path opened in the browser (e.g. "/audit"). Default "/".
	OpenPath string
	// Embedded marks the desktop window: the same handler is rendered by the
	// system webview, which loads pages from http://wails.localhost. The request
	// guard accepts that host only for this mode — a browser-mode server must
	// not answer to a public-looking name, or any web page could impersonate it.
	Embedded bool
	// LanWrite lets devices other than this one drive installs when --lan is in
	// effect. Off by default: a write-capable port with no authentication hands
	// this machine's package manager to the whole subnet.
	LanWrite bool
}

type server struct {
	opts Options
	mu   sync.Mutex // serialises install/uninstall runs

	// manMu guards the manifest/source, which can be swapped at runtime when
	// the user loads a preset. Run holds mu; reads take manMu.RLock.
	manMu sync.RWMutex

	// extra backends (npm, github) detected at startup, for cross-source search.
	extra map[string]backend.Backend

	// catMu guards imported, the toollists the user imported this session.
	catMu    sync.RWMutex
	imported map[string]*toollist.Catalog

	// baseManifest / baseSource 是启动时的那份清单。用户加载预设后数据源会变，
	// 一旦那个预设被删掉，就要能退回这里——否则界面会停在「来源: preset: 已删除的名字」。
	baseManifest *manifest.Manifest
	baseSource   string

	// statusMu 守护下面的已安装状态缓存。
	//
	// 为什么缓存：/api/status 每次都要跑一遍 winget 全量扫描（实测 1.6 秒）。
	// 多页架构下每次导航都会调它，于是「切个页等两秒」——用户感觉图标和数据
	// 在重新载入。缓存后同一份数据 60 秒内复用，切页即时。
	//
	// 失效：装/卸完成、或清单数据源切换时主动清掉；另外带 60 秒 TTL 兜底
	// （覆盖用户在别处装/卸软件的情况）。想强制刷新就等 TTL 过期或触发一次 run。
	statusMu      sync.Mutex
	statusCache   map[string]bool
	statusCacheAt time.Time
	statusSource  string // 缓存对应的数据源，换源即失效
}

// currentManifest returns the manifest currently loaded in the session.
func (s *server) currentManifest() *manifest.Manifest {
	s.manMu.RLock()
	defer s.manMu.RUnlock()
	return s.opts.Manifest
}

// currentSource returns the display source for the current manifest.
func (s *server) currentSource() string {
	s.manMu.RLock()
	defer s.manMu.RUnlock()
	return s.opts.Source
}

// loadPreset swaps the session's manifest to a saved preset and updates the
// displayed source. Returns the preset's manifest.
func (s *server) loadPreset(name string) (*manifest.Manifest, error) {
	m, err := preset.Load(name)
	if err != nil {
		return nil, err
	}
	s.manMu.Lock()
	s.opts.Manifest = m
	s.opts.Source = "preset: " + name
	s.manMu.Unlock()
	return m, nil
}

// newHTTPServer 构造 GUI 的 http.Server。抽成函数是为了能被测试断言——
// 这几个超时以前一个都没设，Go 文档专门警告过 ReadHeaderTimeout=0 会被
// Slowloris 拖住（只发一半请求头的连接一直占着，慢速一字节一字节地滴）。
// 回环模式下危害有限，但 `sis web --lan` 会把端口暴露到局域网。
func newHTTPServer(mux http.Handler) *http.Server {
	return &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		// 空闲 keep-alive 连接的上限。不设就是「一直挂着」。
		IdleTimeout: 120 * time.Second,
		// 请求头总大小。默认 1 MB 对这套页面太宽松了。
		MaxHeaderBytes: 64 << 10,
		// **刻意不设 WriteTimeout**：/api/run 与 /api/upgrade 用 SSE 流式推送，
		// 装一个包可能几分钟，写超时会把正在跑的连接直接掐断。
		// 请求体大小由各端点自己的 http.MaxBytesReader 控制。
	}
}

// routes builds the GUI HTTP mux. Extracted from Run so tests can exercise the
// real route wiring without binding a network port.
func (s *server) routes(sub fs.FS) *http.ServeMux {
	mux := http.NewServeMux()
	serve := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, err := fs.ReadFile(sub, name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			// 主题由服务端注入 <html data-theme>：等页面脚本再改会先亮后暗闪一下。
			if theme := themeAttr(); theme != "" {
				b = injectTheme(b, theme)
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(b)
		}
	}
	// "/" 不能直接交给 FileServer：它会原样返回 index.html，绕过 serve() 里的
	// 主题注入，于是「设置 → 深色」在主界面不生效（子页面都正常）。这里把
	// 首页单独接出来，其余静态文件仍走 FileServer。
	mux.HandleFunc("/{$}", serve("index.html"))
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/search", s.handleSearch)
	mux.HandleFunc("/api/info", s.handleInfo)
	mux.HandleFunc("/api/outdated", s.handleOutdated)
	mux.HandleFunc("/api/icon", s.handleIcon)
	mux.HandleFunc("/api/icons", s.handleIcons)
	mux.HandleFunc("/api/manifest/add", s.handleManifestAdd)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/settings/reset", s.handleSettingsReset)
	mux.HandleFunc("/api/settings/clear-icons", s.handleClearIconCache)
	mux.HandleFunc("/api/audit", s.handleAudit)
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/explain", s.handleExplain)
	mux.HandleFunc("/api/toollists", s.handleToollists)
	mux.HandleFunc("/api/toollist", s.handleToollist)
	mux.HandleFunc("/api/toollist/import", s.handleToollistImport)
	mux.HandleFunc("/api/toollist/import-url", s.handleToollistImportURL)
	mux.HandleFunc("/api/toollist/export", s.handleToollistExport)
	mux.HandleFunc("/api/llm", s.handleLLM)
	mux.HandleFunc("/api/presets", s.handlePresets)
	mux.HandleFunc("/api/preset", s.handlePreset)
	mux.HandleFunc("/api/plan", s.handlePlan)
	mux.HandleFunc("/api/run", s.handleRun)
	registerUpdateRoutes(mux, s)
	mux.HandleFunc("/settings", serve("settings.html"))
	mux.HandleFunc("/store", serve("store.html"))
	mux.HandleFunc("/audit", serve("audit.html"))
	mux.HandleFunc("/toollists", serve("toollists.html"))
	mux.HandleFunc("/swap", serve("swap.html"))
	mux.HandleFunc("/health", serve("health.html"))
	mux.HandleFunc("/share", serve("share.html"))
	return mux
}

// Run starts the GUI server on the configured address (loopback by default),
// optionally opens the browser, and blocks until ctx is cancelled.
func Run(ctx context.Context, opts Options) error {
	mux, err := NewHandler(opts)
	if err != nil {
		return err
	}

	addr := opts.Addr
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// 端口被占是最常见的启动失败（上一次的 sis web 还在跑）。原生错误里
		// 那句 "Only one usage of each socket address" 对用户没有可操作性。
		low := strings.ToLower(err.Error())
		if strings.Contains(low, "only one usage") || strings.Contains(low, "address already in use") {
			return fmt.Errorf("端口 %s 已被占用。下一步：换一个端口（例如 --port 8787），或先关掉已经在运行的那个 SwiftInstall", addr)
		}
		return fmt.Errorf("监听端口失败 (%s): %w", addr, err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	httpSrv := newHTTPServer(mux)

	go func() { _ = httpSrv.Serve(ln) }()

	localURL := fmt.Sprintf("http://127.0.0.1:%d/", port)
	urls := []string{localURL}
	exposed := isExposed(addr)
	if exposed {
		for _, ip := range lanIPv4s() {
			urls = append(urls, fmt.Sprintf("http://%s:%d/", ip, port))
		}
	}

	fmt.Fprintf(os.Stderr, "\n  SwiftInstall GUI 已启动，可访问地址：\n")
	for _, u := range urls {
		fmt.Fprintf(os.Stderr, "    %s\n", u)
	}
	if exposed {
		if opts.LanWrite {
			fmt.Fprintf(os.Stderr, "\n  注意：已监听非回环地址，且允许局域网写入（--lan-write）。\n"+
				"  安装/卸载会真实修改本机软件，而这个模式没有身份校验——\n"+
				"  同一网段的任何设备都能操作，请仅在完全可信的网络中使用。\n")
		} else {
			fmt.Fprintf(os.Stderr, "\n  注意：已监听非回环地址（只读预览）。\n"+
				"  别的设备可以浏览，但不能发起安装/卸载；\n"+
				"  确实需要远程写入，请加 --lan-write 重启。\n")
		}
	}
	fmt.Fprintf(os.Stderr, "\n  按 Ctrl+C 停止。\n\n")
	if opts.Open {
		openBrowser(localURL + strings.TrimPrefix(opts.OpenPath, "/"))
	}

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return httpSrv.Shutdown(shutdownCtx)
}

// isExposed reports whether addr binds beyond the loopback interface.
func isExposed(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	switch host {
	case "", "0.0.0.0", "::":
		return true
	case "127.0.0.1", "localhost", "::1":
		return false
	default:
		return true
	}
}

// lanIPv4s returns the machine's private IPv4 addresses, for printing LAN URLs.
func lanIPv4s() []string {
	var out []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return out
	}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip4 := ipnet.IP.To4()
		if ip4 == nil || ipnet.IP.IsLoopback() {
			continue
		}
		if ip4.IsPrivate() {
			out = append(out, ip4.String())
		}
	}
	return out
}

// pkgView is the JSON shape for one package in /api/state.
type pkgView struct {
	ID string `json:"id"`
	// Name 与 Purpose 是给用户看的：名字用软件真正的名字，Purpose 是一句话中文用途。
	// 界面上不再直接渲染包管理器 ID（Git.Git），那对不熟悉技术的人没有意义。
	Name     string `json:"name"`
	Purpose  string `json:"purpose,omitempty"`
	Category string `json:"category,omitempty"`
	Kind     string `json:"kind,omitempty"`
	Optional bool   `json:"optional"`
}

// requireGET enforces that a read-only handler is only reached via GET.
func requireGET(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return false
	}
	return true
}

func (s *server) handleState(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	m := s.currentManifest()
	pkgs := pkgViews(m)
	writeJSON(w, http.StatusOK, map[string]any{
		"backend":  s.opts.Backend.Name(),
		"source":   s.currentSource(),
		"packages": pkgs,
		"settings": map[string]any{
			"skip_existing": s.opts.SkipExisting,
		},
	})
}

// handleStatus returns the installed state of every manifest package. It uses
// the backend's bulk InstalledSet when available so the whole list resolves in
// one call rather than one probe per package.
func (s *server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	ctx := r.Context()

	src := s.currentSource()
	installed := s.cachedInstalled(ctx, src)
	if installed == nil {
		// 这台机器没有可用的包管理器（Linux、或精简版 Windows 没装 winget）：
		// 界面仍然应该能渲染出来。返回空表 + 原因，而不是 502 让整页变成
		// 一条红色错误——「看得到但不能装」比「什么都看不到」有用得多。
		if u, ok := s.opts.Backend.(backend.Unsupported); ok {
			writeJSON(w, http.StatusOK, map[string]any{
				"installed": map[string]bool{},
				"note":      u.Detect().Error(),
			})
			return
		}
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "无法获取已安装状态"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"installed": installed})
}

// statusCacheTTL 是已安装状态缓存的存活时间。
//
// /api/status 每次都跑一遍 winget 全量扫描（实测 1.6 秒）。多页架构下每次导航
// 都会调它，不缓存的话「切个页等两秒」，用户感觉数据在重新载入。60 秒内的
// 重复导航全部即时返回；装/卸完成后会主动失效，所以不会显示过期状态。
const statusCacheTTL = 60 * time.Second

// cachedInstalled 返回当前清单里每个包的已安装状态，带缓存。
//
// 返回 nil 表示获取失败（调用方负责写错误响应）。缓存键包含数据源：用户切换
// 清单/预设后旧的包 ID 集合不再适用，必须重新扫描。
func (s *server) cachedInstalled(ctx context.Context, src string) map[string]bool {
	// 先在 statusMu 之外取 manifest/source：这样临界区里不会嵌套获取 manMu，
	// 彻底避免「statusMu→manMu」与「manMu→statusMu」的锁序问题。
	m := s.currentManifest()
	s.statusMu.Lock()
	now := time.Now()
	if s.statusCache != nil && s.statusSource == src && now.Sub(s.statusCacheAt) < statusCacheTTL {
		defer s.statusMu.Unlock()
		return s.statusCache
	}
	s.statusMu.Unlock()

	installed := map[string]bool{}
	if provider, ok := s.opts.Backend.(backend.InstalledSetProvider); ok {
		set, err := provider.InstalledSet(ctx)
		if err != nil {
			return nil
		}
		for _, p := range m.Packages {
			installed[p.ID] = backend.IsInstalledIn(set, p.ID)
		}
	} else {
		for _, p := range m.Packages {
			ok, err := s.opts.Backend.IsInstalled(ctx, p.ID)
			if err != nil {
				return nil
			}
			installed[p.ID] = ok
		}
	}

	// 扫描完成后写缓存。期间可能已有别的请求写入，直接覆盖即可（内容等价）。
	s.statusMu.Lock()
	s.statusCache = installed
	s.statusCacheAt = time.Now()
	s.statusSource = src
	s.statusMu.Unlock()
	return installed
}

// invalidateStatusCache 在安装/卸载/升级完成后清掉已安装状态缓存，
// 让下一次 /api/status 反映真实变化。best-effort：清缓存本身不会失败。
func (s *server) invalidateStatusCache() {
	s.statusMu.Lock()
	defer s.statusMu.Unlock()
	s.statusCache = nil
}

// handleAudit runs the first-run environment check: scan installed apps against
// the built-in toollist and return replace / add / keep recommendations. Advisory
// only — it never installs or uninstalls anything.
func (s *server) handleAudit(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	cat, err := s.catalogByName(r.URL.Query().Get("toollist"))
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	rep, err := audit.Run(r.Context(), audit.SystemLister{}, cat)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// handleExplain is the AI long-tail helper: describe an arbitrary app and
// suggest free/open alternatives via the configured LLM.
func (s *server) handleExplain(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	app := strings.TrimSpace(r.URL.Query().Get("app"))
	if app == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少 app 参数"})
		return
	}
	cfg, err := llm.Load()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if !cfg.Configured() {
		// 200 + ok:false：这是「功能还没配好」的产品状态，不是请求错误。
		// 用 4xx 会让浏览器控制台留一条红色 error，验收口径里控制台应当干净。
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": "LLM 未配置",
			"hint":  "先运行 sis llm set --base-url ... --api-key ... --model ...（或在主界面左下『AI / LLM 设置』里填写）。",
		})
		return
	}
	out, err := advice.Explain(r.Context(), llm.NewClient(cfg), app)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": "AI 查询失败：" + err.Error(),
			"hint":  "检查网络与 API 配置；也可以用 sis explain 在终端里看详细错误。",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"app":    app,
		"answer": out,
		"notice": "AI 生成，仅供参考，请以官方信息为准。",
	})
}

// handleHealth is the GUI view of the CLI's `doctor`: platform, package
// manager, installed-app scan, toollist freshness and LLM status as JSON.
func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	out := map[string]any{"goos": runtime.GOOS, "goarch": runtime.GOARCH}

	if be, err := backend.ForCurrentOS(); err != nil {
		out["package_manager"] = map[string]any{"ok": false, "error": err.Error()}
	} else if derr := be.Detect(); derr != nil {
		out["package_manager"] = map[string]any{"name": be.Name(), "ok": false, "error": derr.Error()}
	} else {
		out["package_manager"] = map[string]any{"name": be.Name(), "ok": true}
	}

	if names, err := (audit.SystemLister{}).Installed(r.Context()); err != nil {
		out["installed"] = map[string]any{"ok": false, "error": err.Error()}
	} else {
		out["installed"] = map[string]any{"ok": true, "count": len(names)}
	}

	names, _ := toollist.AvailableNames()
	lists := make([]map[string]any, 0, len(names))
	totalItems, totalFresh, totalStale := 0, 0, 0
	for _, n := range names {
		c, err := toollist.LoadBuiltinNamed(n)
		if err != nil {
			continue
		}
		total, fresh, aging, stale := toollist.FreshnessCounts(c, time.Now())
		totalItems += total
		totalFresh += fresh
		totalStale += stale
		lists = append(lists, map[string]any{"id": c.ID, "title": c.Title, "total": total, "fresh": fresh, "aging": aging, "stale": stale})
	}
	out["toollists"] = lists
	out["toollists_total"] = map[string]any{"lists": len(lists), "items": totalItems, "fresh": totalFresh, "stale": totalStale}

	cfg, _ := llm.Load()
	out["llm"] = map[string]any{"configured": cfg.Configured(), "model": cfg.Model}

	writeJSON(w, http.StatusOK, out)
}

// catalogByName resolves a toollist id: imported (this session) first, then
// built-in; empty id means the shipped default.
func (s *server) catalogByName(id string) (*toollist.Catalog, error) {
	if id == "" {
		return toollist.LoadBuiltinForPlatform()
	}
	s.catMu.RLock()
	c := s.imported[id]
	s.catMu.RUnlock()
	if c != nil {
		return c, nil
	}
	return toollist.LoadBuiltinNamedFor(id, runtime.GOOS)
}

func (s *server) addImported(c *toollist.Catalog) {
	s.catMu.Lock()
	if s.imported == nil {
		s.imported = map[string]*toollist.Catalog{}
	}
	s.imported[c.ID] = c
	s.catMu.Unlock()
}

func catalogSummary(c *toollist.Catalog, imported bool) map[string]any {
	pb := 0
	for _, e := range c.Equivalences {
		if e.Playbook != nil {
			pb++
		}
	}
	total, fresh, aging, stale := toollist.FreshnessCounts(c, time.Now())
	m := map[string]any{
		"id": c.ID, "title": c.Title, "items": len(c.Items),
		"equivalences": len(c.Equivalences), "playbooks": pb,
		"updated": c.Updated, "total": total, "fresh": fresh, "aging": aging, "stale": stale,
	}
	if imported {
		m["imported"] = true
	}
	return m
}

// handleToollists lists built-in toollists plus any imported this session.
func (s *server) handleToollists(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	names, err := toollist.AvailableNames()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	out := make([]map[string]any, 0, len(names)+2)
	for _, n := range names {
		if c, err := toollist.LoadBuiltinNamed(n); err == nil {
			out = append(out, catalogSummary(c, false))
		}
	}
	s.catMu.RLock()
	for _, c := range s.imported {
		out = append(out, catalogSummary(c, true))
	}
	s.catMu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"toollists": out})
}

var toollistIDRe = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}._-]{0,63}$`)

// safeFilename reduces an id to a conservative filename stem (no quotes,
// slashes or control chars) so it is safe inside Content-Disposition.
func safeFilename(id string) string {
	var b strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-.")
	if out == "" {
		out = "toollist"
	}
	if len(out) > 64 {
		out = out[:64]
	}
	return out
}

// handleToollistImport parses an uploaded toollist YAML and keeps it for this session.
func (s *server) handleToollistImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	cat, err := toollist.Parse(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if !toollistIDRe.MatchString(cat.ID) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "清单 id 非法：仅允许字母/数字/点/下划线/连字符，且不以符号开头（≤64）"})
		return
	}
	s.addImported(cat)
	writeJSON(w, http.StatusOK, catalogSummary(cat, true))
}

// handleToollist returns the full catalog (items + equivalences) for one toollist.
// writeCatalogError maps "toollist not found" to 404 and everything else to 500.
func writeCatalogError(w http.ResponseWriter, err error) {
	var nf *toollist.NotFoundError
	if errors.As(err, &nf) || errors.Is(err, fs.ErrNotExist) || strings.Contains(err.Error(), "未找到") {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
}

func (s *server) handleToollist(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	cat, err := s.catalogByName(r.URL.Query().Get("toollist"))
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

// handleToollistExport streams a toollist as a shareable YAML file.
func (s *server) handleToollistExport(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	cat, err := s.catalogByName(r.URL.Query().Get("toollist"))
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	b, err := toollist.Marshal(cat)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/x-yaml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+safeFilename(cat.ID)+`.yaml"`)
	_, _ = w.Write(b)
}

// aiDescription returns a cached or freshly-generated description for a
// package whose source has none (e.g. fonts). It only runs when the user has
// configured an LLM; otherwise it returns false and the empty desc stays.
// aiPrompt 构造「让模型描述一个包」的提示词。
//
// 两条纪律：
//  1. 只有 formula / cask 才能说是 Homebrew 的。kind 默认是 "app"，
//     以前无脑拼出「（Homebrew app）」，模型于是回答「这是 Homebrew 软件包」——
//     而 Windows 上后端根本是 winget，这是在骗用户。
//  2. 明说「不确定就说不知道」。这个函数只在没有内置资料时才被调用，也就是
//     我们本来就不认识这个包；不拦一句，模型会编一个听起来很真的介绍。
func aiPrompt(name, kind string) string {
	p := fmt.Sprintf("用一句简体中文（不超过 30 字）介绍软件包 %q", name)
	switch kind {
	case "formula", "cask":
		p += fmt.Sprintf("（Homebrew %s）", kind)
	}
	p += "。如果不确定这款软件是什么，只输出「暂无资料」。只输出介绍内容，不要引号或多余说明。"
	return p
}

func aiDescription(ctx context.Context, name, kind string) (string, bool) {
	if desc, ok := readAICache(name); ok {
		return desc, true
	}
	cfg, err := llm.Load()
	if err != nil || !cfg.Configured() {
		return "", false
	}
	cl := llm.NewClient(cfg)
	out, err := cl.Complete(ctx, aiPrompt(name, kind))
	if err != nil || out == "" {
		return "", false
	}
	// 模型按要求承认「不确定」时不要把它当成介绍，交给调用方的兜底文案。
	if strings.Contains(out, "暂无资料") {
		return "", false
	}
	_ = writeAICache(name, out)
	return out, true
}

func aiCacheDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	dir := filepath.Join(base, "sis", "ai-cache")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// aiCacheVersion 见 aiCachePath 的注释：改提示词就换一个值，让旧缓存失效。
const aiCacheVersion = "v2"

func readAICache(name string) (string, bool) {
	data, err := os.ReadFile(aiCachePath(name))
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(data)), true
}

func writeAICache(name, desc string) error {
	return os.WriteFile(aiCachePath(name), []byte(desc), 0o644)
}

// aiCachePath 把软件名映射成缓存文件路径。
//
// 名字直接来自 URL 查询参数。以前只把 "/" 换成 "_" 就拼进路径，而 Windows 上
// 反斜杠和 ".." 都是合法路径字符：name=..\..\..\Desktop\notes 就能读写用户
// 桌面上的任意 .txt。用哈希当文件名，既挡住穿越，也不会被包 ID 里的怪字符搞坏。
// 代价是旧缓存读不到了——那只是 AI 描述，重新生成一次即可。
func aiCachePath(name string) string {
	// 版本前缀：提示词改过一次（以前会让模型误以为包来自 Homebrew，
	// 并且没告诉它「不确定就说不知道」，缓存里可能躺着编出来的介绍）。
	// 改前缀等于让旧缓存全部失效，重新生成一遍。
	sum := sha1.Sum([]byte(aiCacheVersion + "|" + strings.ToLower(strings.TrimSpace(name))))
	return filepath.Join(aiCacheDir(), fmt.Sprintf("%x", sum)+".txt")
}

// handleOutdated lists installed packages with updates available.
// handleOutdated 返回可升级项。
//
// 优先用带版本的详细接口：界面上要显示「当前版本 → 可用版本」，只回一串 ID
// 的话用户既不知道升什么、也不知道值不值得升。
func (s *server) handleOutdated(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	if detail, ok := s.opts.Backend.(backend.OutdatedDetailProvider); ok {
		entries, err := detail.OutdatedDetailed(r.Context())
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		if entries == nil {
			entries = []backend.OutdatedEntry{}
		}
		// 标记哪些在清单里：清单内的更新才是这个产品该管的范围。
		inManifest := map[string]bool{}
		for _, p := range s.currentManifest().Packages {
			inManifest[strings.ToLower(p.ID)] = true
		}
		for i := range entries {
			entries[i].InManifest = inManifest[strings.ToLower(entries[i].ID)]
			// 后端没给显示名时用内置中文表补上。前端另有一份 JS 版的名字推导，
			// 两套规则会给出不同结果（Microsoft.VCRedist.2015+.x64 在 Go 侧是
			// VCRedist、在 JS 侧是 x64）——能在服务端定的就别留给前端猜。
			if strings.TrimSpace(entries[i].Name) == "" {
				entries[i].Name = pkgmeta.Display(entries[i].ID)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"entries": entries, "outdated": idsOf(entries)})
		return
	}
	provider, ok := s.opts.Backend.(backend.OutdatedProvider)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"entries": []any{}, "outdated": []string{}, "supported": false})
		return
	}
	names, err := provider.Outdated(r.Context())
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"outdated": names, "entries": idsOf(nil)})
}

// idsOf 取出 ID 列表（老接口字段用）。
func idsOf(entries []backend.OutdatedEntry) []string {
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.ID)
	}
	return ids
}

// handleLLM gets or sets the LLM configuration.
//
//	GET  /api/llm          → current config (api key masked)
//	POST /api/llm          body {"base_url","api_key","model"}
func (s *server) handleLLM(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		cfg, err := llm.Load()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"base_url":   cfg.BaseURL,
			"api_key":    cfg.MaskedKey(),
			"model":      cfg.Model,
			"configured": cfg.Configured(),
		})
		return
	}
	if r.Method == http.MethodDelete {
		if err := llm.Clear(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if r.Method == http.MethodPost {
		var body struct {
			BaseURL string `json:"base_url"`
			APIKey  string `json:"api_key"`
			Model   string `json:"model"`
		}
		// 请求体上限：这两处以前漏了，而其它四处（图标 64KB、清单导入 8KB、
		// 加入清单 8KB、设置 32KB）都有。没有上限时一个畸形请求能把整段 body
		// 读进内存。
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效 JSON"})
			return
		}
		cfg, _ := llm.Load()
		if body.BaseURL != "" {
			cfg.BaseURL = body.BaseURL
		}
		if body.APIKey != "" && !isMasked(body.APIKey) {
			cfg.APIKey = body.APIKey
		}
		if body.Model != "" {
			cfg.Model = body.Model
		}
		if err := llm.Save(cfg); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "configured": cfg.Configured()})
		return
	}
	writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
}

func isMasked(s string) bool { return strings.Contains(s, "•") }

// handleInfo returns detailed metadata for one package (description, version,
// homepage, update history) for the row-expand UI.
// purposeOrFallback 给没有内置资料的包一句占位用途。
//
// 界面行内只有「名字 + 一句话用途」，留空会让那一行看起来像渲染坏了；
// 明确写「未收录」既是真的，也告诉用户去哪里补充。
func purposeOrFallback(purpose string) string {
	if p := strings.TrimSpace(purpose); p != "" {
		return p
	}
	return "未收录这款软件的资料"
}
func (s *server) handleInfo(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少 name"})
		return
	}

	// 先用内置中文表打底：名字、用途、分类一定有值。
	// 这样即使后端没有实时详情（Windows 上以前就是这样）、或者命令行、或者
	// 查不到，面板也不会是空的——"无法获取详情"这种回答对用户毫无用处。
	info := &backend.PackageInfo{
		Name: pkgmeta.Display(name),
		Kind: "app",
		Desc: pkgmeta.Purpose(name),
	}
	meta, _ := pkgmeta.Lookup(name)
	live := false

	if provider, ok := s.opts.Backend.(backend.InfoProvider); ok {
		got, err := provider.Info(r.Context(), name)
		if err != nil {
			logger.Debug("详情实时获取失败，使用内置信息", "id", name, "err", err)
		} else if got != nil {
			live = true
			info.Version = got.Version
			info.Homepage = got.Homepage
			info.SourceURL = got.SourceURL
			info.Updated = got.Updated
			info.Updates = got.Updates
			info.HistoryURL = got.HistoryURL
			info.AIDesc = got.AIDesc
			// 实时描述（通常更长、含官网原文）优先于内置的一句话用途。
			if d := strings.TrimSpace(got.Desc); d != "" {
				info.Desc = d
			}
			if k := strings.TrimSpace(got.Kind); k != "" {
				info.Kind = k
			}
		}
	}

	// 仍然没有说明时再问 LLM。内置表已经覆盖常用软件，这里只兜极少数。
	if strings.TrimSpace(info.Desc) == "" {
		if desc, ok := aiDescription(r.Context(), name, info.Kind); ok {
			info.Desc = desc
			info.AIDesc = true
		}
	}
	// 还是空：说明这是个我们不认识的包。给一句诚实的话，而不是让面板空着——
	// 空面板读起来像"页面坏了"，"暂无资料"才说明白发生了什么。
	if strings.TrimSpace(info.Desc) == "" {
		info.Desc = "暂无这款软件的介绍。"
	}
	if strings.TrimSpace(info.Name) == "" {
		info.Name = name
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"name":        info.Name,
		"id":          name,
		"kind":        info.Kind,
		"desc":        info.Desc,
		"purpose":     purposeOrFallback(meta.Purpose),
		"version":     info.Version,
		"homepage":    info.Homepage,
		"source_url":  info.SourceURL,
		"updated":     info.Updated,
		"updates":     info.Updates,
		"history_url": info.HistoryURL,
		"ai_desc":     info.AIDesc,
		// live=false 表示没拿到实时数据（离线、或该后端没有详情能力）。
		// 界面据此说明"以下为内置信息"，而不是假装一切正常。
		"live": live,
	})
}

// handleSearch queries every available source (Homebrew + npm + github) in
// parallel and returns merged hits tagged with source, plus installed and
// in-manifest flags so the UI can render add buttons.
func (s *server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{"hits": []any{}})
		return
	}
	// winget 自己一次搜索就要 5-13 秒（冷启动更久）。同一个词在 5 分钟内重复搜
	// 很常见（改一个字再搜、切页面再回来），缓存能省掉绝大部分等待。
	if cached, ok := searchCache.get(q + "|" + r.URL.Query().Get("sources")); ok {
		writeJSON(w, http.StatusOK, cached)
		return
	}

	// sources：默认只查主后端（Windows 上是 winget）。
	//
	// 三路并发是早就有的，慢在 winget 自己就要 5-6 秒、还要等 npm / GitHub——
	// 而用户绝大多数时候要找的是能装到这台机器上的 Windows 软件。
	// sources=all 才问全部；也可以显式列 `winget,npm`。
	want := map[string]bool{}
	if raw := strings.TrimSpace(r.URL.Query().Get("sources")); raw != "" && raw != "all" {
		for _, name := range strings.Split(raw, ",") {
			if name = strings.TrimSpace(name); name != "" {
				want[name] = true
			}
		}
	}
	all := strings.TrimSpace(r.URL.Query().Get("sources")) == "all"

	type srcBackend struct {
		name   string
		be     backend.Backend
		isMain bool
	}
	// 主后端只放一次：以前写成 brew + winget 两条指向同一后端，默认路径会查两遍。
	candidates := []srcBackend{{name: s.opts.Backend.Name(), be: s.opts.Backend, isMain: true}}
	for name, be := range s.extra {
		candidates = append(candidates, srcBackend{name: name, be: be})
	}

	var mu sync.Mutex
	var allHits []backend.SearchHit
	var firstErr error
	var wg sync.WaitGroup
	mainName := s.opts.Backend.Name()
	for _, c := range candidates {
		name := c.name
		if c.isMain {
			name = mainName
		}
		// 默认只查主后端；显式要了别的才加进来。
		if !all {
			if len(want) == 0 {
				if !c.isMain {
					continue
				}
			} else if !want[name] {
				continue
			}
		}
		searcher, ok := c.be.(backend.Searcher)
		if !ok {
			// 后端不支持搜索（Unsupported 就是这种）：记下来，
			// 否则用户搜什么都是空的，看不出是「没有这个软件」还是「搜不了」。
			mu.Lock()
			if firstErr == nil {
				firstErr = fmt.Errorf("当前平台的包管理器不支持搜索")
			}
			mu.Unlock()
			continue
		}
		wg.Add(1)
		go func(name string, be backend.Backend, sr backend.Searcher) {
			defer wg.Done()
			hits, err := sr.Search(r.Context(), q)
			if err != nil || len(hits) == 0 {
				// 搜索失败以前和「没有结果」完全一样：接口回 hits:[]，
				// 界面说「没找到」。而真实原因可能是后端不可用（winget 没装、
				// 网络不通）。记下第一条错误，下面放进 note 里说清楚。
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
				}
				return
			}
			mu.Lock()
			allHits = append(allHits, hits...)
			mu.Unlock()
		}(name, c.be, searcher)
	}
	wg.Wait()

	// Cap total results per source to keep the list manageable.
	allHits = capPerSource(allHits, 12)

	installed := map[string]bool{}
	// Homebrew installed set covers brew hits; npm/github IsInstalled per hit.
	if provider, ok := s.opts.Backend.(backend.InstalledSetProvider); ok {
		if set, err := provider.InstalledSet(r.Context()); err == nil {
			// 主后端不一定是 brew：Windows 上是 winget。写死 brew 的话
			// winget 命中永远拿不到已装状态，搜索结果里同一款软件看不出装没装。
			mainSource := s.opts.Backend.Name()
			for _, h := range allHits {
				if h.Source == "brew" || h.Source == mainSource {
					installed[h.Name] = set[h.Name]
				}
			}
		}
	}
	if npmBe, ok := s.extra["npm"]; ok {
		if provider, ok := npmBe.(backend.InstalledSetProvider); ok {
			if set, err := provider.InstalledSet(r.Context()); err == nil {
				for _, h := range allHits {
					if h.Source == "npm" {
						installed[h.Name] = set[h.Name]
					}
				}
			}
		}
	}

	inManifest := map[string]bool{}
	for _, p := range s.currentManifest().Packages {
		inManifest[p.ID] = true
	}

	payload := map[string]any{
		"hits":       allHits,
		"installed":  installed,
		"inManifest": inManifest,
	}
	if len(allHits) == 0 && firstErr != nil {
		// 空结果 + 有错误：不能说「没找到」，要说清楚是搜索没跑成。
		// 直接用后端给的说法：它已经带了上下文（"搜索 winget 失败: …" /
		// "当前平台的包管理器不支持搜索"），再套一层前缀只会重复。
		payload["note"] = firstErr.Error()
		// 失败的结果不进缓存：后端恢复后应当立刻能搜到。
		writeJSON(w, http.StatusOK, payload)
		return
	}
	searchCache.put(q+"|"+r.URL.Query().Get("sources"), payload)
	writeJSON(w, http.StatusOK, payload)
}

// searchTTL 是搜索结果的缓存时长。
//
// winget 一次搜索要 5-13 秒，而用户经常「改一个字再搜」「切走再回来」。
// 缓存只作用于进程内，关闭窗口即失效，不会让用户看到过期数据。
const searchTTL = 5 * time.Minute

type searchCacheEntry struct {
	at   time.Time
	data map[string]any
}

type searchCacheStore struct {
	mu sync.Mutex
	m  map[string]searchCacheEntry
}

var searchCache = &searchCacheStore{m: map[string]searchCacheEntry{}}

func (c *searchCacheStore) get(key string) (map[string]any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok || time.Since(e.at) > searchTTL {
		delete(c.m, key)
		return nil, false
	}
	return e.data, true
}

func (c *searchCacheStore) put(key string, data map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) > 64 {
		for k := range c.m {
			delete(c.m, k)
		}
	}
	c.m[key] = searchCacheEntry{at: time.Now(), data: data}
}

// capPerSource keeps at most n hits per source.
func capPerSource(hits []backend.SearchHit, n int) []backend.SearchHit {
	count := map[string]int{}
	out := make([]backend.SearchHit, 0, len(hits))
	for _, h := range hits {
		if count[h.Source] >= n {
			continue
		}
		count[h.Source]++
		out = append(out, h)
	}
	return out
}

// handlePresets lists saved preset names.
func (s *server) handlePresets(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	names, err := preset.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"presets": names})
}

// handlePreset loads, saves or deletes a preset.
//
//	GET  /api/preset?name=work        → load preset into the session (returns state)
//	POST /api/preset/save             body {"name","packages":[{id,category,kind,optional}]}
//	POST /api/preset/delete           body {"name"}
func (s *server) handlePreset(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		name := strings.TrimSpace(r.URL.Query().Get("name"))
		if name == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少 name"})
			return
		}
		m, err := s.loadPreset(name)
		if err != nil {
			// 名字不合法是「你写错了」（400）；名字合法但没有这个预设才是
			// 「不存在」（404）。以前两者都回 404，客户端只能去正则匹配中文
			// 报错文案才能分清，这是它不该承担的事。
			status := http.StatusNotFound
			if errors.Is(err, preset.ErrInvalidName) {
				status = http.StatusBadRequest
			}
			writeJSON(w, status, map[string]any{"error": err.Error()})
			return
		}
		pkgs := pkgViews(m)
		writeJSON(w, http.StatusOK, map[string]any{
			"backend":  s.opts.Backend.Name(),
			"source":   s.currentSource(),
			"packages": pkgs,
		})

	case http.MethodPost:
		action := strings.TrimSpace(r.URL.Query().Get("action"))
		var body struct {
			Name     string           `json:"name"`
			Packages []map[string]any `json:"packages"`
			Pkgs     []pkgView        `json:"pkgs"`
		}
		// 预设保存要装下一整份清单（几百个包），上限给大一些但仍然有界。
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 JSON"})
			return
		}
		if strings.TrimSpace(body.Name) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少 name"})
			return
		}

		switch action {
		case "delete":
			if err := preset.Delete(body.Name); err != nil {
				// 与 GET 同一个区分：名字不合法 → 400，名字合法但没有 → 404。
				status := http.StatusNotFound
				if errors.Is(err, preset.ErrInvalidName) {
					status = http.StatusBadRequest
				}
				writeJSON(w, status, map[string]any{"error": err.Error()})
				return
			}
			// 如果当前正在用这个预设当数据源，退回启动时的那份清单。
			// 否则界面会停在「尚无预设」但来源仍写着 preset: 已删除的名字，刷新也不恢复。
			if s.opts.Source == "preset: "+body.Name {
				s.manMu.Lock()
				if s.baseManifest != nil {
					s.opts.Manifest = s.baseManifest
					s.opts.Source = s.baseSource
				}
				s.manMu.Unlock()
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})

		case "save", "":
			// Accept either "packages" (from the browser) or "pkgs".
			src := body.Packages
			if len(src) == 0 {
				for _, p := range body.Pkgs {
					src = append(src, map[string]any{
						"id": p.ID, "category": p.Category, "kind": p.Kind, "optional": p.Optional,
					})
				}
			}
			m := &manifest.Manifest{}
			for _, raw := range src {
				p := manifest.Package{}
				if v, ok := raw["id"].(string); ok {
					p.ID = v
				}
				if v, ok := raw["category"].(string); ok {
					p.Category = v
				}
				if v, ok := raw["kind"].(string); ok {
					p.Kind = v
				}
				if v, ok := raw["optional"].(bool); ok {
					p.Optional = v
				}
				// 预设在保存时把展示名与用途一起存下来：否则重新加载预设后
				// 名称又会退回包管理器 ID，用户会在两个入口看到两套名字。
				if v, ok := raw["name"].(string); ok {
					p.Name = v
				}
				if v, ok := raw["purpose"].(string); ok {
					p.Purpose = v
				}
				if p.ID != "" {
					m.Packages = append(m.Packages, p)
				}
			}
			if err := preset.Save(body.Name, m); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			// Switch the session to the just-saved preset.
			s.loadPreset(body.Name)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": body.Name, "total": len(m.Packages)})

		default:
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "未知 action"})
		}

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

// handleRun streams an install or uninstall batch over Server-Sent Events.
//
//	GET /api/run?action=install&ids=git,gh,figma
//
// Events: start, progress (one per package), done.
// runUpgrade 逐个升级，走与安装/卸载相同的 SSE 事件格式，
// 所以窗口里复用同一套进度面板（进度条、条目状态、失败重试）。
// selectPackages 按 ids 从当前清单里挑出软件，并按 sources 合成清单外的条目。
//
// 软件库里直接安装的软件不在清单里；只按清单过滤的话，这类请求会静默变成
// 「0 项」。/api/plan 与 /api/run 必须共用这一份（否则弹层承诺的与真正执行的
// 不是一回事），所以逻辑放在这里而不是各自实现。
func (s *server) selectPackages(idList []string, sources []string) *manifest.Manifest {
	cur := s.currentManifest()
	byID := make(map[string]manifest.Package, len(cur.Packages))
	for _, p := range cur.Packages {
		byID[p.ID] = p
	}
	filtered := &manifest.Manifest{Settings: cur.Settings}
	for i, id := range idList {
		if p, ok := byID[id]; ok {
			filtered.Packages = append(filtered.Packages, p)
			continue
		}
		src := ""
		if i < len(sources) {
			src = strings.TrimSpace(sources[i])
		}
		filtered.Packages = append(filtered.Packages, manifest.Package{ID: id, Source: src})
	}
	return filtered
}
func (s *server) runUpgrade(w http.ResponseWriter, r *http.Request, ids []string) {
	up, ok := s.opts.Backend.(backend.Upgrader)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "当前后端不支持升级"})
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "streaming unsupported"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	// 同一时刻只允许一批。并发的第二个请求以前会静默排队——实测两个请求
	// 一个 20 秒、一个 40 秒，第二个界面停在「进行中…」却没有任何反馈。
	// 现在直接告诉它「有活在跑」，比让它干等强。必须在写 SSE 头之前判断，
	// 否则只能把 409 塞进已经开头的流里。
	if !s.mu.TryLock() {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "另一批安装/卸载正在进行，等它结束后再试"})
		return
	}
	defer s.mu.Unlock()

	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	sse(w, flusher, "start", map[string]any{"action": "upgrade", "total": len(ids)})

	// 与安装/卸载同一个理由：升级不能跟着 HTTP 请求的生命周期走。
	// 这里原来用的是 r.Context()，用户关掉页面就会把正在跑的 `winget upgrade`
	// 取消掉，包停在半升级状态——而上面安装路径已经为此改成了 WithoutCancel，
	// 两条路径对同一件事给出两套语义。页面只是订阅者，不是任务的所有者。
	runCtx := context.WithoutCancel(r.Context())

	var succeeded, failed, needsReboot int
	var failedIDs []string
	start := time.Now()
	for i, id := range ids {
		t0 := time.Now()
		_, err := up.Upgrade(runCtx, id)
		status := "success"
		errText := ""
		if err != nil {
			if backend.IsRebootRequired(err) {
				status = "needs_reboot"
				needsReboot++
			} else {
				status = "failed"
				errText = firstLine(err.Error())
				failed++
				failedIDs = append(failedIDs, id)
			}
		} else {
			succeeded++
		}
		sse(w, flusher, "progress", map[string]any{
			"index":       i + 1,
			"total":       len(ids),
			"id":          id,
			"name":        pkgmeta.Display(id),
			"status":      status,
			"error":       errText,
			"duration_ms": time.Since(t0).Milliseconds(),
		})
	}
	// 升级同样改变了本机已安装状态（版本变了），与安装/卸载一样要清缓存。
	// 之前漏了这一步：升完级，/api/status 在 60 秒 TTL 内仍回旧数据，
	// 列表里刚升好的包还挂着「有更新」。
	s.invalidateStatusCache()

	sse(w, flusher, "done", map[string]any{
		"total":       len(ids),
		"succeeded":   succeeded,
		"skipped":     0,
		"failed":      failed,
		"needsReboot": needsReboot,
		"failedIds":   failedIDs,
		// 字段名要和安装/卸载那条流一致：前端读的是 d.duration（人类可读），
		// 这里以前发的是 duration_ms，于是升级完摘要行显示「用时 undefined」。
		"duration": humanDuration(time.Since(start)),
	})
}
func (s *server) handleRun(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("action")
	switch action {
	case "install", "uninstall", "upgrade":
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "action 只能是 install / uninstall / upgrade"})
		return
	}

	ids := map[string]bool{}
	var idList []string
	for _, id := range strings.Split(r.URL.Query().Get("ids"), ",") {
		if id = strings.TrimSpace(id); id != "" && !ids[id] {
			ids[id] = true
			idList = append(idList, id)
		}
	}
	if len(ids) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "没有选择任何软件"})
		return
	}

	// sources 与 ids 一一对应（逗号分隔，缺省用主后端）。软件库里的软件不在清单里，
	// 需要靠它决定走 winget / npm / GitHub 哪个后端。
	var sources []string
	if raw := r.URL.Query().Get("sources"); raw != "" {
		sources = strings.Split(raw, ",")
	}

	if action == "upgrade" {
		s.runUpgrade(w, r, idList)
		return
	}

	filtered := s.selectPackages(idList, sources)

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "streaming unsupported"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	// 同一时刻只允许一批。并发的第二个请求以前会静默排队——实测两个请求
	// 一个 20 秒、一个 40 秒，第二个界面停在「进行中…」却没有任何反馈。
	// 现在直接告诉它「有活在跑」，比让它干等强。必须在写 SSE 头之前判断，
	// 否则只能把 409 塞进已经开头的流里。
	if !s.mu.TryLock() {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "另一批安装/卸载正在进行，等它结束后再试"})
		return
	}
	defer s.mu.Unlock()

	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	eng := s.newEngine(action)
	eng.OnProgress(func(index, total int, res engine.Result) {
		sse(w, flusher, "progress", map[string]any{
			"index":       index,
			"total":       total,
			"id":          res.Package.ID,
			"status":      string(res.Status),
			"error":       firstLine(res.Error),
			"duration_ms": res.Duration.Milliseconds(),
		})
	})

	sse(w, flusher, "start", map[string]any{"action": action, "total": len(filtered.Packages)})

	// 安装/卸载不能跟着 HTTP 请求的生命周期走。
	//
	// 之前用的是 r.Context()：用户一刷新或关掉页面，连接断开、上下文取消，
	// 正在装的软件会被打断在半装状态——而界面自己还写着「请先不要关掉这个页面」，
	// 等于把可靠性推给用户。改成脱离取消的上下文，页面只是订阅者。
	runCtx := context.WithoutCancel(r.Context())

	var summary *engine.Summary
	var runErr error
	if action == "install" {
		summary, runErr = eng.Install(runCtx, filtered)
	} else {
		summary, runErr = eng.Uninstall(runCtx, filtered)
	}
	// 装卸改变了本机已安装状态，清掉缓存让下一次 /api/status 反映真实变化。
	// 否则切页时 60 秒内还会显示旧状态（刚装好的显示「未安装」）。
	s.invalidateStatusCache()

	if runErr != nil && summary == nil {
		sse(w, flusher, "done", map[string]any{"error": runErr.Error()})
		return
	}
	// Look again before reporting: the package manager can say "done" for
	// something that did not land, and the window is where the user would
	// otherwise believe it.
	var verifyPayload map[string]any
	if rep, verr := verify.Installed(runCtx, s.opts.Backend, summary); verr == nil && rep != nil {
		verifyPayload = map[string]any{
			"checked":    rep.Checked,
			"confirmed":  rep.Confirmed,
			"suspicious": rep.Suspicious,
		}
	}

	sse(w, flusher, "done", map[string]any{
		"total":       summary.Total,
		"succeeded":   summary.Succeeded,
		"skipped":     summary.Skipped,
		"failed":      summary.Failed,
		"needsReboot": summary.NeedsReboot,
		"failedIds":   summary.FailedIDs(),
		"verify":      verifyPayload,
		"duration":    humanDuration(summary.Duration),
	})
}

// sse writes one Server-Sent Event and flushes it.
func sse(w http.ResponseWriter, f http.Flusher, event string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	f.Flush()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// humanDuration renders a duration the way the rest of the interface talks:
// Chinese units, no Go shorthand like "1m2.5s".
func humanDuration(d time.Duration) string {
	secs := d.Seconds()
	switch {
	case secs < 1:
		return "不到 1 秒"
	case secs < 60:
		return fmt.Sprintf("%.1f 秒", secs)
	default:
		return fmt.Sprintf("%d 分 %d 秒", int(secs)/60, int(secs)%60)
	}
}
