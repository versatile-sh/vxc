package config

import (
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"
)

func referenceRel[O any](c *Config[O], file string) string {
	if c == nil {
		return filepath.ToSlash(file)
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return filepath.ToSlash(file)
	}
	rel, err := filepath.Rel(c.Dir, abs)
	if err != nil {
		return filepath.ToSlash(file)
	}
	return filepath.ToSlash(rel)
}

func TestRelEqualsTheReference(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	parts := []string{"a", "b", "ab", "..", ".", "", "x.go", "a b"}
	dirs := []string{"/", "/a", "/a/b", "/a/b/", "/a//b", "a", "a/b", "", ".", "/a/ab", "/a/b/.."}
	join := func(prefix string, n int) string {
		segs := make([]string, r.IntN(n+1))
		for i := range segs {
			segs[i] = parts[r.IntN(len(parts))]
		}
		return prefix + strings.Join(segs, "/")
	}
	for range 100000 {
		c := &Config[struct{}]{Dir: dirs[r.IntN(len(dirs))]}
		prefixes := []string{"/", "", "/a/b/", "/a/b", "/a/", c.Dir + "/", c.Dir}
		file := join(prefixes[r.IntN(len(prefixes))], 5)
		if got, want := c.Rel(file), referenceRel(c, file); got != want {
			t.Fatalf("Dir %q Rel(%q) = %q, reference %q", c.Dir, file, got, want)
		}
	}
}

func BenchmarkRel(b *testing.B) {
	c := &Config[struct{}]{Dir: "/home/user/work/kubernetes"}
	file := "/home/user/work/kubernetes/staging/src/k8s.io/apiserver/pkg/endpoints/handlers/negotiation/negotiate.go"
	b.ReportAllocs()
	for b.Loop() {
		c.Rel(file)
	}
}
