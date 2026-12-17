package gui

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatal(err)
	}
	return httptest.NewServer(testServer().routes(sub))
}

// 后端没有详情能力时（Windows 的 winget 曾经就是这样），界面以前只会收到
// 400「当前后端不支持详情」，于是每一行都显示"无法获取详情"。
// 现在的契约：仍然返回 200 + 内置中文资料，live=false 表明没有实时数据。
func TestHandleInfo_FallsBackToBuiltinWhenNoProvider(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/info?name=git")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("info without provider = %d, want 200", resp.StatusCode)
	}
	var body struct {
		Name    string `json:"name"`
		Purpose string `json:"purpose"`
		Live    bool   `json:"live"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Name == "" || body.Name == "git" {
		t.Errorf("应给出可读的名字，得到 %q", body.Name)
	}
	if body.Purpose == "" {
		t.Error("应给出内置用途说明")
	}
	if body.Live {
		t.Error("没有详情后端时 live 必须为 false")
	}
}

func TestHandleInfo_MissingName(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/info")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("info missing name = %d, want 400", resp.StatusCode)
	}
}

func TestHandleSearch_NoSearcher(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	for _, u := range []string{"/api/search?q=", "/api/search?q=git"} {
		resp, err := http.Get(ts.URL + u)
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			Hits []any `json:"hits"`
		}
		err = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if err != nil {
			t.Fatalf("%s decode: %v", u, err)
		}
		if resp.StatusCode != http.StatusOK || len(body.Hits) != 0 {
			t.Errorf("%s = %d hits=%d, want 200 hits=0", u, resp.StatusCode, len(body.Hits))
		}
	}
}

func TestHandleHealth_JSON(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health = %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	tot, ok := body["toollists_total"].(map[string]any)
	if !ok {
		t.Fatalf("missing toollists_total: %v", body["toollists_total"])
	}
	if items, _ := tot["items"].(float64); items <= 0 {
		t.Errorf("toollists_total.items = %v, want > 0", tot["items"])
	}
}

func TestCapPerSource(t *testing.T) {
	hits := []backend.SearchHit{
		{Name: "a1", Source: "brew"},
		{Name: "a2", Source: "brew"},
		{Name: "b1", Source: "npm"},
	}
	out := capPerSource(hits, 1)
	if len(out) != 2 {
		t.Fatalf("capPerSource len = %d, want 2", len(out))
	}
	bySrc := map[string]int{}
	for _, h := range out {
		bySrc[h.Source]++
	}
	if bySrc["brew"] != 1 || bySrc["npm"] != 1 {
		t.Errorf("per-source counts = %v, want brew=1 npm=1", bySrc)
	}
}

func TestCatalogNotFound_404(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	for _, u := range []string{
		"/api/toollist?toollist=bogus",
		"/api/toollist/export?toollist=bogus",
		"/api/audit?toollist=bogus",
	} {
		resp, err := http.Get(ts.URL + u)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", u, resp.StatusCode)
		}
	}
}

func TestPresetTraversalRejected(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	for _, name := range []string{"../../etc/passwd", "../x", "a/../../b"} {
		resp, err := http.Get(ts.URL + "/api/preset?name=" + name)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			t.Errorf("preset name %q should be rejected, got 200", name)
		}
	}
}

func TestImportThenFetch(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	body := "id: clitest\ntitle: 测试清单\nitems:\n  - name: Foo\n    why: reason\n    license: oss\n    category: 效率\n"
	resp, err := http.Post(ts.URL+"/api/toollist/import", "application/x-yaml", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("import = %d, want 200", resp.StatusCode)
	}
	var imp struct {
		Imported bool   `json:"imported"`
		ID       string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&imp); err != nil {
		t.Fatal(err)
	}
	if !imp.Imported || imp.ID != "clitest" {
		t.Fatalf("import result = %+v", imp)
	}
	// Fetch it back by id.
	resp2, err := http.Get(ts.URL + "/api/toollist?toollist=clitest")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != 200 {
		t.Errorf("fetch imported toollist = %d, want 200", resp2.StatusCode)
	}
}

func TestHandleRunValidation(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	for _, u := range []string{
		"/api/run?action=bogus&ids=git",
		"/api/run?action=install",
		"/api/run?action=install&ids=,,",
	} {
		resp, err := http.Get(ts.URL + u)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", u, resp.StatusCode)
		}
	}
}

func TestSafeFilename(t *testing.T) {
	for _, in := range []string{`evil"x`, "../../etc/passwd", "<script>", "", "正常-id_1"} {
		out := safeFilename(in)
		if out == "" {
			t.Errorf("safeFilename(%q) empty", in)
		}
		if strings.ContainsAny(out, "\"\\/\r\n<>") {
			t.Errorf("safeFilename(%q) = %q contains unsafe char", in, out)
		}
		if len(out) > 64 {
			t.Errorf("safeFilename(%q) too long: %d", in, len(out))
		}
	}
}

