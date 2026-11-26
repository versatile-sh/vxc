package mirror

import "strings"

func helper(b []byte) int {
	return strings.Compare(string(b), string(b)) // want `avoid allocations with bytes\.Compare`
}
