package gui

import (
	"encoding/json"
	"net/http"
	"testing"
)

type planResponse struct {
	Op      string `json:"op"`
	Total   int    `json:"total"`
	ToDo    int    `json:"toDo"`
	Skipped int    `json:"skipped"`
	Items   []struct {
		ID        string `json:"id"`
		Action    string `json:"action"`
		Label     string `json:"label"`
		Installed bool   `json:"installed"`
	} `json:"items"`
}

func getPlan(t *testing.T, url string) planResponse {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var out planResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

// TestPlanTellsTheWindowWhatWillHappen is the contract the confirmation dialog
// depends on: which packages change, which are skipped, and in what language.
func TestPlanTellsTheWindowWhatWillHappen(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	// testServer's fake backend reports "git" as installed.
	p := getPlan(t, ts.URL+"/api/plan?action=install&ids=git,figma")
	if p.Op != "install" || p.Total != 2 {
		t.Fatalf("plan = %+v", p)
	}
	// SkipExisting is off here, so an installed package is reinstalled rather
	// than skipped: both change the system.
	if p.ToDo != 2 || p.Skipped != 0 {
		t.Errorf("toDo/skipped = %d/%d, want 2/0", p.ToDo, p.Skipped)
	}
	byID := map[string]string{}
	labels := map[string]string{}
	for _, it := range p.Items {
		byID[it.ID] = it.Action
		labels[it.ID] = it.Label
	}
	if byID["git"] != "install" || byID["figma"] != "install" {
		t.Errorf("actions = %v", byID)
	}
	// An install over an existing copy says so; a fresh one does not.
	if labels["git"] != "重新安装" || labels["figma"] != "安装" {
		t.Errorf("labels = %v", labels)
	}
}

func TestPlanForUninstall(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	p := getPlan(t, ts.URL+"/api/plan?action=uninstall&ids=git,figma")
	if p.ToDo != 1 || p.Skipped != 1 {
		t.Errorf("toDo/skipped = %d/%d, want 1/1 (only git is installed)", p.ToDo, p.Skipped)
	}
	for _, it := range p.Items {
		if it.ID == "figma" && it.Action != "absent" {
			t.Errorf("figma action = %q, want absent", it.Action)
		}
	}
}

func TestPlanRejectsBadInput(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	for _, url := range []string{
		ts.URL + "/api/plan?action=frobnicate&ids=git",
		ts.URL + "/api/plan?action=install&ids=",
		ts.URL + "/api/plan?action=install",
	} {
		resp, err := http.Get(url)
		if err != nil {
			t.Fatalf("GET %s: %v", url, err)
		}
		code := resp.StatusCode
		resp.Body.Close()
		if code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", url, code)
		}
	}
}

// 清单外的 ID 必须能出计划。
//
// 软件库里直接安装的软件本来就不在清单里。计划里把它丢掉、而 /api/run 又照样
// 执行，弹层就是在承诺一件与实际要做的事不一样的事情——AGENTS.md 里那条
// 「/api/plan 与 /api/run 必须构建同一份 manifest」说的正是这个。
// 这个测试以前断言的是相反的契约（清单外的 ID 被丢弃），那是软件库还不存在时
// 的取舍：当时唯一的入口是清单，清单外的 ID 只可能来自手改 URL。
func TestPlanIncludesPackagesOutsideTheManifest(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	p := getPlan(t, ts.URL+"/api/plan?action=install&ids=git,not-in-manifest")
	if p.Total != 2 {
		t.Errorf("total = %d, want 2（清单内 1 项 + 清单外 1 项都要有计划）", p.Total)
	}
}
