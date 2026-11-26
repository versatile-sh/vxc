// Package versions compares Go versions as x/tools does, for staticcheck's IR, as vxc code.
package versions

import (
	"strings"
)

// Lang returns the Go language version for version x. If x is not a valid version, Lang returns the empty string. For
// example:.
func Lang(x string) string {
	v := lang(stripGo(x))
	if v == "" {
		return ""
	}
	return x[:2+len(v)]
}

// Compare returns -1, 0, or +1 depending on whether x < y, x == y, or x > y, interpreted as Go versions. The versions x
// and y must begin with a "go" prefix: "go1.21" not "1.21".
func Compare(x, y string) int { return compare(stripGo(x), stripGo(y)) }

// IsValid reports whether the version x is valid.
func IsValid(x string) bool { return isValid(stripGo(x)) }

func stripGo(v string) string {
	v, _, _ = strings.Cut(v, "-")
	if len(v) < 2 || v[:2] != "go" {
		return ""
	}
	return v[2:]
}
