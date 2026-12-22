package app_test

import (
	"slices"
	"strings"
	"testing"
)

func TestAnUnusedDirectiveIsJudgedWithTheSourceOfItsOwnFile(t *testing.T) {
	bodies := map[string]string{
		"long":      "package m\n\nvar plainMarker = \"" + strings.Repeat("0", 600) + "\"\n",
		"directive": "package m\n\nvar x = 1 //nolint:gochecknoinits\n",
		"other":     "package m\n\nvar otherMarker = \"nolint\"\n",
	}
	for _, order := range [][]string{{"long", "directive", "other"}, {"directive", "long", "other"}} {
		files := map[string]string{
			"go.mod":        "module example.com/m\n\ngo 1.24\n",
			".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, nolintlint]\n  exclusions:\n    rules:\n      - linters: [nolintlint]\n        source: otherMarker\n",
		}
		for i, body := range order {
			files[string(rune('a'+i))+".go"] = bodies[body]
		}
		dir, cache := t.TempDir(), t.TempDir()
		write(t, dir, files)
		at := string(rune('a'+slices.Index(order, "directive"))) + ".go:3:"
		for run := range 2 {
			out, errOut, err := lintIn(dir, "-cache-dir", cache, "-workers", "1", "-delegate=false")
			if !found(err) || strings.Count(out, "is unused for linter") != 1 || !strings.Contains(out, at) {
				t.Errorf("%v, run %d: want one unused directive at %s: %v\n%s%s", order, run+1, at, err, out, errOut)
			}
		}
	}
}
