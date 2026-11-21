package gui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// postImport 直接命中导入处理器，省去起完整 server 的开销。
func postImport(t *testing.T, srv *server, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.handleToollistImport(rec, httptest.NewRequest(http.MethodPost, "/api/toollist/import", bytes.NewReader([]byte(body))))
	return rec
}

// validImportYAML 是一份能通过 toollist.Validate 的最小清单。
const validImportYAML = "id: valid-import\n" +
	"title: 合法清单\n" +
	"audience: 测试用户\n" +
	"items:\n" +
	"  - name: Keka\n" +
	"    brew: keka\n" +
	"    role: 解压\n" +
	"    why: 免费开源\n" +
	"    license: oss\n" +
	"    category: 文件\n" +
	"    verified_at: \"2024-06-01\"\n" +
	"    sources: [\"https://example.com/keka\"]\n" +
	"    maintenance: active\n" +
	"    privacy: local-only\n"

// TestImportRejectsEmptyCatalog 空清单不得进入 UI。
func TestImportRejectsEmptyCatalog(t *testing.T) {
	srv := &server{}
	rec := postImport(t, srv, "id: empty-import\ntitle: 空清单\naudience: 测试用户\nitems: []\n")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("空清单导入 status = %d, want 400 (body=%s)", rec.Code, rec.Body.String())
	}
	var out struct {
		Error    string `json:"error"`
		Problems []struct {
			Where string `json:"where"`
			Msg   string `json:"msg"`
		} `json:"problems"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("响应不是合法 JSON: %v (%s)", err, rec.Body.String())
	}
	if out.Error != "清单校验未通过" {
		t.Errorf("error = %q, want 清单校验未通过", out.Error)
	}
	if len(out.Problems) == 0 {
		t.Fatalf("响应缺少 problems: %s", rec.Body.String())
	}
	if !strings.Contains(out.Problems[0].Where, "catalog") {
		t.Errorf("problems[0].where = %q, 应指出 catalog 级问题", out.Problems[0].Where)
	}
	if _, ok := srv.imported["empty-import"]; ok {
		t.Error("校验失败的清单不应被保存")
	}
}

// TestImportRejectsBadFields 坏字段（非法 license、缺 sources）不得进入 UI。
func TestImportRejectsBadFields(t *testing.T) {
	srv := &server{}
	body := "id: bad-import\n" +
		"title: 坏清单\n" +
		"audience: 测试用户\n" +
		"items:\n" +
		"  - name: Foo\n" +
		"    brew: foo\n" +
		"    role: 工具\n" +
		"    why: w\n" +
		"    license: proprietary\n" +
		"    category: 效率\n" +
		"    verified_at: \"2024-06-01\"\n"
	rec := postImport(t, srv, body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("坏字段导入 status = %d, want 400 (body=%s)", rec.Code, rec.Body.String())
	}
	var out struct {
		Problems []struct {
			Where string `json:"where"`
			Msg   string `json:"msg"`
		} `json:"problems"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("响应不是合法 JSON: %v (%s)", err, rec.Body.String())
	}
	var sawLicense, sawSources bool
	for _, p := range out.Problems {
		if strings.Contains(p.Where, "items[0]") && strings.Contains(p.Msg, "license") {
			sawLicense = true
		}
		if strings.Contains(p.Msg, "sources") {
			sawSources = true
		}
	}
	if !sawLicense {
		t.Errorf("problems 未指出非法 license: %s", rec.Body.String())
	}
	if !sawSources {
		t.Errorf("problems 未指出缺少 sources: %s", rec.Body.String())
	}
	if _, ok := srv.imported["bad-import"]; ok {
		t.Error("校验失败的清单不应被保存")
	}
}

// TestImportValidCatalogStillOK 合法清单照旧 200，且返回字段不变。
func TestImportValidCatalogStillOK(t *testing.T) {
	srv := &server{}
	rec := postImport(t, srv, validImportYAML)
	if rec.Code != http.StatusOK {
		t.Fatalf("合法清单导入 status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	var out struct {
		ID           string `json:"id"`
		Title        string `json:"title"`
		Items        int    `json:"items"`
		Equivalences int    `json:"equivalences"`
		Imported     bool   `json:"imported"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("响应不是合法 JSON: %v (%s)", err, rec.Body.String())
	}
	if out.ID != "valid-import" || out.Title != "合法清单" || out.Items != 1 || !out.Imported {
		t.Errorf("导入响应字段异常: %+v", out)
	}
	if _, ok := srv.imported["valid-import"]; !ok {
		t.Error("合法清单应被保存到会话")
	}
}
