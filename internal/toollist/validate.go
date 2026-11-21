package toollist

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Problem 是一条校验问题。Where 指明出问题的位置（形如 `items[3] DaVinci Resolve`），
// Msg 说明具体哪里不合规。
type Problem struct {
	Where string `json:"where"`
	Msg   string `json:"msg"`
}

// 允许的枚举值。空值是否放行由各字段自己的规则决定：
// platform / maintenance / privacy 允许为空，license 不允许。
var (
	validPlatforms = map[string]bool{
		"":              true,
		PlatformMacOS:   true,
		PlatformWindows: true,
		PlatformAny:     true,
	}
	validLicenses = map[string]bool{
		"free":     true,
		"oss":      true,
		"freemium": true,
		"paid":     true,
	}
	validMaintenance = map[string]bool{
		"active":  true,
		"slow":    true,
		"dormant": true,
	}
	validPrivacy = map[string]bool{
		"local-only":       true, // 完全本地，无服务端
		"self-hostable":    true, // 依赖服务端，但可自建
		"telemetry-opt-in": true, // 有遥测，可关闭
		"cloud-required":   true, // 必须使用厂商云
	}
)

// verifiedLayout 是 verified_at 唯一接受的日期格式。
const verifiedLayout = "2006-01-02"

// Validate 校验一份软件清单的内容质量：目录级字段、条目字段、平替字段。
// 它只报告问题，不修改清单，也不依赖内置内容——调用方可以传入任何内存构造的 Catalog。
func Validate(c *Catalog) []Problem {
	if c == nil {
		return []Problem{{Where: "catalog", Msg: "清单为空（nil）"}}
	}
	var ps []Problem
	add := func(where, msg string) {
		ps = append(ps, Problem{Where: where, Msg: msg})
	}
	now := time.Now()

	// 目录级
	if strings.TrimSpace(c.ID) == "" {
		add("catalog", "缺少 id")
	}
	if strings.TrimSpace(c.Title) == "" {
		add("catalog", "缺少 title")
	}
	if strings.TrimSpace(c.Audience) == "" {
		add("catalog", "缺少 audience")
	}
	if !validPlatforms[c.Platform] {
		add("catalog", fmt.Sprintf("platform %q 非法（可选 macos | windows | any | 空）", c.Platform))
	}
	if len(c.Items) == 0 {
		add("catalog", "items 不能为空")
	}

	// 条目级
	seenNames := make(map[string]int, len(c.Items))
	// 安装标识在同一份清单里必须唯一：重复意味着"N 条 = N 个唯一 id"只是人工结论，
	// 工具闸门看不见（QA 实测：把 VLC 改成 Git.Git 仍报 0 问题）。
	seenID := map[string]string{}
	// kind 一旦声明就必须是已知值；空表示沿用旧的自动探测。
	validKinds := map[string]bool{"": true, "formula": true, "cask": true}

	for i := range c.Items {
		it := &c.Items[i]
		if !validKinds[it.Kind] {
			add("items", fmt.Sprintf("%s 的 kind %q 非法（可选小写 formula | cask，留空则自动）", it.Name, it.Kind))
		}
		for _, key := range []struct{ kind, id string }{
			{"brew", it.Brew}, {"winget", it.Winget},
		} {
			id := strings.TrimSpace(key.id)
			if id == "" {
				continue
			}
			mark := key.kind + ":" + id
			if prev, ok := seenID[mark]; ok && prev != it.Name {
				add("items", fmt.Sprintf("%s 安装标识 %q 重复（%s 与 %s）", key.kind, id, prev, it.Name))
			}
			seenID[mark] = it.Name
		}
	}

	for i := range c.Items {
		it := &c.Items[i]
		where := itemWhere(i, it.Name)

		if strings.TrimSpace(it.Name) == "" {
			add(where, "缺少 name")
		}
		if strings.TrimSpace(it.Role) == "" {
			add(where, "缺少 role")
		}
		if strings.TrimSpace(it.Category) == "" {
			add(where, "缺少 category")
		}
		if strings.TrimSpace(it.Why) == "" {
			add(where, "缺少 why")
		}
		if !validLicenses[it.License] {
			add(where, fmt.Sprintf("license %q 非法（可选 free | oss | freemium | paid）", it.License))
		}
		if !validMaintenance[it.Maintenance] {
			add(where, fmt.Sprintf("maintenance %q 非法或缺失（必填：active | slow | dormant）", it.Maintenance))
		}
		if !validPrivacy[it.Privacy] {
			add(where, fmt.Sprintf("privacy %q 非法或缺失（必填：local-only | self-hostable | telemetry-opt-in | cloud-required）", it.Privacy))
		}

		// 免费版够用是判断，付费墙位置是证据：freemium 二者必须至少有一个。
		if it.License == "freemium" && !it.FreeTierEnough && strings.TrimSpace(it.VersionNote) == "" {
			add(where, "license 为 freemium 但 free_tier_enough 不是 true，且 version_note 为空（未说明付费墙在哪）")
		}

		ps = append(ps, checkVerifiedAt(where, "verified_at", it.VerifiedAt, now)...)
		ps = append(ps, checkSources(where, it.Sources)...)
		// 官网必须是可核验的官方地址：https、无凭据、不是第三方下载站。
		if p, ok := checkHomepage(where, "homepage", it.Homepage, false); !ok {
			ps = append(ps, p)
		}
		// 清单标了平台，就必须有该平台的安装标识，否则「设为安装清单」会产出装不上的条目。
		switch c.Platform {
		case PlatformMacOS:
			if strings.TrimSpace(it.Brew) == "" {
				add(where, "macOS 清单的条目缺少 brew（无法安装）")
			}
		case PlatformWindows:
			if strings.TrimSpace(it.Winget) == "" {
				add(where, "Windows 清单的条目缺少 winget（无法安装）")
			}
		default:
			if strings.TrimSpace(it.Brew) == "" && strings.TrimSpace(it.Winget) == "" {
				add(where, "缺少 brew 与 winget（无法安装）")
			}
		}

		// 同一目录内 name 不得重复（忽略大小写与首尾空白）。
		key := strings.ToLower(strings.TrimSpace(it.Name))
		if key != "" {
			if first, dup := seenNames[key]; dup {
				add(where, fmt.Sprintf("name %q 与 items[%d] 重复", it.Name, first))
			} else {
				seenNames[key] = i
			}
		}
	}

	// 平替级
	for i := range c.Equivalences {
		eq := &c.Equivalences[i]
		where := equivWhere(i, *eq)

		if !hasNonEmpty(eq.From) {
			add(where, "缺少 from")
		}
		if strings.TrimSpace(eq.To.Name) == "" {
			add(where, "缺少 to.name")
		}
		if !validKinds[eq.To.Kind] {
			add(where, fmt.Sprintf("to.kind %q 非法（可选小写 formula | cask，留空则自动）", eq.To.Kind))
		}
		if !validLicenses[eq.To.License] {
			add(where, fmt.Sprintf("to.license %q 非法（可选 free | oss | freemium | paid）", eq.To.License))
		}
		if p, ok := checkHomepage(where, "to.homepage", eq.To.Homepage, false); !ok {
			ps = append(ps, p)
		}
		if strings.TrimSpace(eq.Why) == "" {
			add(where, "缺少 why")
		}
		ps = append(ps, checkVerifiedAt(where, "verified_at", eq.VerifiedAt, now)...)
		ps = append(ps, checkSources(where, eq.Sources)...)
		// 平替必须是"免费版够用"的推荐；否则不该出现在平替里。
		// 所有平替都要显式声明（含 oss/free），否则审计输出里的 false 会与语义矛盾。
		if !eq.FreeTierEnough {
			add(where, "平替未声明 free_tier_enough: true（平替必须是免费版就够用的，含免费/开源目标）")
		}
		if eq.Playbook != nil {
			pb := eq.Playbook
			if strings.TrimSpace(pb.Summary) == "" {
				add(where+".playbook", "缺少 summary")
			}
			if strings.TrimSpace(pb.DataFidelity) == "" {
				add(where+".playbook", "data_fidelity 为空（未说明哪些数据会丢）")
			}
			// 步骤是用户真正照做的东西：数量、链接形状、核验日期都要管，
			// 否则"有 playbook"只是有个壳。
			if len(pb.Steps) < 2 || len(pb.Steps) > 4 {
				add(where+".playbook", fmt.Sprintf("steps 应为 2–4 条，当前 %d 条", len(pb.Steps)))
			}
			for j, st := range pb.Steps {
				sw := fmt.Sprintf("%s.playbook.steps[%d]", where, j)
				if strings.TrimSpace(st.Title) == "" {
					add(sw, "缺少 title")
				}
				if strings.TrimSpace(st.Detail) == "" {
					add(sw, "缺少 detail")
				}
				u := strings.TrimSpace(st.SourceURL)
				if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
					add(sw, fmt.Sprintf("source_url %q 不是 http(s) 链接", st.SourceURL))
				}
			}
			ps = append(ps, checkVerifiedAt(where+".playbook", "verified_at", pb.VerifiedAt, now)...)
		}
	}

	return ps
}

