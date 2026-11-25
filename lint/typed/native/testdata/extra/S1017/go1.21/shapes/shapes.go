package shapes

import (
	"bytes"
	"strings"
	str "strings"
)

type T struct{ s string }

func trims(s, p string, t T, a []string, b, q []byte, cond bool) {
	if strings.HasPrefix(s, p) {
		s = strings.TrimPrefix(s, p)
	}
	if strings.HasSuffix(s, p) {
		s = strings.TrimSuffix(s, p)
	}
	if strings.Contains(s, p) {
		s = strings.Replace(s, p, "", -1)
	}
	if strings.Contains(s, p) {
		s = strings.ReplaceAll(s, p, "")
	}
	if strings.HasPrefix(s, p) {
		s = strings.TrimSuffix(s, p)
	}
	if bytes.HasPrefix(b, q) {
		b = bytes.TrimPrefix(b, q)
	}
	if bytes.HasSuffix(b, q) {
		b = bytes.TrimSuffix(b, q)
	}
	if bytes.Contains(b, q) {
		b = bytes.Replace(b, q, nil, -1)
	}
	if str.HasPrefix(s, p) {
		s = s[len(p):]
	}
	if strings.HasPrefix(s, "abc") {
		s = s[3:]
	}
	if strings.HasPrefix(s, "abc") {
		s = s[2:]
	}
	if strings.HasPrefix(s, "abc") {
		s = s[len("abc"):]
	}
	if strings.HasSuffix(s, p) {
		s = s[:len(s)-len(p)]
	}
	if strings.HasSuffix(s, p) {
		s = s[0 : len(s)-len(p)]
	}
	if strings.HasSuffix(s, p) {
		s = s[1 : len(s)-len(p)]
	}
	if strings.HasSuffix(s, "xy") {
		s = s[:len(s)-2]
	}
	if bytes.HasPrefix(b, []byte("ab")) {
		b = b[2:]
	}
	if bytes.HasPrefix(b, q) {
		b = b[len(q):]
	}
	if strings.HasPrefix(t.s, p) {
		t.s = t.s[len(p):]
	}
	if strings.HasPrefix(a[0], p) {
		a[0] = a[0][len(p):]
	}
	if strings.HasPrefix(a[0], p) {
		a[0] = strings.TrimPrefix(a[0], p)
	}
	if strings.HasPrefix((s), p) {
		s = s[len(p):]
	}
	if strings.HasPrefix(s, p) {
		s = s[len((p)):]
	}
	if strings.HasPrefix(s, p) {
		s = s[len(p):]
	}
	if strings.HasPrefix(s, p) {
		s = s[len(p):]
	} else {
		s = ""
	}
	if cond {
	} else if strings.HasPrefix(s, p) {
		s = s[len(p):]
	}
	if x := 1; strings.HasPrefix(s, p) {
		s = s[len(p):]
		_ = x
	}
	if strings.HasPrefix(s, p) {
		s = s[len(p):]
		println()
	}
	if strings.HasPrefix(s, p) {
		s := s[len(p):]
		_ = s
	}
	_, _, _ = s, b, t
}

func lengths(s, p string) string {
	len := func(string) int { return 0 }
	if strings.HasPrefix(s, p) {
		s = s[len(p):]
	}
	return s
}
