// Package pkgmeta 提供包标识符的中文展示信息。
//
// 为什么需要：界面以前直接渲染包管理器 ID（Git.Git、Microsoft.VisualStudioCode），
// 对不熟悉技术的中文用户没有意义。这里给出「软件真实名字 + 一句话用途」，
// 用途讲的是"它能帮你干什么"，而不是它用了什么技术。
//
// 数据来源按优先级合并：
//  1. 清单文件里用户自己写的 name / purpose（最贴近他的语境）；
//  2. 本包内置表（seed.go，覆盖常用包）；
//  3. 从 ID 推导的名字（未知包也要有个像样的名字，不能把 ID 直接甩给用户）。
package pkgmeta

import (
	"strings"
	"unicode"
)

// Entry 是一个包的展示信息。
type Entry struct {
	Name     string `yaml:"name,omitempty" json:"name,omitempty"`
	Purpose  string `yaml:"purpose,omitempty" json:"purpose,omitempty"`
	Category string `yaml:"category,omitempty" json:"category,omitempty"`
}

// trailingSegments 是 ID 末尾那些"不是软件名"的词缀。
// 例如 Zhongyang219.TrafficMonitor.Full 的名字是 TrafficMonitor，Full 只是发行版后缀。
var trailingSegments = map[string]bool{
	"full": true, "extreme": true, "community": true, "msvc": true,
	"universal": true, "desktop": true, "cls": true, "beta": true,
	"insiders": true, "stable": true, "x64": true, "x86": true, "arm64": true,
}

// Lookup 按 ID 查内置元数据，大小写不敏感。
//
// winget 报 calibre.calibre 而清单里写 Calibre.Calibre 是常事，所以两端都归一化；
// 同一个判定以前在四处各写一遍，结果终端说 35 已装、窗口说 25。
//
// 完整 ID 查不到时，再用 ID 的最后一段（软件名）查一次别名表：发布者前缀会变，
// 软件名不会。
func Lookup(id string) (Entry, bool) {
	key := normalize(id)
	if key == "" {
		return Entry{}, false
	}
	if e, ok := seed[key]; ok {
		return e, true
	}
	if e, ok := aliases[lastSegment(key)]; ok {
		return e, true
	}
	return Entry{}, false
}

// lastSegment 取 ID 的最后一段：Gyan.FFmpeg → Gyan.FFmpeg。
func lastSegment(id string) string {
	if i := strings.LastIndexAny(id, "./"); i >= 0 && i+1 < len(id) {
		return id[i+1:]
	}
	return id
}

// Display 返回给用户看的软件名：内置表优先，否则从 ID 推导。
func Display(id string) string {
	if e, ok := Lookup(id); ok && strings.TrimSpace(e.Name) != "" {
		return e.Name
	}
	return DeriveName(id)
}

// Purpose 返回一句话中文用途；没有内置数据时返回空字符串（界面据此隐藏该行）。
func Purpose(id string) string {
	if e, ok := Lookup(id); ok {
		return strings.TrimSpace(e.Purpose)
	}
	return ""
}

// Category 返回内置分类，没有则空。
func Category(id string) string {
	if e, ok := Lookup(id); ok {
		return strings.TrimSpace(e.Category)
	}
	return ""
}

// DeriveName 从包管理器 ID 推出一个可读的名字。
//
// 规则：去掉发布者前缀与发行版后缀，取最后一段，再把驼峰拆成空格分隔的词。
//
//	Git.Git                     → Git
//	Microsoft.VisualStudioCode  → Visual Studio Code
//	Zhongyang219.TrafficMonitor.Full → Traffic Monitor
//	Nepnep.Neofetch-Win         → Neofetch Win
func DeriveName(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	segs := strings.FieldsFunc(id, func(r rune) bool { return r == '.' || r == '/' })
	if len(segs) == 0 {
		return id
	}
	for len(segs) > 1 && trailingSegments[strings.ToLower(segs[len(segs)-1])] {
		segs = segs[:len(segs)-1]
	}
	// 末段是纯数字时，它多半是版本号或构建号（No.Such.Pkg.999 里的 999 不是名字），
	// 取上一段才像软件名。
	for len(segs) > 1 && isVersionLike(segs[len(segs)-1]) {
		segs = segs[:len(segs)-1]
	}
	// 末段是渠道限定词时（OpenJS.NodeJS.LTS → 叫 "LTS" 没有意义），
	// 用上一段当主名，把限定词附在后面：NodeJS LTS。
	qualifier := ""
	if len(segs) > 1 && editions[strings.ToLower(segs[len(segs)-1])] && !editions[strings.ToLower(segs[len(segs)-2])] {
		qualifier = segs[len(segs)-1]
		segs = segs[:len(segs)-1]
	}
	name := segs[len(segs)-1]
	name = strings.ReplaceAll(name, "-", " ")
	name = strings.ReplaceAll(name, "_", " ")
	name = splitCamel(name)
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return id
	}
	if qualifier != "" {
		name += " " + splitCamel(qualifier)
	}
	return name
}

// editions 是发行渠道限定词：单独当地名没有意义，要附在软件名后面。
var editions = map[string]bool{
	"lts": true, "stable": true, "beta": true, "preview": true, "nightly": true,
	"full": true, "portable": true, "community": true, "pro": true, "professional": true,
	"plus": true, "insiders": true, "canary": true, "x64": true, "x86": true, "arm64": true,
	"cli": true, "gui": true, "desktop": true,
}

// isAllDigits 判断一段是否全是数字。
func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// splitCamel 在小写/数字后面跟大写字母的位置插入空格：VisualStudioCode → Visual Studio Code。
// 连续大写（AIDA64、OpenJS）保持原样，避免把缩写拆碎。
func splitCamel(s string) string {
	var b strings.Builder
	prev := rune(0)
	for _, r := range s {
		if unicode.IsUpper(r) && (unicode.IsLower(prev) || unicode.IsDigit(prev)) {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

// normalize 统一大小写并去掉空白，用于查表。
func normalize(id string) string {
	return strings.ToLower(strings.TrimSpace(id))
}

// isVersionLike 判断一段像不像版本号或构建号：一个字母都没有。
//
// 比「全是数字」宽一点："2015+" 这种带加号的残段也是版本号。
// 实测 Microsoft.VCRedist.2015+.x64 曾被显示成 "2015+"——面板标题写着
// 2015+，用户根本认不出这是什么软件。
func isVersionLike(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return false
		}
	}
	return true
}
