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
	base := without(os.Environ(), "GOFLAGS", "VXTEST_CACHE")
	cacheA, cacheB, poison := t.TempDir(), t.TempDir(), t.TempDir()
	envA := append(slices.Clone(base), "GOFLAGS=-tags=a", "VXTEST_CACHE="+cacheA)
	envB := append(slices.Clone(base), "GOFLAGS=-tags=b", "VXTEST_CACHE="+cacheB)
	t.Setenv("GOFLAGS", "-tags=poison")
	t.Setenv("VXTEST_CACHE", poison)
	before := os.Environ()

	stop, watched := make(chan struct{}), make(chan bool, 1)
	go func() {
		same := true
		for {
			select {
			case <-stop:
				watched <- same
				return
			default:
				same = same && slices.Equal(before, os.Environ())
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
			code := app.Test(app.WithEnv(t.Context(), env), dir, []string{"-all", "-v", "-count=1"}, &out, &errOut)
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
	if n := entries(t, poison); n != 0 {
		t.Fatalf("%d files reached the process environment's cache", n)
	}
}
