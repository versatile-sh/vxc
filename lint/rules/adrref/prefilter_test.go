package adrref

import "testing"

func TestPrefilterKeepsEveryMatch(t *testing.T) {
	alphabet := []string{"a", "A", "d", "D", "r", "R", "-", "/", "s", "1", " ", "_", "K", "ſ"}
	var walk func(prefix string, depth int)
	walk = func(prefix string, depth int) {
		if matches([]byte(prefix)) != pattern.MatchString(prefix) {
			t.Fatalf("matches(%q) differs from the pattern", prefix)
		}
		if depth == 0 {
			return
		}
		for _, a := range alphabet {
			walk(prefix+a, depth-1)
		}
	}
	walk("", 5)
}