// ValidateBuiltin 对全部内置清单跑校验，返回 清单 id → 问题列表。
// 无法加载的清单以文件名（去掉 .yaml）为键记录一条加载问题。
func ValidateBuiltin() map[string][]Problem {
	out := make(map[string][]Problem)
	names, err := EmbeddedNames()
	if err != nil {
		out["builtin"] = []Problem{{Where: "builtin", Msg: fmt.Sprintf("读取内置清单目录失败: %v", err)}}
		return out
	}
	for _, n := range names {
		c, err := LoadBuiltinNamed(n)
		if err != nil {
			key := strings.TrimSuffix(n, ".yaml")
			out[key] = append(out[key], Problem{Where: "catalog", Msg: fmt.Sprintf("加载内置清单失败: %v", err)})
			continue
		}
		key := c.ID
		if key == "" {
			key = strings.TrimSuffix(n, ".yaml")
		}
		out[key] = append(out[key], Validate(c)...)
		// `playbook:` 留空会被解析成 nil，与"没有 playbook"无法区分，只能看原始文本。
		if raw, err := builtinFS.ReadFile("builtin/" + n); err == nil {
			out[key] = append(out[key], emptyPlaybookKeys(raw)...)
		}
	}
	return out
}

// itemWhere 生成条目位置描述，name 为空时退化为 items[i]。
func itemWhere(i int, name string) string {
	where := fmt.Sprintf("items[%d]", i)
	if name = strings.TrimSpace(name); name != "" {
		where += " " + name
	}
	return where
}