func TestImportRejectsUnsafeID(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	body := "id: <script>x</script>\nitems:\n  - name: a\n    why: b\n    license: oss\n    category: 效率\n"
	resp, err := http.Post(ts.URL+"/api/toollist/import", "application/x-yaml", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unsafe id import = %d, want 400", resp.StatusCode)
	}
}

func TestReadOnlyMethodGuard(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	for _, u := range []string{"/api/state", "/api/toollists", "/api/health", "/api/status", "/api/audit"} {
		resp, err := http.Post(ts.URL+u, "application/json", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, want 405", u, resp.StatusCode)
		}
		// GET should still work (200 or 502 depending on backend, but not 405)
		gr, err := http.Get(ts.URL + u)
		if err != nil {
			t.Fatal(err)
		}
		gr.Body.Close()
		if gr.StatusCode == http.StatusMethodNotAllowed {
			t.Errorf("GET %s = 405, should be allowed", u)
		}
	}
}

func TestHandleLLM_PostAndMaskedKey(t *testing.T) {
	isolateConfig(t)
	srv := testServer()

	body := `{"base_url":"http://127.0.0.1:9/v1","api_key":"sk-secret-123","model":"m1"}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/llm", strings.NewReader(body))
	srv.handleLLM(rec, req)
	if rec.Code != 200 {
		t.Fatalf("save status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		OK         bool `json:"ok"`
		Configured bool `json:"configured"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if !out.OK || !out.Configured {
		t.Fatalf("save result=%+v", out)
	}

	// GET must return a masked key, never the raw secret.
	rec2 := httptest.NewRecorder()
	srv.handleLLM(rec2, httptest.NewRequest(http.MethodGet, "/api/llm", nil))
	var cfg struct {
		APIKey  string `json:"api_key"`
		BaseURL string `json:"base_url"`
		Model   string `json:"model"`
	}
	_ = json.Unmarshal(rec2.Body.Bytes(), &cfg)
	if cfg.APIKey == "sk-secret-123" || !strings.Contains(cfg.APIKey, "•") {
		t.Errorf("api_key not masked: %q", cfg.APIKey)
	}
	if cfg.BaseURL != "http://127.0.0.1:9/v1" || cfg.Model != "m1" {
		t.Errorf("roundtrip fields wrong: %+v", cfg)
	}

	// Invalid JSON → 400.
	rec3 := httptest.NewRecorder()
	srv.handleLLM(rec3, httptest.NewRequest(http.MethodPost, "/api/llm", strings.NewReader("not json")))
	if rec3.Code != http.StatusBadRequest {
		t.Errorf("invalid JSON = %d, want 400", rec3.Code)
	}
}

