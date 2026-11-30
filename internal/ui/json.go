package ui

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cgartlab/SwiftInstall/internal/engine"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// JSONRenderer outputs results as structured JSON to stdout.
// Designed for piping to other tools (jq, scripts, etc.).
//
// One document per invocation: a dry run prints the plan, a real run prints the
// summary. Emitting both would make the output unparseable by the tools this
// mode exists for.
type JSONRenderer struct {
	printedPlan bool
}

func NewJSONRenderer() *JSONRenderer { return &JSONRenderer{} }

func (j *JSONRenderer) Plan(p *engine.Plan) {
	if p == nil || !p.DryRun {
		return
	}
	type jsonItem struct {
		ID        string `json:"id"`
		Category  string `json:"category,omitempty"`
		Action    string `json:"action"`
		Installed bool   `json:"installed"`
		Optional  bool   `json:"optional,omitempty"`
	}
	type jsonPlan struct {
		Op      string     `json:"op"`
		Source  string     `json:"source"`
		DryRun  bool       `json:"dryRun"`
		Total   int        `json:"total"`
		ToDo    int        `json:"todo"`
		Skipped int        `json:"skipped"`
		Items   []jsonItem `json:"items"`
	}
	out := jsonPlan{
		Op:      p.Op,
		Source:  p.Source,
		DryRun:  p.DryRun,
		Total:   p.Total(),
		ToDo:    p.ToDo(),
		Skipped: p.Skipped(),
		Items:   make([]jsonItem, 0, len(p.Items)),
	}
	for _, it := range p.Items {
		out.Items = append(out.Items, jsonItem{
			ID:        it.Package.ID,
			Category:  it.Package.Category,
			Action:    string(it.Action),
			Installed: it.Installed,
			Optional:  it.Package.Optional,
		})
	}
	j.emit(out)
	j.printedPlan = true
}

func (j *JSONRenderer) Header(total int, source string, action string) {
	// No header in JSON mode — all output is in Plan/Summary
}

func (j *JSONRenderer) Progress(index int, total int, pkg manifest.Package, result engine.Result) {
	// No incremental output in JSON mode — all output is in Summary
}

func (j *JSONRenderer) Activity(pkg manifest.Package, line string) {
	// Interleaving live activity with a single JSON document would break it.
}

func (j *JSONRenderer) Summary(summary *engine.Summary) {
	// A dry run already printed the plan; its "summary" is that the plan exists.
	if summary == nil || j.printedPlan {
		return
	}

	type jsonResult struct {
		ID       string `json:"id"`
		Category string `json:"category,omitempty"`
		Status   string `json:"status"`
		Error    string `json:"error,omitempty"`
		Duration string `json:"duration,omitempty"`
	}

	type jsonSummary struct {
		Total       int          `json:"total"`
		Succeeded   int          `json:"succeeded"`
		Skipped     int          `json:"skipped"`
		Failed      int          `json:"failed"`
		NeedsReboot int          `json:"needsReboot"`
		Duration    string       `json:"duration"`
		Results     []jsonResult `json:"results"`
	}

	out := jsonSummary{
		Total:       summary.Total,
		Succeeded:   summary.Succeeded,
		Skipped:     summary.Skipped,
		Failed:      summary.Failed,
		NeedsReboot: summary.NeedsReboot,
		Duration:    fmt.Sprintf("%.1fs", summary.Duration.Seconds()),
		Results:     make([]jsonResult, 0, len(summary.Results)),
	}

	for _, r := range summary.Results {
		out.Results = append(out.Results, jsonResult{
			ID:       r.Package.ID,
			Category: r.Package.Category,
			Status:   string(r.Status),
			Error:    r.Error,
			Duration: fmt.Sprintf("%.1fs", r.Duration.Seconds()),
		})
	}

	j.emit(out)
}

func (j *JSONRenderer) emit(v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to marshal JSON: %v\n", err)
		return
	}
	fmt.Println(string(data))
}
