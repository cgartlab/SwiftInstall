package gui

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// 批量图标接口的输入契约。解析本身会走网络/本机提取，不在这里测；
// 这里只钉住「怎么拒绝坏输入」和「空输入不能炸」。
func TestHandleIconsContract(t *testing.T) {
	h, err := NewHandler(Options{})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	// GET 一律 405：图标是 POST 带数组的。
	rec := do(h, http.MethodGet, "/api/icons", "127.0.0.1:0", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/icons = %d，want 405", rec.Code)
	}

	// 坏 JSON → 400。
	rec = postJSONBody(h, "/api/icons", "{not json")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("坏 JSON = %d，want 400", rec.Code)
	}

	// 空列表 → 200 + 空对象（不发任何网络请求）。
	rec = postJSONBody(h, "/api/icons", `{"items":[]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("空列表 = %d，want 200（body=%s）", rec.Code, rec.Body.String())
	}
	var out struct {
		Icons map[string]any `json:"icons"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("响应不是合法 JSON: %v", err)
	}
	if out.Icons == nil {
		t.Error("响应里没有 icons 字段")
	}
	if len(out.Icons) != 0 {
		t.Errorf("空列表却返回了 %d 个图标", len(out.Icons))
	}

	// ID 为空的条目要被跳过，而不是把空 key 塞进结果。
	rec = postJSONBody(h, "/api/icons", `{"items":[{"id":"","name":"x"}]}`)
	if rec.Code != http.StatusOK {
		t.Errorf("空 ID 条目 = %d，want 200", rec.Code)
	}
	if strings.Contains(rec.Body.String(), `""`) {
		t.Errorf("空 ID 进了结果：%s", rec.Body.String())
	}
}
