package migrate

import "strings"

func regexGlobs(re string, dir bool) ([]string, bool) {
	s, anchor := re, ""
	switch {
	case strings.HasPrefix(s, "(^|/)"):
		s, anchor = s[5:], "/"
	case strings.HasPrefix(s, "^"):
		s, anchor = s[1:], "^"
	}
	end := strings.HasSuffix(s, "$") && !strings.HasSuffix(s, `\$`)
	s = strings.TrimSuffix(s, "$")
	alts := []string{s}
	if i := strings.IndexByte(s, '('); i >= 0 {
		j := strings.IndexByte(s[i:], ')')
		if j < 0 {
			return nil, false
		}
		alts = nil
		for a := range strings.SplitSeq(strings.TrimPrefix(s[i+1:i+j], "?:"), "|") {
			alts = append(alts, s[:i]+a+s[i+j+1:])
		}
	}
	var out []string
	for _, a := range alts {
		g, ok := altGlobs(a, anchor, end, dir)
		if !ok {
			return nil, false
		}
		out = append(out, g...)
	}
	return out, true
}

func altGlobs(a, anchor string, end, dir bool) ([]string, bool) {
	openStart, openEnd := strings.HasPrefix(a, ".*"), strings.HasSuffix(a, ".*")
	a = strings.TrimSuffix(strings.TrimPrefix(a, ".*"), ".*")
	var b strings.Builder
	for i := 0; i < len(a); i++ {
		c := a[i]
		switch {
		case c == '\\' && i+1 < len(a) && strings.IndexByte(`.-/_`, a[i+1]) >= 0:
			i++
			b.WriteByte(a[i])
		case c == '.' || c == '-' || c == '_' || c == '/' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			b.WriteByte(c)
		default:
			return nil, false
		}
	}
	lit := b.String()
	prefix := "**/*"
	switch {
	case openStart:
	case anchor == "^":
		prefix = ""
	case anchor == "/":
		prefix = "**/"
	}
	switch {
	case strings.HasSuffix(lit, "/"):
		return []string{prefix + lit + "**"}, true
	case (end || !openEnd) && strings.HasSuffix(lit, ".go"):
		return []string{prefix + lit}, true
	case end && dir:
		return []string{prefix + lit + "/**"}, true
	case end:
		return []string{prefix + lit}, true
	}
	return []string{prefix + lit + "*", prefix + lit + "*/**"}, true
}
