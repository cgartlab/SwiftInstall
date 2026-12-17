package manifest

import (
	"fmt"
	"sort"
	"strings"
)

// The keys the schema actually understands. Listing them lets a typo be reported
// instead of silently ignored: a manifest that says `skipExisting` used to parse
// fine and do nothing, which is the worst of both worlds — no error, and the
// wrong behaviour.
var (
	topLevelKeys = []string{"packages", "settings", "proxy", "skip_existing", "retry_count", "retry_delay"}
	settingsKeys = []string{"proxy", "skip_existing", "retry_count", "retry_delay"}
	packageKeys  = []string{"id", "category", "optional", "source", "kind", "asset"}
)

// unknownKeyWarnings reports keys the schema does not use. It warns rather than
// fails on purpose: a manifest may carry keys meant for another tool, and
// refusing to install anything over an extra field would be worse than saying
// it was ignored. Silence is the only unacceptable answer.
func unknownKeyWarnings(where string, node map[string]interface{}, allowed []string) []string {
	if len(node) == 0 {
		return nil
	}
	var unknown []string
	for k := range node {
		if !containsExact(allowed, k) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	sort.Strings(unknown)

	out := make([]string, 0, len(unknown))
	for _, key := range unknown {
		msg := fmt.Sprintf("%s 里的字段 %q 不被识别，已忽略", where, key)
		if hint := closestKey(key, allowed); hint != "" {
			msg += fmt.Sprintf("；是不是想写 %q？", hint)
		}
		// Spell out what is accepted: the warning has to be enough on its own,
		// without sending the reader somewhere else to look it up.
		msg += fmt.Sprintf("（支持：%s）", strings.Join(allowed, " / "))
		out = append(out, msg)
	}
	return out
}

// manifestKeyWarnings validates the shape of a parsed YAML document.
func manifestKeyWarnings(raw map[string]interface{}) []string {
	var warns []string
	warns = append(warns, unknownKeyWarnings("清单顶层", raw, topLevelKeys)...)
	if s, ok := raw["settings"]; ok {
		if node, ok := asStringMap(s); ok {
			warns = append(warns, unknownKeyWarnings("settings", node, settingsKeys)...)
			warns = append(warns, valueTypeWarnings("settings", node)...)
		}
	}
	if pkgs, ok := raw["packages"]; ok {
		if items, ok := pkgs.([]interface{}); ok {
			// 同一个 id 出现两次时，`manifest.Dedupe` 只留第一条——如果两条的
			// source 还不一样（比如 npm 和 winget 各一条），被丢掉的那条是
			// 另一个意图，不是重复输入。静默丢掉正是 keys.go 开头说的
			// 「静默地什么都不做比报错更糟」。
			first := map[string]struct {
				index  int
				source string
			}{}
			for i, it := range items {
				node, ok := asStringMap(it)
				if !ok {
					continue
				}
				warns = append(warns, unknownKeyWarnings(fmt.Sprintf("第 %d 个软件项", i+1), node, packageKeys)...)

				id, _ := node["id"].(string)
				if id == "" {
					continue
				}
				source, _ := node["source"].(string)
				if prev, seen := first[id]; seen {
					if prev.source != source {
						warns = append(warns, fmt.Sprintf(
							"第 %d 个软件项与第 %d 个的 id 都是 %q，但 source 不同（%q → %q）；只会安装第 %d 个，第 %d 个被跳过",
							i+1, prev.index+1, id, prev.source, source, prev.index+1, i+1))
					} else {
						warns = append(warns, fmt.Sprintf(
							"第 %d 个软件项与第 %d 个重复（id %q）；只会安装一次", i+1, prev.index+1, id))
					}
					continue
				}
				first[id] = struct {
					index  int
					source string
				}{index: i, source: source}
			}
		}
	}
	warns = append(warns, valueTypeWarnings("清单顶层", raw)...)
	return warns
}

// valueTypeWarnings catches the second silent-ignore: a known key given the wrong
// kind of value. `skip_existing: "true"` (a string) used to parse and do nothing.
func valueTypeWarnings(where string, node map[string]interface{}) []string {
	var warns []string
	checkType := func(key, want string, ok func(interface{}) bool) {
		v, present := node[key]
		if !present || ok(v) {
			return
		}
		warns = append(warns, fmt.Sprintf("%s 的 %s 应该是%s，现在是 %v（已忽略）", where, key, want, v))
	}
	checkType("skip_existing", "true 或 false", func(v interface{}) bool { _, ok := v.(bool); return ok })
	checkType("retry_count", "整数", isInteger)
	checkType("retry_delay", "整数", isInteger)
	checkType("proxy", "网址字符串", func(v interface{}) bool { _, ok := v.(string); return ok })
	return warns
}

func isInteger(v interface{}) bool {
	switch v.(type) {
	case int, int64, uint64:
		return true
	}
	return false
}

// asStringMap normalises the map shape yaml.v3 produces for nested blocks.
func asStringMap(v interface{}) (map[string]interface{}, bool) {
	switch m := v.(type) {
	case map[string]interface{}:
		return m, true
	case map[interface{}]interface{}:
		out := make(map[string]interface{}, len(m))
		for k, val := range m {
			out[fmt.Sprint(k)] = val
		}
		return out, true
	}
	return nil, false
}

func containsExact(allowed []string, key string) bool {
	for _, a := range allowed {
		if a == key {
			return true
		}
	}
	return false
}

// closestKey finds a real key the unknown one was probably meant to be: first by
// ignoring case and punctuation (camelCase in a snake_case schema), then by edit
// distance, which catches plain typos like "categry".
func closestKey(unknown string, allowed []string) string {
	norm := func(s string) string {
		s = strings.ToLower(s)
		s = strings.ReplaceAll(s, "_", "")
		s = strings.ReplaceAll(s, "-", "")
		return s
	}
	u := norm(unknown)
	for _, a := range allowed {
		if norm(a) == u {
			return a
		}
	}
	best, bestDist := "", 3 // only suggestions within two edits
	for _, a := range allowed {
		if d := editDistance(u, norm(a)); d < bestDist {
			best, bestDist = a, d
		}
	}
	return best
}

// editDistance is Levenshtein distance, iterative with one row of state. The
// strings here are short field names, so the simple version is enough.
func editDistance(a, b string) int {
	ar, br := []rune(a), []rune(b)
	if len(ar) == 0 {
		return len(br)
	}
	if len(br) == 0 {
		return len(ar)
	}
	prev := make([]int, len(br)+1)
	cur := make([]int, len(br)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ar); i++ {
		cur[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			cur[j] = min3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(br)]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}
