// Package residue finds directories a removed application may have left behind.
//
// It reports, and only reports. Deleting another program's data is not something
// a batch installer should do on a guess: the matches here are made by name, and
// a name is evidence, not proof. Everything this package finds is for a person to
// look at and decide.
package residue

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// Entry is one candidate leftover.
type Entry struct {
	// Path is the directory or file that matched.
	Path string
	// Package is the manifest ID it probably belonged to.
	Package string
	// Kind is a human word: 目录 / 文件.
	Kind string
	// Size is the total bytes under a directory, or the file size.
	Size int64
	// Reason says why it matched, so a person can judge it.
	Reason string
}

// Options tunes a scan. The zero value scans the standard per-user data
// directories at one level deep.
type Options struct {
	// Roots overrides where to look. Tests use it; production does not.
	Roots []string
	// MaxFiles bounds the work spent measuring a directory, so a huge tree
	// cannot make the command hang.
	MaxFiles int
}

// defaultMaxFiles keeps a scan bounded even when a matched directory is enormous.
const defaultMaxFiles = 20000

// DefaultRoots returns the per-user places applications keep their data on this
// OS, one entry per directory whose children are usually application folders.
func DefaultRoots() []string {
	var roots []string
	add := func(p string) {
		if p == "" {
			return
		}
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			roots = append(roots, p)
		}
	}
	switch runtime.GOOS {
	case "windows":
		add(os.Getenv("LOCALAPPDATA"))
		add(os.Getenv("APPDATA"))
		add(os.Getenv("PROGRAMDATA"))
	case "darwin":
		if home, err := os.UserHomeDir(); err == nil {
			lib := filepath.Join(home, "Library")
			add(filepath.Join(lib, "Application Support"))
			add(filepath.Join(lib, "Caches"))
			add(filepath.Join(lib, "Preferences"))
			add(filepath.Join(lib, "Logs"))
		}
	default:
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			add(xdg)
		} else if home, err := os.UserHomeDir(); err == nil {
			add(filepath.Join(home, ".config"))
		}
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			add(xdg)
		} else if home, err := os.UserHomeDir(); err == nil {
			add(filepath.Join(home, ".local", "share"))
		}
		if home, err := os.UserHomeDir(); err == nil {
			add(filepath.Join(home, ".cache"))
		}
	}
	return roots
}

// Scan looks for leftovers of the given package IDs under opts.Roots (or the
// defaults). It never returns duplicates: the same path matched by two IDs is
// reported once, against the first ID that found it.
func Scan(ids []string, opts Options) ([]Entry, error) {
	roots := opts.Roots
	if len(roots) == 0 {
		roots = DefaultRoots()
	}
	maxFiles := opts.MaxFiles
	if maxFiles <= 0 {
		maxFiles = defaultMaxFiles
	}

	tokens := tokensByPackage(ids)
	seen := map[string]bool{}
	var out []Entry

	for _, root := range roots {
		children, err := os.ReadDir(root)
		if err != nil {
			// An unreadable root is not a failure: it is one place we could not
			// look. The scan continues with the others.
			continue
		}
		for _, child := range children {
			name := normalize(child.Name())
			if name == "" {
				continue
			}
			pkg, reason := matchToken(name, tokens)
			if pkg == "" {
				continue
			}
			path := filepath.Join(root, child.Name())
			if seen[path] {
				continue
			}
			seen[path] = true
			entry := Entry{Path: path, Package: pkg, Kind: "目录", Reason: reason}
			if child.IsDir() {
				entry.Size = dirSize(path, maxFiles)
			} else {
				entry.Kind = "文件"
				if info, err := child.Info(); err == nil {
					entry.Size = info.Size()
				}
			}
			out = append(out, entry)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Package != out[j].Package {
			return out[i].Package < out[j].Package
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}

// tokensByPackage derives the names an application's data folder is likely to
// use from its manifest ID: the whole ID, the part after the last dot, and the
// same with common separators removed.
func tokensByPackage(ids []string) map[string]tokenHit {
	out := map[string]tokenHit{}
	for _, id := range ids {
		short := id
		if i := strings.LastIndexAny(id, "./"); i >= 0 && i+1 < len(id) {
			short = id[i+1:]
		}
		for _, candidate := range []string{id, short} {
			n := normalize(candidate)
			// One- and two-character names match too much to be useful.
			if len(n) < 3 {
				continue
			}
			if _, exists := out[n]; !exists {
				out[n] = tokenHit{pkg: id, token: candidate, fromFull: candidate == id}
			}
		}
	}
	return out
}

// tokenHit 记录一个匹配词是从哪来的，这样报告能说清「为什么认为这个目录
// 属于这个软件」。--purge 会真删数据，理由写得含糊就等于没写。
type tokenHit struct {
	pkg      string
	token    string
	fromFull bool
}

// matchToken finds the package a directory name belongs to. Exact normalised
// equality only: substring matching would let "git" claim "digital-garden".
func matchToken(name string, tokens map[string]tokenHit) (pkg, reason string) {
	hit, ok := tokens[name]
	if !ok {
		return "", ""
	}
	if hit.fromFull {
		return hit.pkg, "目录名与包 ID 一致（" + hit.pkg + "）"
	}
	// 末段匹配是推断出来的，必须写明是从哪个 ID 推的——用户要据此决定
	// 能不能删，一句「名称完全匹配」把推断说成了事实。
	return hit.pkg, "目录名与包 ID 末段一致（" + hit.pkg + " → " + hit.token + "）"
}

// normalize folds a name to the form used for comparison.
func normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case ' ', '.', '-', '_':
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// dirSize totals the bytes under path, giving up after maxFiles entries so a
// matched directory that turns out to be enormous cannot stall the command.
func dirSize(path string, maxFiles int) int64 {
	var total int64
	var count int
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // unreadable entries are skipped, not fatal
		}
		if d.IsDir() {
			return nil
		}
		if count >= maxFiles {
			return filepath.SkipAll
		}
		count++
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// HumanSize renders bytes the way a person reads them.
func HumanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return strconv.FormatInt(n, 10) + " B"
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit && exp < 3; v /= unit {
		div *= unit
		exp++
	}
	value := float64(n) / float64(div)
	s := strconv.FormatFloat(value, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	return s + " " + []string{"KB", "MB", "GB", "TB"}[exp]
}
