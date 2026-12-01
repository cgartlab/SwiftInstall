package manifest

import (
	"fmt"
	"os"
	"strings"
)

// AppendPackage 把一条软件追加到清单文件末尾。
//
// 刻意只追加、不重排：清单文件是用户自己维护的，里面有人写的注释、分组、空行
// 顺序。用「解析 → 重新序列化」的方式写回会把注释全丢掉，那等于替用户重写文件。
//
// 写之前备份成 <path>.bak，写之后重新解析验证；解析不过就还原——宁可这次添加
// 失败，也不能把用户的清单弄坏。
func AppendPackage(path string, pkg Package) error {
	if strings.TrimSpace(pkg.ID) == "" {
		return fmt.Errorf("软件 ID 不能为空")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取清单失败: %w", err)
	}
	updated, err := appendToManifest(string(data), pkg)
	if err != nil {
		return err
	}
	// 先校验新内容能解析，再落盘。纯文本清单不走 YAML 校验。
	if isYAMLManifest([]byte(updated)) {
		if err := validateManifestText(updated); err != nil {
			return fmt.Errorf("追加后清单无法解析，已放弃写入: %w", err)
		}
	}

	backup := path + ".bak"
	if err := os.WriteFile(backup, data, 0o644); err != nil {
		return fmt.Errorf("备份清单失败: %w", err)
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		// 写失败时尽量回到原样。
		_ = os.WriteFile(path, data, 0o644)
		return fmt.Errorf("写入清单失败: %w", err)
	}
	return nil
}

// appendToManifest 在文本末尾追加一条 YAML 条目。
func appendToManifest(text string, pkg Package) (string, error) {
	if !isYAMLManifest([]byte(text)) {
		// 纯文本清单：一行一个 ID。
		line := pkg.ID
		if strings.HasSuffix(text, "\n") || text == "" {
			return text + line + "\n", nil
		}
		return text + "\n" + line + "\n", nil
	}

	indent := detectPackageIndent(text)
	itemIndent := indent // 与已有 `- id:` 对齐，不能再多缩一层
	fieldIndent := indent + "  "

	var b strings.Builder
	b.WriteString(text)
	if !strings.HasSuffix(text, "\n") {
		b.WriteString("\n")
	}
	b.WriteString("\n  # 从软件库添加\n")
	b.WriteString(itemIndent + "- id: " + quoteYAML(pkg.ID) + "\n")
	if pkg.Source != "" {
		b.WriteString(fieldIndent + "source: " + quoteYAML(pkg.Source) + "\n")
	}
	if pkg.Kind != "" {
		b.WriteString(fieldIndent + "kind: " + quoteYAML(pkg.Kind) + "\n")
	}
	if pkg.Category != "" {
		b.WriteString(fieldIndent + "category: " + quoteYAML(pkg.Category) + "\n")
	}
	if pkg.Optional {
		b.WriteString(fieldIndent + "optional: true\n")
	}
	return b.String(), nil
}

// detectPackageIndent 找出已有条目的缩进（`packages:` 下 `- id:` 前面的空格数）。
func detectPackageIndent(text string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "- id:") || strings.HasPrefix(trimmed, "-  id:") {
			return line[:len(line)-len(trimmed)]
		}
	}
	return "  " // 与内置清单的写法一致
}

// quoteYAML 只在必要时加引号，避免把 `Git.Git` 这类正常值加上引号。
func quoteYAML(s string) string {
	needs := false
	if s == "" {
		needs = true
	}
	for _, r := range s {
		if r == ':' || r == '#' || r == '"' || r == '\'' || r == '\n' || r == '\t' || r == ' ' {
			needs = true
			break
		}
	}
	switch strings.ToLower(s) {
	case "true", "false", "null", "yes", "no", "on", "off", "~":
		needs = true
	}
	if !needs {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

// validateManifestText 用临时文件走一遍真实解析器，确保追加后的清单仍然可用。
func validateManifestText(text string) error {
	f, err := os.CreateTemp("", "sis-manifest-*.yaml")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	m, err := ParseManifest(name)
	if err != nil {
		return err
	}
	if m == nil {
		return fmt.Errorf("清单为空")
	}
	return nil
}
