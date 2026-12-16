package gui

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// 没有包管理器的机器（Linux，或没装 winget 的精简版 Windows）上，界面仍然要
// 能打开：清单、体检、软件介绍都不依赖包管理器。以前 GUI 启动路径拿不到后端
// 就直接失败，`sis web` 连页面都打不开，而 README 恰恰把它推荐给 WSL 和服务器。
func TestUnsupportedBackendStillServesUI(t *testing.T) {
	h, err := NewHandler(Options{
		Manifest: &manifest.Manifest{Packages: []manifest.Package{{ID: "git", Category: "Dev"}}},
		Source:   "test.yaml",
		Backend:  backend.Unsupported{Reason: "当前平台 (linux) 暂不支持"},
	})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	state := do(h, http.MethodGet, "/api/state", "127.0.0.1:0", nil)
	if state.Code != http.StatusOK {
		t.Fatalf("/api/state = %d, want 200", state.Code)
	}
	var st struct {
		Backend  string `json:"backend"`
		Packages []any  `json:"packages"`
	}
	if err := json.Unmarshal(state.Body.Bytes(), &st); err != nil {
		t.Fatalf("/api/state 不是合法 JSON: %v", err)
	}
	if st.Backend != "unsupported" {
		t.Errorf("backend = %q, want unsupported", st.Backend)
	}
	if len(st.Packages) != 1 {
		t.Errorf("packages = %d, want 1", len(st.Packages))
	}

	// 状态页要能渲染：空表 + 一句原因，而不是 502 让整页变成红条。
	status := do(h, http.MethodGet, "/api/status", "127.0.0.1:0", nil)
	if status.Code != http.StatusOK {
		t.Fatalf("/api/status = %d, want 200（body=%s）", status.Code, status.Body.String())
	}
	var sp struct {
		Installed map[string]bool `json:"installed"`
		Note      string          `json:"note"`
	}
	if err := json.Unmarshal(status.Body.Bytes(), &sp); err != nil {
		t.Fatalf("/api/status 不是合法 JSON: %v", err)
	}
	if sp.Note == "" {
		t.Error("note 为空：用户不知道这台机器为什么装不了")
	}
	if len(sp.Installed) != 0 {
		t.Errorf("installed = %v, want empty", sp.Installed)
	}

	// 计划页要给出「装不了」的原因，而不是 panic。
	plan := do(h, http.MethodGet, "/api/plan?action=install&ids=git", "127.0.0.1:0", nil)
	if plan.Code >= 500 {
		t.Fatalf("/api/plan = %d, want < 500（body=%s）", plan.Code, plan.Body.String())
	}
}

// 真正发起安装时必须给出可读的失败，而不是空响应或 panic。
func TestUnsupportedBackendRunFailsClearly(t *testing.T) {
	h, err := NewHandler(Options{
		Manifest: &manifest.Manifest{Packages: []manifest.Package{{ID: "git", Category: "Dev"}}},
		Source:   "test.yaml",
		Backend:  backend.Unsupported{Reason: "当前平台 (linux) 暂不支持"},
	})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	rec := do(h, http.MethodGet, "/api/run?action=install&ids=git", "127.0.0.1:0", nil)
	if rec.Code >= 500 {
		t.Fatalf("/api/run = %d, want < 500", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "暂不支持") && !strings.Contains(body, "failed") {
		t.Fatalf("安装失败没有说明原因：%s", body)
	}
}
