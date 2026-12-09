package gomod

type semver struct {
	major, minor, patch string
	short               string
	prerelease          string
	build               string
}

// Compare orders two semantic versions with a leading v: -1, 0 or +1; build metadata is ignored and an invalid
// version sorts before every valid one and equals another invalid one.
func Compare(v, w string) int {
	pv, ok1 := parseSemver(v)
	pw, ok2 := parseSemver(w)
	switch {
	case !ok1 && !ok2:
		return 0
	case !ok1:
		return -1
	case !ok2:
		return +1
	}
	if c := compareInt(pv.major, pw.major); c != 0 {
		return c
	}
	if c := compareInt(pv.minor, pw.minor); c != 0 {
		return c
	}
	if c := compareInt(pv.patch, pw.patch); c != 0 {
		return c
	}
	return comparePrerelease(pv.prerelease, pw.prerelease)
}

func canonical(v string) string {
	p, ok := parseSemver(v)
	switch {
	case !ok:
		return ""
	case p.build != "":
		return v[:len(v)-len(p.build)]
	default:
		return v + p.short
	}
}

func canonicalVersion(v string) string {
	cv := canonical(v)
	if build(v) == "+incompatible" {
		cv += "+incompatible"
	}
	return cv
}

func major(v string) string {
	p, ok := parseSemver(v)
	if !ok {
		return ""
	}
	return v[:1+len(p.major)]
}

func build(v string) string {
	p, _ := parseSemver(v)
	return p.build
}

func parseSemver(v string) (semver, bool) {
	var p semver
	if v == "" || v[0] != 'v' {
		return p, false
	}
	var ok bool
	if p.major, v, ok = semverInt(v[1:]); !ok {
		return p, false
	}
	if v == "" {
		p.minor, p.patch, p.short = "0", "0", ".0.0"
		return p, true
	}
	if v[0] != '.' {
		return p, false
	}
	if p.minor, v, ok = semverInt(v[1:]); !ok {
		return p, false
	}
	if v == "" {
		p.patch, p.short = "0", ".0"
		return p, true
	}
	if v[0] != '.' {
		return p, false
	}
	if p.patch, v, ok = semverInt(v[1:]); !ok {
		return p, false
	}
	if v != "" && v[0] == '-' {
		if p.prerelease, v, ok = semverTail(v, true); !ok {
			return p, false
		}
	}
	if v != "" && v[0] == '+' {
		if p.build, v, ok = semverTail(v, false); !ok {
			return p, false
		}
	}
	return p, v == ""
}

func semverInt(v string) (n, rest string, ok bool) {
	i := 0
	for i < len(v) && isDigit(v[i]) {
		i++
	}
	if i == 0 || v[0] == '0' && i != 1 {
		return "", "", false
	}
	return v[:i], v[i:], true
}

func semverTail(v string, pre bool) (t, rest string, ok bool) {
	i, start := 1, 1
	for i < len(v) && (!pre || v[i] != '+') {
		c := v[i]
		if !semverIdentChar(c) && c != '.' {
			return "", "", false
		}
		if c == '.' {
			if start == i || pre && badNum(v[start:i]) {
				return "", "", false
			}
			start = i + 1
		}
		i++
	}
	if start == i || pre && badNum(v[start:i]) {
		return "", "", false
	}
	return v[:i], v[i:], true
}

func semverIdentChar(c byte) bool {
	return 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || isDigit(c) || c == '-'
}

func badNum(v string) bool {
	return len(v) > 1 && v[0] == '0' && isNum(v)
}

func isNum(v string) bool {
	for i := 0; i < len(v); i++ {
		if !isDigit(v[i]) {
			return false
		}
	}
	return true
}

func compareInt(x, y string) int {
	switch {
	case x == y:
		return 0
	case len(x) != len(y):
		if len(x) < len(y) {
			return -1
		}
		return +1
	case x < y:
		return -1
	default:
		return +1
	}
}

func comparePrerelease(x, y string) int {
	switch {
	case x == y:
		return 0
	case x == "":
		return +1
	case y == "":
		return -1
	}
	for x != "" && y != "" {
		var dx, dy string
		dx, x = nextIdent(x[1:])
		dy, y = nextIdent(y[1:])
		if dx == dy {
			continue
		}
		nx, ny := isNum(dx), isNum(dy)
		switch {
		case nx != ny:
			if nx {
				return -1
			}
			return +1
		case nx && len(dx) != len(dy):
			if len(dx) < len(dy) {
				return -1
			}
			return +1
		case dx < dy:
			return -1
		default:
			return +1
		}
	}
	if x == "" {
		return -1
	}
	return +1
}

func nextIdent(x string) (ident, rest string) {
	i := 0
	for i < len(x) && x[i] != '.' {
		i++
	}
	return x[:i], x[i:]
}
