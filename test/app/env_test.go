package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
)

func without(env []string, names ...string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(names, name) {
			out = append(out, kv)
		}
	}
	return out
}

func entries(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	if err := filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestConcurrentCallsWithDifferentEnvEachSeeOnlyTheirOwn(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{
		"tag/a.go":        "//go:build a\n\npackage tag\n\nconst Tag = \"a\"\n",
		"tag/b.go":        "//go:build b\n\npackage tag\n\nconst Tag = \"b\"\n",
		"tag/c.go":        "//go:build !a && !b\n\npackage tag\n\nconst Tag = \"c\"\n",
		"tag/tag_test.go": "package tag\n\nimport \"testing\"\n\nfunc TestTag(t *testing.T) { t.Logf(\"TAG=%s\", Tag) }\n",
	})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "tags")
	base := without(os.Environ(), "GOFLAGS", "VXTEST_CACHE", "TMPDIR", "XDG_CACHE_HOME")
	cacheA, cacheB, poison := t.TempDir(), t.TempDir(), t.TempDir()
	tmpA, tmpB, xdgA, xdgB := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	envA := append(slices.Clone(base), "GOFLAGS=-tags=a", "VXTEST_CACHE="+cacheA, "TMPDIR="+tmpA, "XDG_CACHE_HOME="+xdgA)
	envB := append(slices.Clone(base), "GOFLAGS=-tags=b", "VXTEST_CACHE="+cacheB, "TMPDIR="+tmpB, "XDG_CACHE_HOME="+xdgB)
	poisonTmp, poisonHome, poisonXDG, poisonPath := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("GOFLAGS", "-tags=poison")
	t.Setenv("VXTEST_CACHE", poison)
	t.Setenv("TMPDIR", poisonTmp)
	t.Setenv("HOME", poisonHome)
	t.Setenv("XDG_CACHE_HOME", poisonXDG)
	t.Setenv("PATH", poisonPath)
	before := os.Environ()

	stop, watched, touched := make(chan struct{}), make(chan bool, 1), make(chan []string, 1)
	go func() {
		same := true
		var seen []string
		for {
			select {
			case <-stop:
				watched <- same
				touched <- seen
				return
			default:
				same = same && slices.Equal(before, os.Environ())
				for _, d := range []string{poisonTmp, poisonHome, poisonXDG, poisonPath, poison} {
					if es, err := os.ReadDir(d); err == nil && len(es) > 0 {
						seen = append(seen, filepath.Join(d, es[0].Name()))
					}
				}
				time.Sleep(time.Millisecond)
			}
		}
	}()

	type result struct {
		code     int
		out, err string
	}
	results := make([]result, 6)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			env := envA
			if i%2 == 1 {
				env = envB
			}
			var out, errOut bytes.Buffer
			code := app.Test(app.WithEnv(t.Context(), env), dir, []string{"-all", "-v", "-count=1", "-trace", filepath.Join(t.TempDir(), "trace.json")}, &out, &errOut)
			results[i] = result{code, out.String(), errOut.String()}
		}()
	}
	wg.Wait()
	close(stop)
	if !<-watched {
		t.Fatal("os.Environ changed while the calls ran")
	}
	if !slices.Equal(before, os.Environ()) {
		t.Fatal("os.Environ changed after the calls")
	}
	if seen := <-touched; len(seen) > 0 {
		t.Fatalf("a call used the process environment's directories: %v", seen)
	}
	for i, r := range results {
		want, other := "TAG=a", []string{"TAG=b", "TAG=c"}
		if i%2 == 1 {
			want, other = "TAG=b", []string{"TAG=a", "TAG=c"}
		}
		if r.code != 0 || !strings.Contains(r.out, want) {
			t.Fatalf("call %d: exit %d, want %s\n%s\n%s", i, r.code, want, r.out, r.err)
		}
		for _, o := range other {
			if strings.Contains(r.out, o) {
				t.Fatalf("call %d saw %s, which is another environment's\n%s", i, o, r.out)
			}
		}
	}
	if entries(t, cacheA) == 0 || entries(t, cacheB) == 0 {
		t.Fatal("a call did not write to the cache its own environment names")
	}
	for _, d := range []string{poison, poisonTmp, poisonHome, poisonXDG, poisonPath} {
		if n := entries(t, d); n != 0 {
			t.Fatalf("%d files reached %s, which only the process environment names", n, d)
		}
	}
}