// equivWhere 生成平替位置描述，形如 `equivalences[0] Figma → Penpot`。
func equivWhere(i int, eq Equivalence) string {
	where := fmt.Sprintf("equivalences[%d]", i)
	from := ""
	if len(eq.From) > 0 {
		from = strings.TrimSpace(eq.From[0])
	}
	to := strings.TrimSpace(eq.To.Name)
	switch {
	case from != "" && to != "":
		where += " " + from + " → " + to
	case from != "":
		where += " " + from
	case to != "":
		where += " " + to
	}
	return where
}

// checkVerifiedAt 校验复核日期：必须严格是 YYYY-MM-DD，且不能晚于今天。
func checkVerifiedAt(where, field, value string, now time.Time) []Problem {
	v := strings.TrimSpace(value)
	if v == "" {
		return []Problem{{Where: where, Msg: field + " 缺失（必须填 YYYY-MM-DD）"}}
	}
	t, err := time.Parse(verifiedLayout, v)
	if err != nil {
		return []Problem{{Where: where, Msg: fmt.Sprintf("%s %q 不是合法日期（必须 YYYY-MM-DD）", field, value)}}
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if t.After(today) {
		return []Problem{{Where: where, Msg: fmt.Sprintf("%s %q 是未来日期", field, value)}}
	}
	return nil
}

// checkSources 校验来源：至少一条，且每条都是 http(s) 链接。
func checkSources(where string, sources []string) []Problem {
	if len(sources) == 0 {
		return []Problem{{Where: where, Msg: "sources 至少需要 1 条来源链接"}}
	}
	var ps []Problem
	for j, s := range sources {
		t := strings.TrimSpace(s)
		if !strings.HasPrefix(t, "http://") && !strings.HasPrefix(t, "https://") {
			ps = append(ps, Problem{Where: where, Msg: fmt.Sprintf("sources[%d] %q 不是 http(s) 链接", j, s)})
		}
	}
	return ps
}

// hasNonEmpty 报告字符串切片里是否至少有一个非空项。
func hasNonEmpty(vals []string) bool {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

// emptyPlaybookKeys 找出 YAML 里写了 playbook 键但值为空的占位写法。
// 注意：`playbook:` 后面跟缩进更深的子键是合法写法（嵌套块），只有
// 下一行缩进不深于当前行时才是"空占位"。
func emptyPlaybookKeys(raw []byte) []Problem {
	lines := strings.Split(string(raw), "\n")
	var ps []Problem
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, "playbook:") {
			continue
		}
		rest := strings.TrimSpace(strings.SplitN(strings.TrimPrefix(t, "playbook:"), "#", 2)[0])
		if rest != "" && rest != "null" && rest != "~" {
			continue // 行内有值，不是占位
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		nested := false
		for j := i + 1; j < len(lines); j++ {
			next := lines[j]
			if strings.TrimSpace(next) == "" {
				continue
			}
			nextIndent := len(next) - len(strings.TrimLeft(next, " \t"))
			nested = nextIndent > indent
			break
		}
		if !nested {
			ps = append(ps, Problem{
				Where: fmt.Sprintf("第 %d 行", i+1),
				Msg:   "playbook 键存在但内容为空（要么写全，要么删掉这个键）",
			})
		}
	}
	return ps
}

// 第三方下载站/聚合站：把用户导到这类页面就可能下载到旧版甚至被改包的安装器。
var badHomepageHosts = []string{
	"macupdate.com", "softpedia.com", "filehippo.com", "uptodown.com",
	"download.com", "cnet.com", "majorgeeks.com", "snapfiles.com",
	"portableapps.com", "apkpure.com", "alternativeto.net",
}

// checkHomepage 校验"官网"字段。ok=false 表示已产生一条问题。
func checkHomepage(where, field, raw string, required bool) (Problem, bool) {
	v := strings.TrimSpace(raw)
	if v == "" {
		if required {
			return Problem{Where: where, Msg: "缺少 " + field + "（必须给出官方站点）"}, false
		}
		return Problem{}, true
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return Problem{Where: where, Msg: field + " 不是合法 URL: " + v}, false
	}
	if u.Scheme != "https" {
		return Problem{Where: where, Msg: field + " 必须用 https: " + v}, false
	}
	if u.User != nil {
		return Problem{Where: where, Msg: field + " 不能带用户名/密码: " + v}, false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasPrefix(host, "127.") {
		return Problem{Where: where, Msg: field + " 不能指向本机: " + v}, false
	}
	for _, bad := range badHomepageHosts {
		if host == bad || strings.HasSuffix(host, "."+bad) {
			return Problem{Where: where, Msg: field + " 指向第三方下载站，请换成官方站点: " + v}, false
		}
	}
	return Problem{}, true
}
