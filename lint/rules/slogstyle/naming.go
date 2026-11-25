package slogstyle

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func separator(r rune) bool {
	return r == '_' || r == '-' || r == '.' || unicode.IsSpace(r)
}

func words(key string) []string {
	rs := []rune(key)
	var out []string
	start := -1
	flush := func(end int) {
		if start >= 0 {
			out = append(out, string(rs[start:end]))
			start = -1
		}
	}
	for i, r := range rs {
		if separator(r) {
			flush(i)
			continue
		}
		if start >= 0 {
			prev := rs[i-1]
			next := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			switch {
			case unicode.IsUpper(r) && (unicode.IsLower(prev) || unicode.IsDigit(prev) || unicode.IsUpper(prev) && next):
				flush(i)
			case unicode.IsDigit(prev) && !unicode.IsLetter(r) && !unicode.IsDigit(r):
				flush(i)
			}
		}
		if start < 0 {
			start = i
		}
	}
	flush(len(rs))
	return out
}

func title(w string) string {
	r, n := utf8.DecodeRuneInString(w)
	return string(unicode.ToUpper(r)) + strings.ToLower(w[n:])
}

func inCase(key, kind string) bool {
	ws := words(key)
	var b strings.Builder
	for i, w := range ws {
		switch kind {
		case "snake", "kebab":
			if i > 0 && kind == "snake" {
				b.WriteByte('_')
			} else if i > 0 {
				b.WriteByte('-')
			}
			b.WriteString(strings.ToLower(w))
		case "camel":
			if i == 0 {
				b.WriteString(strings.ToLower(w))
			} else {
				b.WriteString(title(w))
			}
		case "pascal":
			b.WriteString(title(w))
		}
	}
	if last, _ := utf8.DecodeLastRuneInString(key); len(ws) > 0 && separator(last) {
		switch kind {
		case "snake":
			b.WriteByte('_')
		case "kebab":
			b.WriteByte('-')
		}
	}
	return b.String() == key
}

func caseName(kind string) string {
	switch kind {
	case "snake":
		return "snake_case"
	case "kebab":
		return "kebab-case"
	case "camel":
		return "camelCase"
	}
	return "PascalCase"
}