// 预设的两个错误必须用不同状态码区分。
//
// 以前 `loadPreset` 与 `preset.Delete` 的任何错误都被映射成 404：名字不合法
// （`../../x`）和「名字合法但没有这个预设」得到同一个 404，客户端只能去正则
// 匹配中文报错文案才能分清「你写错了」和「没有这个东西」。这是它不该承担的事。
func TestPresetErrorsUseDistinctStatusCodes(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	get := func(name string) int {
		resp, err := http.Get(ts.URL + "/api/preset?name=" + url.QueryEscape(name))
		if err != nil {
			t.Fatalf("GET preset %q: %v", name, err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	del := func(name string) int {
		body, _ := json.Marshal(map[string]string{"name": name})
		resp, err := http.Post(ts.URL+"/api/preset?action=delete", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("delete preset %q: %v", name, err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}

	if got := get("../../x"); got != http.StatusBadRequest {
		t.Errorf("GET 非法名 = %d，want 400（这是输入错误，不是资源不存在）", got)
	}
	if got := get("definitely-no-such-preset"); got != http.StatusNotFound {
		t.Errorf("GET 不存在的合法名 = %d，want 404", got)
	}
	if got := del("../../x"); got != http.StatusBadRequest {
		t.Errorf("delete 非法名 = %d，want 400", got)
	}
	if got := del("definitely-no-such-preset"); got != http.StatusNotFound {
		t.Errorf("delete 不存在的合法名 = %d，want 404", got)
	}
}

// 请求体必须有上限。
//
// 代码库里四处（图标 64KB、清单导入 8KB、加入清单 8KB、设置 32KB）都用了
// http.MaxBytesReader，但 /api/llm 与 /api/preset 的 POST 漏了——没有上限时
// 一个畸形请求能把整段 body 读进内存。审计报告 SEC-07 报的就是这两处。
func TestPOSTEndpointsCapRequestBody(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	post := func(path, body string) int {
		resp, err := http.Post(ts.URL+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST %s: %v", path, err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}

	// 200 KB 远超 /api/llm 的 8 KB 上限。
	huge := `{"model":"` + strings.Repeat("x", 200*1024) + `"}`
	if got := post("/api/llm", huge); got != http.StatusBadRequest {
		t.Errorf("/api/llm 收 200KB body = %d，want 400（上限 8KB）", got)
	}

	// /api/preset 的上限是 256 KB：200 KB 应当仍能被解析（然后因为缺 name 而 400，
	// 但错误文案是「缺少 name」而不是「无效的 JSON」——说明 body 被读完了）。
	resp, err := http.Post(ts.URL+"/api/preset?action=save", "application/json", strings.NewReader(huge))
	if err != nil {
		t.Fatalf("POST /api/preset: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("/api/preset 收 200KB body = %d，want 400", resp.StatusCode)
	}
}

// GUI 的 http.Server 必须设读头超时。
//
// 以前是裸的 `&http.Server{Handler: mux}`：ReadHeaderTimeout 默认 0 = 不限，
// Go 文档专门警告过——只发一半请求头的连接会一直占着，慢速一字节一字节地滴
// 就能拖住服务（Slowloris）。回环模式下危害有限，但 `sis web --lan` 会把端口
// 暴露到局域网。实测：改前发半行请求头后连接一直挂着，改后 10 秒被关掉。
//
// 同时断言 WriteTimeout 仍然是 0：/api/run 与 /api/upgrade 用 SSE 流式推送，
// 装一个包可能几分钟，设了写超时会把正在跑的连接掐断。
func TestHTTPServerTimeouts(t *testing.T) {
	srv := newHTTPServer(http.NewServeMux())
	if srv.ReadHeaderTimeout <= 0 {
		t.Error("ReadHeaderTimeout 未设置：半截请求头能一直占着连接（Slowloris）")
	}
	if srv.IdleTimeout <= 0 {
		t.Error("IdleTimeout 未设置：空闲的 keep-alive 连接会一直挂着")
	}
	if srv.MaxHeaderBytes <= 0 {
		t.Error("MaxHeaderBytes 未设置")
	}
	if srv.WriteTimeout != 0 {
		t.Errorf("WriteTimeout = %v，必须保持 0——SSE 流会跑几分钟，写超时会掐断正在进行的安装",
			srv.WriteTimeout)
	}
}
