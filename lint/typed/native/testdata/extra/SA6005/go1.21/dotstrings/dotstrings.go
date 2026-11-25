package dotstrings

import . "strings"

func dotted(a, b string) bool {
	return ToLower(a) == ToLower(b)
}
