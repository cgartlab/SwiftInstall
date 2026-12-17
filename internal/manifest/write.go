package manifest

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// ErrInvalidPackage 表示这条记录本身就不该写进清单（ID 为空、含换行等）。
//
// 调用方据此区分「你给的这条数据有问题」和「文件写不进去」——两者的提示
// 完全不同：前者要用户改数据，后者要用户查权限。
var ErrInvalidPackage = errors.New("这条记录不能写进清单")

// AppendPackage 把一条软件追加到清单文件末尾。
//
// 刻意只追加、不重排：清单文件是用户自己维护的，里面有人写的注释、分组、空行
// 顺序。用「解析 → 重新序列化」的方式写回会把注释全丢掉，那等于替用户重写文件。
//
// 写之前备份成 <path>.bak，写之后重新解析验证；解析不过就还原——宁可这次添加
// 失败，也不能把用户的清单弄坏。
func AppendPackage(path string, pkg Package) error {
	if strings.TrimSpace(pkg.ID) == "" {
		return fmt.Errorf("%w：软件 ID 不能为空", ErrInvalidPackage)
	}
	// 纯文本清单是「一行一个 ID」的格式，ID 里带换行会变成两条记录——
	// `{"id":"git\nevil"}` 追加进去就是 git 与 evil 两个包。YAML 分支有
	// quoteYAML 兜着，但 TXT 分支没有任何净化，写之前也不会重新解析验证
	// （validateManifestText 只对 YAML 跑）。
	//
	// 带换行或控制字符的 ID 在任何格式下都没有意义，所以这里统一拒绝，
	// 而不是分格式处理。
	if i := firstControlRune(pkg.ID); i >= 0 {
		return fmt.Errorf("%w：软件 ID 不能包含换行或控制字符（第 %d 个字符是 %q）：%q", ErrInvalidPackage,
			i+1, pkg.ID[i], pkg.ID)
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

// firstControlRune 返回字符串里第一个控制字符（含换行、制表、NUL）的字节下标，
// 没有就返回 -1。ID 里出现这类字符在任何清单格式下都没有意义。
func firstControlRune(s string) int {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c == 0x7f {
			return i
		}
	}
	return -1
}
