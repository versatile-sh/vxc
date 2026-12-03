package breaking_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestResultCache(t *testing.T) {
	t.Run("read-only cache directory runs without the cache and warns", func(t *testing.T) {
		dir := materialize(t, map[string]string{"go.mod": goMod, "m.go": undoc})
		cache := t.TempDir()
		chmod(t, cache, 0o500)
		t.Cleanup(func() { chmod(t, cache, 0o700) })
		for range 2 {
			r := run(t, dir, []string{"XDG_CACHE_HOME=" + cache}, "-rules", docRule, ".")
			noCrash(t, r)
			if r.exit != 1 || !strings.Contains(r.stdout, "m.go:3:6") || !strings.Contains(r.stderr, "warning: running without the result cache") || !strings.Contains(r.stderr, "cached=0") {
				t.Fatalf("exit=%d stdout=%q stderr=%q", r.exit, r.stdout, r.stderr)
			}
		}
	})
	t.Run("no cache directory at all runs without the cache and warns", func(t *testing.T) {
		dir := materialize(t, map[string]string{"go.mod": goMod, "m.go": undoc})
		r := run(t, dir, []string{"XDG_CACHE_HOME=", "HOME="}, "-rules", docRule, ".")
		noCrash(t, r)
		if r.exit != 1 || !strings.Contains(r.stdout, "m.go:3:6") || !strings.Contains(r.stderr, "warning: running without the result cache") {
			t.Fatalf("exit=%d stdout=%q stderr=%q", r.exit, r.stdout, r.stderr)
		}
	})
	t.Run("every cache file corrupt is ignored and rewritten", func(t *testing.T) {
		dir := materialize(t, map[string]string{"go.mod": goMod, "m.go": undoc, "n.go": "package m\n"})
		env := []string{"XDG_CACHE_HOME=" + t.TempDir()}
		want := run(t, dir, env, "-rules", docRule, ".")
		cacheDir := strings.TrimPrefix(env[0], "XDG_CACHE_HOME=")
		n := 0
		err := filepath.WalkDir(cacheDir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				n++
				return os.WriteFile(p, []byte("\x00garbage"), 0o600)
			}
			return err
		})
		if err != nil || n == 0 {
			t.Fatalf("corrupted %d files: %v", n, err)
		}
		for _, wantCached := range []string{"cached=0", "cached=2"} {
			got := run(t, dir, env, "-rules", docRule, ".")
			noCrash(t, got)
			if got.exit != want.exit || got.stdout != want.stdout || !strings.Contains(got.stderr, wantCached) {
				t.Fatalf("exit=%d stdout=%q stderr=%q, want %s", got.exit, got.stdout, got.stderr, wantCached)
			}
		}
	})
	t.Run("another vxlint binary lints every file again", func(t *testing.T) {
		dir := materialize(t, map[string]string{"go.mod": goMod, "m.go": undoc, "n.go": "package m\n"})
		env := []string{"XDG_CACHE_HOME=" + t.TempDir()}
		run(t, dir, env, "-rules", docRule, ".")
		if r := run(t, dir, env, "-rules", docRule, "."); !strings.Contains(r.stderr, "cached=2") {
			t.Fatalf("second run: %s", r.stderr)
		}
		other := filepath.Join(t.TempDir(), "vxlint")
		b, err := os.ReadFile(binary)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(other, append(b, "another build"...), 0o700); err != nil {
			t.Fatal(err)
		}
		if r := runBinary(t, other, dir, env, "-rules", docRule, "."); r.exit != 1 || !strings.Contains(r.stderr, "cached=0") {
			t.Fatalf("other binary: exit=%d %s", r.exit, r.stderr)
		}
	})
	t.Run("concurrent runs on one cache print the same findings", func(t *testing.T) {
		dir := racyModule(t)
		env := []string{"XDG_CACHE_HOME=" + t.TempDir()}
		want := run(t, dir, []string{"XDG_CACHE_HOME=" + t.TempDir()}, "-no-cache", ".")
		var wg sync.WaitGroup
		for i := range 12 {
			wg.Go(func() {
				args := []string{"."}
				if i%3 == 0 {
					args = []string{"-full-parse", "."}
				}
				got := run(t, dir, env, args...)
				if got.exit != want.exit || got.stdout != want.stdout {
					t.Errorf("run %d: exit=%d, output differs from -no-cache\n%.400s", i, got.exit, got.stderr)
				}
			})
		}
		wg.Wait()
		if r := run(t, dir, env, "."); r.stdout != want.stdout || !strings.Contains(r.stderr, "cached=240") {
			t.Fatalf("after the concurrent runs: %s", r.stderr)
		}
	})
}
