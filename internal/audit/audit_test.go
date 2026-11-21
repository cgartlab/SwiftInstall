package audit

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/toollist"
)

type fakeLister struct {
	apps []string
	err  error
}

func (f fakeLister) Installed(context.Context) ([]string, error) { return f.apps, f.err }

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Visual Studio Code.app": "visualstudiocode",
		"visual-studio-code":     "visualstudiocode",
		"CleanShot X":            "cleanshotx",
		"1Password":              "1password",
		"  Keka  ":               "keka",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func sampleCatalog() *toollist.Catalog {
	return &toollist.Catalog{
		ID:    "test",
		Title: "test toollist",
		Items: []toollist.Item{
			{Name: "IINA", Brew: "iina", License: "oss"},
			{Name: "Raycast", Brew: "raycast", License: "free"},
		},
		Equivalences: []toollist.Equivalence{
			{
				From: []string{"CleanShot X", "cleanshot"},
				To:   toollist.To{Name: "Capso", Brew: "lzhgus/tap/capso", License: "oss"},
				Why:  "open-source alternative",
			},
		},
	}
}

func TestRun_ReplaceAndKeep(t *testing.T) {
	l := fakeLister{apps: []string{"CleanShot X", "IINA"}}
	rep, err := Run(context.Background(), l, sampleCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Replaces) != 1 {
		t.Fatalf("want 1 replace, got %d", len(rep.Replaces))
	}
	if rep.Replaces[0].From != "CleanShot X" || rep.Replaces[0].Name != "Capso" {
		t.Errorf("unexpected replace: %+v", rep.Replaces[0])
	}
	if len(rep.Keeps) != 1 || rep.Keeps[0] != "IINA" {
		t.Errorf("want keeps=[IINA], got %v", rep.Keeps)
	}
	// Raycast not installed -> should be an "add"
	if len(rep.Adds) != 1 || rep.Adds[0].Name != "Raycast" {
		t.Errorf("want adds=[Raycast], got %v", rep.Adds)
	}
}

func TestRun_TargetAlreadyInstalledSuppressesReplace(t *testing.T) {
	l := fakeLister{apps: []string{"CleanShot X", "Capso"}}
	rep, err := Run(context.Background(), l, sampleCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Replaces) != 0 {
		t.Fatalf("expected no replace when target installed, got %+v", rep.Replaces)
	}
}

func TestRun_BrewTokenMatch(t *testing.T) {
	// Installed via brew token only (no .app name).
	l := fakeLister{apps: []string{"cleanshot"}}
	rep, err := Run(context.Background(), l, sampleCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Replaces) != 1 {
		t.Fatalf("brew token should match; got %+v", rep.Replaces)
	}
}

// 干净环境（没有任何应用、没有包管理器）下，数组字段必须输出 []，不能是 null。
func TestRunEmptyEnvironmentArrays(t *testing.T) {
	cat, err := toollist.LoadBuiltinNamed("essentials")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Run(context.Background(), SystemLister{Roots: []string{"/definitely/not/here"}}, cat)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"keeps", "replaces", "adds", "unmatched_sample"} {
		if string(raw[k]) == "null" {
			t.Errorf("%s 输出为 null，应为 []（JSON: %s）", k, raw[k])
		}
	}
}

// 体检建议必须带官网：用户要能核对"换成的是什么"。
func TestRunRecommendationsCarryHomepage(t *testing.T) {
	cat := &toollist.Catalog{
		ID: "t", Title: "T", Platform: toollist.PlatformMacOS,
		Items: []toollist.Item{
			{Name: "Widget", Brew: "widget", License: "oss", Homepage: "https://widget.example/"},
		},
		Equivalences: []toollist.Equivalence{{
			From: []string{"Paid Tool"},
			To:   toollist.To{Name: "Widget2", Brew: "widget2", License: "oss", Homepage: "https://widget2.example/"},
		}},
	}
	rep, err := Run(context.Background(), SystemLister{Roots: []string{"/definitely/not/here"}}, cat)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Adds) != 1 || rep.Adds[0].Homepage != "https://widget.example/" {
		t.Fatalf("adds homepage 缺失: %+v", rep.Adds)
	}
}

// replaces 的官网必须取"换成的那个软件"（to.homepage），不能取被替换软件的官网。
func TestRunReplacesCarryTargetHomepage(t *testing.T) {
	cat := &toollist.Catalog{
		ID: "t", Title: "T", Platform: toollist.PlatformMacOS,
		Equivalences: []toollist.Equivalence{{
			From:     []string{"Paid Tool"},
			FromRole: "视频剪辑",
			To:       toollist.To{Name: "Free Tool", Brew: "free-tool", License: "oss", Homepage: "https://free-tool.example/"},
			Why:      "免费够用", VerifiedAt: "2026-11-21",
		}},
	}
	rep, err := Run(context.Background(), fakeLister{apps: []string{"Paid Tool"}}, cat)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Replaces) != 1 {
		t.Fatalf("replaces = %d, want 1", len(rep.Replaces))
	}
	if got := rep.Replaces[0].Homepage; got != "https://free-tool.example/" {
		t.Fatalf("replaces homepage = %q, want to.homepage", got)
	}
	if got := rep.Replaces[0].Role; got != "视频剪辑" {
		t.Fatalf("replaces role = %q, want from_role", got)
	}
}
