package app_test

import (
	"strings"
	"testing"
)

func TestAShuffledRunIsNeverReplayed(t *testing.T) {
	dir := coverRepo(t, map[string]string{"go.mod": modOf, "a_test.go": "package a\n\n" + passing})
	for _, build := range []string{"go", "scheduled"} {
		if first, again, out := answers(t, dir, "-build", build, "./...", "--", "-shuffle=on"); first != 0 || again != 0 || strings.Contains(out, "(cached)") {
			t.Errorf("%s: codes %d and %d, want two runs as go test makes\n%s", build, first, again, out)
		}
	}
	t.Setenv("GOFLAGS", "-shuffle=on")
	if first, again, out := answers(t, dir, "-build", "go"); first != 0 || again != 0 || strings.Contains(out, "(cached)") {
		t.Errorf("GOFLAGS: codes %d and %d, want two runs as go test makes\n%s", first, again, out)
	}
}
