package gui

import (
	"context"
	"net/http"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/log"
)

// handlePlan answers "what would this run actually do?" before the window starts
// it. The point is that the confirmation dialog can show the real work — which
// packages will change, which are already installed and will be skipped — rather
// than just a count.
//
// It builds exactly the same manifest and options as handleRun, so the plan
// shown and the run performed cannot drift apart.
func (s *server) handlePlan(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("action")
	if action != "install" && action != "uninstall" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "action 必须是 install 或 uninstall"})
		return
	}

	ids := map[string]bool{}
	for _, id := range strings.Split(r.URL.Query().Get("ids"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids[id] = true
		}
	}
	if len(ids) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "没有选中任何软件"})
		return
	}

	// 与 /api/run 用同一份选包逻辑：软件库里不在清单的软件也要有真实的安装计划。
	var idList []string
	for _, id := range strings.Split(r.URL.Query().Get("ids"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			idList = append(idList, id)
		}
	}
	var sources []string
	if raw := r.URL.Query().Get("sources"); raw != "" {
		sources = strings.Split(raw, ",")
	}
	filtered := s.selectPackages(idList, sources)

	// Same options as handleRun.
	eng := engine.New(s.opts.Backend, engine.Options{
		SkipExisting: action == "install" && s.opts.SkipExisting,
		Proxy:        s.opts.Proxy,
		RetryCount:   s.opts.RetryCount,
		RetryDelay:   s.opts.RetryDelay,
	})
	plan, err := eng.BuildPlan(context.Background(), filtered, action)
	if err != nil {
		logger.Warn("生成计划失败", "action", action, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	type item struct {
		ID        string `json:"id"`
		Category  string `json:"category,omitempty"`
		Action    string `json:"action"`
		Label     string `json:"label"`
		Installed bool   `json:"installed"`
		Optional  bool   `json:"optional"`
	}
	out := struct {
		Op      string `json:"op"`
		Total   int    `json:"total"`
		ToDo    int    `json:"toDo"`
		Skipped int    `json:"skipped"`
		Items   []item `json:"items"`
	}{Op: action, Total: plan.Total(), ToDo: plan.ToDo(), Skipped: plan.Skipped()}
	for _, it := range plan.Items {
		out.Items = append(out.Items, item{
			ID:        it.Package.ID,
			Category:  it.Package.Category,
			Action:    string(it.Action),
			Label:     it.Label(),
			Installed: it.Installed,
			Optional:  it.Package.Optional,
		})
	}
	logger.Info("生成计划", "op", action, "total", out.Total, "todo", out.ToDo, "skipped", out.Skipped)
	writeJSON(w, http.StatusOK, out)
}
