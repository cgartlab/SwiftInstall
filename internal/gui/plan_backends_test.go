package gui

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// installedFake 是一个可控的假后端：installed 决定它怎么回答「装没装」。
type installedFake struct {
	name      string
	installed bool
}

func (f installedFake) Name() string  { return f.name }
func (f installedFake) Detect() error { return nil }

func (f installedFake) IsInstalled(context.Context, string) (bool, error) { return f.installed, nil }

func (f installedFake) Install(context.Context, string, backend.InstallOptions) (*backend.Output, error) {
	return &backend.Output{}, nil
}

func (f installedFake) Uninstall(context.Context, string) (*backend.Output, error) {
	return &backend.Output{}, nil
}

// 弹层由 /api/plan 生成，用户是看着那句「另有 N 项未安装，将跳过」才点确认的。
// 如果 /api/run 用的是另一套引擎（以前 plan 漏了 SetBackends），它会把这些
// npm / GitHub 来源的包真的卸掉——弹层说的和实际做的正好相反。
func TestPlanUsesSameBackendsAsRun(t *testing.T) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatal(err)
	}
	srv := &server{
		opts: Options{
			Manifest: &manifest.Manifest{},
			Source:   "test.yaml",
			Backend:  installedFake{name: "winget"},
		},
		// npm 后端可用，且认为这个包是装着的。
		extra: map[string]backend.Backend{"npm": installedFake{name: "npm", installed: true}},
	}

	rec := do(srv.routes(sub), http.MethodGet, "/api/plan?action=uninstall&ids=some-npm-pkg&sources=npm", "127.0.0.1:0", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/plan = %d, body=%s", rec.Code, rec.Body.String())
	}
	var plan struct {
		Items []struct {
			ID     string `json:"id"`
			Action string `json:"action"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &plan); err != nil {
		t.Fatalf("不是合法 JSON: %v", err)
	}
	if len(plan.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(plan.Items))
	}
	if plan.Items[0].Action != "uninstall" {
		t.Fatalf("计划里 action = %q，want uninstall —— "+
			"plan 与 run 用的后端不一致，弹层会承诺「跳过」而实际卸载",
			plan.Items[0].Action)
	}
}
