package toollist

import (
	"strings"
	"testing"
	"time"
)

// validCatalog 在内存里构造一份完全合规的清单，测试只修改需要验证的那一处。
func validCatalog() *Catalog {
	return &Catalog{
		ID:       "test-catalog",
		Title:    "测试清单",
		Audience: "测试读者",
		Platform: "any",
		Items: []Item{{
			Name:           "Raycast",
			Brew:           "raycast",
			Role:           "启动器",
			Category:       "效率",
			License:        "free",
			FreeTierEnough: true,
			Why:            "免费版已覆盖启动器与剪贴板历史",
			VerifiedAt:     "2020-01-02",
			Sources:        []string{"https://example.com/raycast"},
			Maintenance:    "active",
			Privacy:        "local-only",
		}},
		Equivalences: []Equivalence{{
			From:           []string{"Alfred"},
			To:             To{Name: "Raycast", License: "free"},
			Why:            "免费版够用",
			VerifiedAt:     "2020-01-02",
			Sources:        []string{"https://example.com/alfred"},
			FreeTierEnough: true,
		}},
	}
}

func hasProblem(ps []Problem, substr string) bool {
	for _, p := range ps {
		if strings.Contains(p.Where, substr) || strings.Contains(p.Msg, substr) {
			return true
		}
	}
	return false
}

func TestValidateValidCatalog(t *testing.T) {
	if ps := Validate(validCatalog()); len(ps) != 0 {
		t.Fatalf("合规清单不应有问题，got %v", ps)
	}
}

func TestValidateNilCatalog(t *testing.T) {
	if ps := Validate(nil); len(ps) == 0 {
		t.Fatal("nil 清单应当报错")
	}
}

func TestValidateCatalogFields(t *testing.T) {
	c := validCatalog()
	c.ID, c.Title, c.Audience, c.Platform = "", "", "", "linux"
	c.Items = nil
	ps := Validate(c)
	for _, want := range []string{"缺少 id", "缺少 title", "缺少 audience", "platform", "items 不能为空"} {
		if !hasProblem(ps, want) {
			t.Errorf("缺少问题 %q，got %v", want, ps)
		}
	}
}

func TestValidateMissingSources(t *testing.T) {
	c := validCatalog()
	c.Items[0].Sources = nil
	ps := Validate(c)
	if !hasProblem(ps, "sources") {
		t.Fatalf("缺 sources 应当报错，got %v", ps)
	}
}

func TestValidateBadSourceURL(t *testing.T) {
	c := validCatalog()
	c.Items[0].Sources = []string{"https://example.com/ok", "example.com/no-scheme"}
	ps := Validate(c)
	if !hasProblem(ps, "sources[1]") {
		t.Fatalf("非 http(s) 来源应当报错，got %v", ps)
	}
}

func TestValidateInvalidLicense(t *testing.T) {
	c := validCatalog()
	c.Items[0].License = "freeware"
	ps := Validate(c)
	if !hasProblem(ps, "license") {
		t.Fatalf("非法 license 应当报错，got %v", ps)
	}
}

func TestValidateFutureVerifiedAt(t *testing.T) {
	c := validCatalog()
	future := time.Now().AddDate(1, 0, 0).Format(verifiedLayout)
	c.Items[0].VerifiedAt = future
	ps := Validate(c)
	if !hasProblem(ps, "未来日期") {
		t.Fatalf("未来日期应当报错，got %v", ps)
	}

	// 格式不对同样要拦下
	c.Items[0].VerifiedAt = "2020/01/02"
	if ps := Validate(c); !hasProblem(ps, "不是合法日期") {
		t.Fatalf("错误日期格式应当报错，got %v", ps)
	}
}

func TestValidateDuplicateItemName(t *testing.T) {
	c := validCatalog()
	dup := c.Items[0]
	dup.Why = "重复条目"
	// 大小写与空白不应帮助条目绕过重复检查
	dup.Name = "  raycast "
	c.Items = append(c.Items, dup)
	ps := Validate(c)
	if !hasProblem(ps, "items[1]") || !hasProblem(ps, "重复") {
		t.Fatalf("重复 name 应当报错，got %v", ps)
	}
}

