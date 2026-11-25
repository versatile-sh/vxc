package dot

import . "strings"

func dotted(s, p string) string {
	if HasPrefix(s, p) {
		s = TrimPrefix(s, p)
	}
	if HasSuffix(s, p) {
		s = s[:len(s)-len(p)]
	}
	return s
}
