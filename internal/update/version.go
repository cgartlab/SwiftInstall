package update

import (
	"fmt"
	"strconv"
	"strings"
)

// version is a parsed release version: numeric core segments plus optional
// pre-release identifiers. Build metadata (+…) is ignored, as semantic
// versioning requires.
type version struct {
	core []int
	pre  []string
}

// parseVersion parses the version strings this project actually publishes:
// "v0.5.0", "0.5.0", "1.2.3-rc.1", "2.0.0+build.7". A leading v/V is optional
// because release tags carry one and the ldflags-injected version may not.
//
// It deliberately rejects anything else ("dev", "main", "") so a local build is
// never silently compared as if it were a release: that is how a dev binary
// ends up "upgrading" itself to an older release.
func parseVersion(s string) (version, error) {
	raw := strings.TrimSpace(s)
	trimmed := strings.TrimPrefix(strings.TrimPrefix(raw, "v"), "V")
	if trimmed == "" {
		return version{}, fmt.Errorf("版本号为空")
	}

	// Build metadata never affects precedence.
	if i := strings.IndexByte(trimmed, '+'); i >= 0 {
		trimmed = trimmed[:i]
	}

	corePart, prePart, hasPre := strings.Cut(trimmed, "-")

	segments := strings.Split(corePart, ".")
	if corePart == "" || len(segments) == 0 {
		return version{}, fmt.Errorf("版本号 %q 缺少主版本段", raw)
	}
	v := version{core: make([]int, 0, len(segments))}
	for _, seg := range segments {
		if seg == "" {
			return version{}, fmt.Errorf("版本号 %q 含有空的版本段", raw)
		}
		n, err := strconv.Atoi(seg)
		if err != nil || n < 0 {
			return version{}, fmt.Errorf("版本号 %q 的版本段 %q 不是数字", raw, seg)
		}
		v.core = append(v.core, n)
	}

	if hasPre {
		if prePart == "" {
			return version{}, fmt.Errorf("版本号 %q 的预发布标记为空", raw)
		}
		for _, id := range strings.Split(prePart, ".") {
			if id == "" {
				return version{}, fmt.Errorf("版本号 %q 的预发布标记含有空段", raw)
			}
			v.pre = append(v.pre, id)
		}
	}
	return v, nil
}

// comparable reports whether s is a plain release version that can be ordered
// against a GitHub tag. "dev" (a local `go build`) is not.
func comparable(s string) bool {
	_, err := parseVersion(s)
	return err == nil
}

// Compare orders two version strings: -1 when a is older than b, 0 when they
// are equal, +1 when a is newer. Semver rules apply: 0.10.0 > 0.9.0 (numeric,
// not lexical), 1.0.0-rc.1 < 1.0.0, and a longer pre-release set only wins when
// the shorter one is its prefix (1.0.0-beta < 1.0.0-beta.1).
func Compare(a, b string) (int, error) {
	va, err := parseVersion(a)
	if err != nil {
		return 0, fmt.Errorf("无法解析版本号 %q：%w", a, err)
	}
	vb, err := parseVersion(b)
	if err != nil {
		return 0, fmt.Errorf("无法解析版本号 %q：%w", b, err)
	}

	// Missing trailing segments are zero: 0.5 == 0.5.0.
	n := len(va.core)
	if len(vb.core) > n {
		n = len(vb.core)
	}
	for i := 0; i < n; i++ {
		x, y := 0, 0
		if i < len(va.core) {
			x = va.core[i]
		}
		if i < len(vb.core) {
			y = vb.core[i]
		}
		if x != y {
			if x < y {
				return -1, nil
			}
			return 1, nil
		}
	}

	// A version without a pre-release outranks one with it: 1.0.0 > 1.0.0-rc.1.
	switch {
	case len(va.pre) == 0 && len(vb.pre) == 0:
		return 0, nil
	case len(va.pre) == 0:
		return 1, nil
	case len(vb.pre) == 0:
		return -1, nil
	}

	for i := 0; i < len(va.pre) && i < len(vb.pre); i++ {
		c, ok := compareIdentifier(va.pre[i], vb.pre[i])
		if !ok {
			return 0, fmt.Errorf("无法比较预发布标记 %q 与 %q", va.pre[i], vb.pre[i])
		}
		if c != 0 {
			return c, nil
		}
	}
	switch {
	case len(va.pre) < len(vb.pre):
		return -1, nil
	case len(va.pre) > len(vb.pre):
		return 1, nil
	}
	return 0, nil
}

// compareIdentifier orders one pre-release identifier pair. Numeric identifiers
// compare as numbers and rank below alphanumeric ones, as semver specifies.
func compareIdentifier(a, b string) (int, bool) {
	na, aNum := numericIdentifier(a)
	nb, bNum := numericIdentifier(b)
	switch {
	case aNum && bNum:
		switch {
		case na < nb:
			return -1, true
		case na > nb:
			return 1, true
		}
		return 0, true
	case aNum:
		return -1, true
	case bNum:
		return 1, true
	}
	return strings.Compare(a, b), true
}

func numericIdentifier(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}