func TestValidateFreemiumNeedsNote(t *testing.T) {
	c := validCatalog()
	c.Items[0].License = "freemium"
	c.Items[0].FreeTierEnough = false
	c.Items[0].VersionNote = ""
	if ps := Validate(c); !hasProblem(ps, "freemium") {
		t.Fatalf("freemium 无说明应当报错，got %v", ps)
	}

	// 补上付费墙说明即合规
	c.Items[0].VersionNote = "导出 1080p 以上需订阅"
	if ps := Validate(c); len(ps) != 0 {
		t.Fatalf("freemium 带 version_note 不应报错，got %v", ps)
	}

	// free_tier_enough 为 true 时无需 version_note
	c.Items[0].FreeTierEnough = true
	c.Items[0].VersionNote = ""
	if ps := Validate(c); len(ps) != 0 {
		t.Fatalf("free_tier_enough 为 true 时不应报错，got %v", ps)
	}
}

func TestValidatePlaybookNeedsDataFidelity(t *testing.T) {
	c := validCatalog()
	c.Equivalences[0].Playbook = &Playbook{
		Summary:    "从 Alfred 迁移到 Raycast",
		VerifiedAt: "2020-01-02",
		Steps: []Step{
			{Title: "导出", Detail: "导出 Alfred 配置", SourceURL: "https://example.com/alfred"},
			{Title: "导入", Detail: "在 Raycast 里重建快捷键", SourceURL: "https://example.com/raycast"},
		},
	}
	ps := Validate(c)
	if !hasProblem(ps, "data_fidelity") {
		t.Fatalf("playbook 缺 data_fidelity 应当报错，got %v", ps)
	}

	c.Equivalences[0].Playbook.DataFidelity = "快捷键需手动重建，剪贴板历史会丢失"
	if ps := Validate(c); len(ps) != 0 {
		t.Fatalf("补齐 data_fidelity 后不应报错，got %v", ps)
	}
}

func TestValidateEquivalenceFields(t *testing.T) {
	c := validCatalog()
	c.Equivalences[0].From = nil
	c.Equivalences[0].To = To{Name: "", License: "trial"}
	c.Equivalences[0].Why = ""
	c.Equivalences[0].VerifiedAt = "2020-13-40"
	ps := Validate(c)
	for _, want := range []string{"缺少 from", "缺少 to.name", "to.license", "缺少 why", "不是合法日期"} {
		if !hasProblem(ps, want) {
			t.Errorf("缺少问题 %q，got %v", want, ps)
		}
	}
}

func TestValidateMaintenanceAndPrivacy(t *testing.T) {
	r := validCatalog()
	r.Items[0].Maintenance = "active"
	r.Items[0].Privacy = "local-only"
	if ps := Validate(r); len(ps) != 0 {
		t.Fatalf("合法 maintenance/privacy 不应报错，got %v", ps)
	}

	// 存量内容已全部补齐，这两个字段现在是必填。
	r.Items[0].Maintenance, r.Items[0].Privacy = "", ""
	if ps := Validate(r); !hasProblem(ps, "maintenance") || !hasProblem(ps, "privacy") {
		t.Fatalf("空 maintenance/privacy 应当报错，got %v", ps)
	}

	r.Items[0].Maintenance = "dead"
	r.Items[0].Privacy = "everywhere"
	ps := Validate(r)
	if !hasProblem(ps, "maintenance") || !hasProblem(ps, "privacy") {
		t.Fatalf("非法 maintenance/privacy 应当报错，got %v", ps)
	}
}

func TestValidateWhereFormat(t *testing.T) {
	c := validCatalog()
	c.Items[0].Why = ""
	ps := Validate(c)
	if len(ps) != 1 {
		t.Fatalf("期望 1 个问题，got %v", ps)
	}
	if ps[0].Where != "items[0] Raycast" {
		t.Fatalf("Where 格式应为 `items[0] Raycast`，got %q", ps[0].Where)
	}
}

func TestValidateBuiltinCoversEveryEmbeddedCatalog(t *testing.T) {
	names, err := EmbeddedNames()
	if err != nil {
		t.Fatalf("EmbeddedNames: %v", err)
	}
	report := ValidateBuiltin()
	if len(report) == 0 {
		t.Fatal("ValidateBuiltin 返回空结果")
	}
	for _, n := range names {
		// 键默认是清单 id；万一某份清单解析失败，ValidateBuiltin 以文件名为键记录加载问题。
		key := strings.TrimSuffix(n, ".yaml")
		if c, err := LoadBuiltinNamed(n); err == nil {
			key = c.ID
		}
		if _, ok := report[key]; !ok {
			t.Errorf("ValidateBuiltin 缺少清单 %q（键：%v）", key, report)
		}
	}
}

