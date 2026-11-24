package m

import "regexp"

func inTest(ls []string) {
	for range ls {
		_ = regexp.MustCompile(`t`)
	}
}
