package resultcache

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
)

func sumFmt(parts ...string) cache.Key {
	h := sha256.New()
	for _, p := range parts {
		fmt.Fprintf(h, "%d:%s\n", len(p), p)
	}
	return cache.Key(h.Sum(nil))
}

func walk(main *load.Package, seen map[*load.Package]bool, visit func(*load.Package)) {
	for _, q := range main.Imported {
		if seen[q] {
			continue
		}
		seen[q] = true
		visit(q)
		walk(q, seen, visit)
	}
}

func keysWalk(s *Sources, pkgs []*load.Package) map[string]cache.Key {
	s.files = NewFileHashes(time.Now)
	out := map[string]cache.Key{}
	for _, p := range pkgs {
		tested, isMain := strings.CutSuffix(p.ImportPath, ".test")
		if !isMain || !slices.Equal(p.GoFiles, []string{"_testmain.go"}) {
			continue
		}
		var parts []string
		ok := true
		walk(p, map[*load.Package]bool{p: true}, func(q *load.Package) {
			h, err := s.pkgHash(q, make([]byte, hashBuffer))
			if err != nil || q.Err != nil || s.cgoSpoils(q) {
				ok = false
			}
			parts = append(parts, string(h))
		})
		if !ok {
			continue
		}
		slices.Sort(parts)
		out[tested] = sumFmt(append(append([]string{"vxtest-src-v1"}, s.Salt...), parts...)...)
	}
	return out
}

func spawnersWalk(pkgs []*load.Package) map[string]bool {
	out := map[string]bool{}
	for _, p := range pkgs {
		tested, isMain := strings.CutSuffix(p.ImportPath, ".test")
		if !isMain {
			continue
		}
		walk(p, map[*load.Package]bool{p: true}, func(q *load.Package) {
			if !q.Standard && (slices.Contains(q.Imports, "os/exec") || slices.Contains(q.Imports, "plugin")) {
				out[tested] = true
			}
		})
	}
	return out
}

func graph(n int) []*load.Package {
	var all []*load.Package
	for i := range n {
		p := &load.Package{ImportPath: fmt.Sprintf("ex.com/p%d", i), Name: "p"}
		if i%7 == 3 {
			p.Imports = []string{"os/exec"}
		}
		if i%11 == 5 {
			p.Standard = true
			p.Imports = []string{"os/exec"}
		}
		for j := 1; j <= 4 && i-j*3 >= 0; j++ {
			p.Imported = append(p.Imported, all[i-j*3])
		}
		all = append(all, p)
	}
	for i := 0; i < n; i += 5 {
		all = append(all, &load.Package{ImportPath: all[i].ImportPath + ".test", Name: "main", GoFiles: []string{"_testmain.go"}, Imported: []*load.Package{all[i], all[max(0, i-1)]}})
	}
	return all
}

func TestKeysMatchWalk(t *testing.T) {
	pkgs := graph(600)
	for _, p := range pkgs {
		p.Standard = true
	}
	pkgs[40].Err = errors.New("broken")
	pkgs[100].Cgo = true
	pkgs[100].Standard = false
	pkgs[100].Dir = "/nonexistent/x"
	s := &Sources{Now: time.Now, Salt: []string{"a=b", "c=d"}}
	want := keysWalk(s, pkgs)
	got := s.Keys(pkgs)
	if len(want) < 20 || len(got) != len(want) {
		t.Fatalf("got %d keys, want %d", len(got), len(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s: key differs", k)
		}
	}
}

func TestSumMatchesFprintf(t *testing.T) {
	for _, parts := range [][]string{nil, {""}, {"a", "bb", "ccc\n"}, {strings.Repeat("x", 1234), "y"}} {
		if got, want := sum(parts...), sumFmt(parts...); got != want {
			t.Fatalf("%q: %x != %x", parts, got, want)
		}
	}
}

func TestSpawnersMatchWalk(t *testing.T) {
	pkgs := graph(400)
	got, want := Spawners(pkgs), spawnersWalk(pkgs)
	if len(want) == 0 || len(got) != len(want) {
		t.Fatalf("got %d spawners, want %d", len(got), len(want))
	}
	for k := range want {
		if !got[k] {
			t.Fatalf("%s missing", k)
		}
	}
}

func TestInputOrderMatchesJoinedCompare(t *testing.T) {
	ops := []string{"open", "openfile", "stat", "stats", "getenv", "chdir", "list", "listdir", "o"}
	names := []string{"a", "a b", "a/b", "", "b", "ab", "a\tb", "testdata/x", "x y z"}
	var all []Input
	for _, o := range ops {
		for _, n := range names {
			all = append(all, Input{Op: o, Name: n})
		}
	}
	for _, a := range all {
		for _, b := range all {
			want := strings.Compare(a.Op+" "+a.Name, b.Op+" "+b.Name)
			got := cmp.Or(strings.Compare(a.Op, b.Op), strings.Compare(a.Name, b.Name))
			if got != want {
				t.Fatalf("%v vs %v: got %d, want %d", a, b, got, want)
			}
		}
	}
}

func TestSumKindBodyMatchesSum(t *testing.T) {
	for _, body := range []string{"", "x", "line\nline\n", strings.Repeat("z", 5000)} {
		if got, want := sumKindBody("file 644", []byte(body)), sum("file 644", body); got != want {
			t.Fatalf("%q: differs", body[:min(len(body), 10)])
		}
	}
}
