package m

import (
	"regexp"
	"strings"
)

var header = regexp.MustCompile(`^(\d+):`)

func headers(ls []string) int {
	n := 0
	for _, l := range ls {
		if l != "" && l[0] >= '0' && l[0] <= '9' && header.MatchString(l) {
			n++
		}
		if strings.HasPrefix(l, "#!") {
			n++
		}
	}
	return n
}
