package config

import (
	"math/rand/v2"
	"path"
	"strings"
	"testing"
)

func referenceMatch(g Glob, rel string) bool {
	p := string(g)
	if !strings.Contains(p, "/") {
		p = "**/" + p
	}
	return referenceSegments(strings.Split(p, "/"), strings.Split(rel, "/"))
}

func referenceSegments(pat, name []string) bool {
	switch {
	case len(pat) == 0:
		return len(name) == 0
	case pat[0] == "**":
		for i := 0; i <= len(name); i++ {
			if referenceSegments(pat[1:], name[i:]) {
				return true
			}
		}
		return false
	case len(name) == 0:
		return false
	}
	ok, _ := path.Match(pat[0], name[0])
	return ok && referenceSegments(pat[1:], name[1:])
}

var (
	patternParts = []string{"**", "*", "a", "b", "?", "[ab]", "*.go", "x.go", "", "a*", "[", "*_test.go", "vendor", "zz_generated*"}
	nameParts    = []string{"a", "b", "x.go", "", "vendor", "a_test.go", "zz_generated.go", "ab", "["}
)

func randomPath(r *rand.Rand, parts []string, max int) string {
	segs := make([]string, r.IntN(max+1))
	for i := range segs {
		segs[i] = parts[r.IntN(len(parts))]
	}
	return strings.Join(segs, "/")
}

func TestGlobMatchEqualsTheReference(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 9))
	for range 200000 {
		g, rel := Glob(randomPath(r, patternParts, 5)), randomPath(r, nameParts, 6)
		if got, want := g.match(rel), referenceMatch(g, rel); got != want {
			t.Fatalf("Glob(%q).match(%q) = %v, reference %v", g, rel, got, want)
		}
	}
}

func FuzzGlobMatch(f *testing.F) {
	f.Add("**/*.go", "a/b/c.go")
	f.Add("vendor/**", "vendor")
	f.Add("", "")
	f.Fuzz(func(t *testing.T, pat, rel string) {
		if got, want := Glob(pat).match(rel), referenceMatch(Glob(pat), rel); got != want {
			t.Fatalf("Glob(%q).match(%q) = %v, reference %v", pat, rel, got, want)
		}
	})
}

func BenchmarkGlobMatch(b *testing.B) {
	globs := []Glob{"vendor/**", "**/zz_generated*.go", "**/*.pb.go", "third_party/**", "**/generated/**", "staging/src/k8s.io/*/testdata/**", "docs/**", "*.gen.go"}
	rel := "staging/src/k8s.io/apiserver/pkg/endpoints/handlers/negotiation/negotiate.go"
	b.ReportAllocs()
	for b.Loop() {
		anyMatch(globs, rel)
	}
}
