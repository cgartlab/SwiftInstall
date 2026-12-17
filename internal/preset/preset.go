// Package preset persists named software lists ("presets") so a user can keep
// several manifests tuned to their habits — e.g. "work", "design", "minimal" —
// and switch between them. Presets are ordinary manifest YAML files stored under
// the OS config dir (~/Library/Application Support/sis/presets on macOS).
//
// This is the one piece of persistence sis keeps; it is data the user explicitly
// saves, not hidden configuration. There is still no config file governing CLI
// behaviour.
package preset

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/cgartlab/SwiftInstall/internal/manifest"
	"gopkg.in/yaml.v3"
)

var nameRe = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}._\- ]*$`)

// Dir returns the preset directory, creating it if needed.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		base = filepath.Join(os.Getenv("HOME"), ".config")
	}
	dir := filepath.Join(base, "sis", "presets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建预设目录失败: %w", err)
	}
	return dir, nil
}

// ErrInvalidName 表示预设名本身不合法——这是调用方写错了，不是"这个名字下
// 没有东西"。GUI 据此把 400 与 404 分开：以前两者都回 404，客户端分不清
// 「你的输入不对」和「预设不存在」，只能去正则匹配中文报错文案。
var ErrInvalidName = errors.New("预设名不合法")

// Path returns the file path for a preset name. The name is validated.
func Path(name string) (string, error) {
	if !validName(name) {
		return "", fmt.Errorf("%w（只能包含字母（含中文）、数字、点、下划线或连字符，且不能以符号开头）：%q", ErrInvalidName, name)
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name+".yaml"), nil
}

// List returns the names of all saved presets, sorted.
func List() ([]string, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	// 用 make 而不是 var：nil slice 序列化成 `null`，空 slice 才是 `[]`。
	// `sis preset list --format json` 以前在没有预设时输出 {"presets": null}，
	// 脚本里 `j.presets.map(...)` 直接 TypeError。
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasSuffix(n, ".yaml") {
			names = append(names, strings.TrimSuffix(n, ".yaml"))
		}
	}
	sort.Strings(names)
	return names, nil
}

// Save writes m as a preset. Existing presets with the same name are overwritten.
func Save(name string, m *manifest.Manifest) error {
	p, err := Path(name)
	if err != nil {
		return err
	}
	if m == nil {
		m = &manifest.Manifest{}
	}
	m.Packages = manifest.Dedupe(m.Packages)

	var buf strings.Builder
	fmt.Fprintf(&buf, "# SwiftInstall preset: %s\n", name)
	data, err := yaml.Marshal(m)
	if err != nil {
		return fmt.Errorf("编码预设失败: %w", err)
	}
	buf.Write(data)
	return os.WriteFile(p, []byte(buf.String()), 0o644)
}

// Load reads and parses a preset.
func Load(name string) (*manifest.Manifest, error) {
	p, err := Path(name)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return nil, fmt.Errorf("预设 %q 不存在", name)
	}
	return manifest.ParseManifest(p)
}

// Delete removes a preset. Missing presets are reported as an error.
func Delete(name string) error {
	p, err := Path(name)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("预设 %q 不存在", name)
		}
		return err
	}
	return nil
}

// validName 判断预设名是否可用。
//
// 允许中间有空格：内置清单的标题本来就是中文短语（"Windows 新手上手软件清单"），
// 不允许空格会让"把清单存为预设"这个动作直接失败。
// 仍然拒绝会破坏文件路径的字符，以及首尾空格与连续空格。
func validName(name string) bool {
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return false
	}
	if strings.HasSuffix(name, " ") || strings.Contains(name, "  ") {
		return false
	}
	return nameRe.MatchString(name)
}