// 同一清单内安装标识重复必须报错（QA 第八轮：改 VLC 为 Git.Git 仍报 0 问题）。
func TestValidateDuplicateInstallID(t *testing.T) {
	c := validCatalog()
	c.Items = append(c.Items, Item{
		Name: "Another", Role: "r", Category: "c", Why: "w",
		License: "oss", VerifiedAt: "2020-01-02", Sources: []string{"https://example.com"},
		Maintenance: "active", Privacy: "local-only",
		Brew: c.Items[0].Brew, Winget: c.Items[0].Winget,
	})
	ps := Validate(c)
	found := false
	for _, p := range ps {
		if strings.Contains(p.Msg, "重复") {
			found = true
		}
	}
	if !found {
		t.Fatalf("重复安装标识应当报错，got %v", ps)
	}
}

// Windows 清单的条目必须有 winget：否则在 Windows 上根本装不了。
func TestValidateWindowsRequiresWinget(t *testing.T) {
	cat := &Catalog{
		ID: "win", Title: "Windows", Audience: "a", Curator: "c",
		Updated: "2026-11", Platform: PlatformWindows,
		Items: []Item{{
			Name: "No Winget", Role: "r", Category: "c", License: "oss",
			Why: "w", VerifiedAt: "2026-11-21",
			Sources:     []string{"https://example.com"},
			Maintenance: "active", Privacy: "local-only",
		}},
	}
	problems := Validate(cat)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "winget") {
			found = true
		}
	}
	if !found {
		t.Fatalf("Windows 条目缺 winget 应报错，实际 problems=%+v", problems)
	}
}

// 官网字段：必填、https、不能指向第三方下载站。
func TestValidateHomepage(t *testing.T) {
	base := func(home string) *Catalog {
		return &Catalog{
			ID: "h", Title: "H", Audience: "a", Curator: "c",
			Updated: "2026-11", Platform: PlatformMacOS,
			Items: []Item{{
				Name: "X", Brew: "x", Role: "r", Category: "c", License: "oss",
				Why: "w", VerifiedAt: "2026-11-21", Homepage: home,
				Sources:     []string{"https://example.com"},
				Maintenance: "active", Privacy: "local-only",
			}},
			Equivalences: []Equivalence{{
				From: []string{"A"}, To: To{Name: "B", Brew: "b", License: "oss", Homepage: home},
				FreeTierEnough: true, Why: "w", VerifiedAt: "2026-11-21",
				Sources: []string{"https://example.com"},
			}},
		}
	}
	cases := []struct {
		name string
		home string
		want string // 期望命中的问题片段，空表示应通过
	}{
		{"合法 https", "https://example.org/", ""},
		// 通用校验允许缺失（用户导入的清单不应被阻塞）；内置清单的覆盖由
		// TestBuiltinHomepageCoverage 强制。
		{"缺失（通用校验放行）", "", ""},
		{"http", "http://example.org/", "必须用 https"},
		{"第三方下载站", "https://www.macupdate.com/app/x", "第三方下载站"},
		{"带凭据", "https://user:pass@example.org/", "不能带用户名"},
	}
	for _, c := range cases {
		problems := Validate(base(c.home))
		got := ""
		for _, p := range problems {
			if c.want != "" && strings.Contains(p.Msg, c.want) {
				got = c.want
			}
		}
		if c.want == "" {
			if len(problems) != 0 {
				t.Errorf("%s: 不应有问题，got %+v", c.name, problems)
			}
		} else if got == "" {
			t.Errorf("%s: 未报出 %q，problems=%+v", c.name, c.want, problems)
		}
	}
}

func TestValidateKind(t *testing.T) {
	base := func(kind string) *Catalog {
		return &Catalog{
			ID: "t", Title: "T", Audience: "A", Curator: "C", Updated: "2026-11-21",
			Standard: []string{"free-or-oss"}, Platform: PlatformMacOS,
			Items: []Item{{
				Name: "X", Brew: "x", Kind: kind, Role: "r", Category: "c",
				License: "oss", FreeTierEnough: true, Why: "w", Maintenance: "active", Privacy: "local-only",
				VerifiedAt: "2026-11-21", Sources: []string{"https://example.com"},
			}},
		}
	}
	if issues := Validate(base("cask")); len(issues) != 0 {
		t.Fatalf("合法 kind 被拒: %+v", issues)
	}
	if issues := Validate(base("gui")); len(issues) == 0 {
		t.Fatal("非法 kind 应报错")
	}
}
