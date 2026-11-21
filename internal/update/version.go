package update

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// version is a parsed semantic version. Missing minor/patch components default
// to 0, so "v1.2" parses as 1.2.0. Build metadata ("+sha") is ignored, as
// semver requires; pre-release identifiers order before the matching release.
type version struct {
	major, minor, patch int
	pre                 []string
}

// parseVersion parses a semver-ish tag such as "v0.4.0", "0.4.0" or
// "v0.4.0-rc1". A leading "v"/"V" and a trailing "+build" are tolerated so
// real GitHub tags (which are not always strict semver) still compare.
func parseVersion(s string) (version, error) {
	var v version
	s = strings.TrimSpace(s)
	if s == "" {
		return v, errors.New("空版本号")
	}
	s = strings.TrimPrefix(strings.TrimPrefix(s, "v"), "V")

	// Build metadata is not part of precedence.
	if i := strings.IndexByte(s, '+'); i >= 0 {
		s = s[:i]
	}

	var pre string
	hasPre := false
	if i := strings.IndexByte(s, '-'); i >= 0 {
		pre = s[i+1:]
		s = s[:i]
		hasPre = true
	}

	parts := strings.Split(s, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return v, fmt.Errorf("版本核心应为 1-3 段数字，得到 %q", s)
	}
	nums := [3]int{}
	for i, p := range parts {
		if p == "" {
			return v, fmt.Errorf("版本 %q 有空段", s)
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return v, fmt.Errorf("版本 %q 含非数字字符 %q", s, string(r))
			}
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return v, fmt.Errorf("版本段 %q 不是整数: %w", p, err)
		}
		nums[i] = n
	}
	v.major, v.minor, v.patch = nums[0], nums[1], nums[2]

	if hasPre {
		if pre == "" {
			return v, errors.New("版本以 - 结尾，缺少预发布标识")
		}
		ids := strings.Split(pre, ".")
		for _, id := range ids {
			if id == "" {
				return v, fmt.Errorf("预发布标识 %q 有空段", pre)
			}
		}
		v.pre = ids
	}
	return v, nil
}

// compare returns -1, 0 or 1 when a is older than, equal to, or newer than b.
func (a version) compare(b version) int {
	if c := compareInt(a.major, b.major); c != 0 {
		return c
	}
	if c := compareInt(a.minor, b.minor); c != 0 {
		return c
	}
	if c := compareInt(a.patch, b.patch); c != 0 {
		return c
	}
	// A pre-release sorts before the release it leads up to: 0.4.0-rc1 < 0.4.0.
	if len(a.pre) == 0 && len(b.pre) == 0 {
		return 0
	}
	if len(a.pre) == 0 {
		return 1
	}
	if len(b.pre) == 0 {
		return -1
	}
	for i := 0; i < len(a.pre) && i < len(b.pre); i++ {
		if c := comparePreID(a.pre[i], b.pre[i]); c != 0 {
			return c
		}
	}
	// All shared identifiers equal: the longer list is newer (rc1 < rc1.1).
	return compareInt(len(a.pre), len(b.pre))
}

func compareInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// comparePreID compares one pre-release identifier: numeric identifiers compare
// numerically, numeric sorts before alphanumeric, and alphanumeric compares
// bytewise — the ordering semver §11 specifies.
func comparePreID(a, b string) int {
	an, aNum := parsePreNumber(a)
	bn, bNum := parsePreNumber(b)
	switch {
	case aNum && bNum:
		return compareInt(an, bn)
	case aNum:
		return -1
	case bNum:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

func parsePreNumber(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}
