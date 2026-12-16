package app

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func TestABinaryEqualToAKeptVersionTakesItsResultAndNoOther(t *testing.T) {
	env := map[string]string{}
	root := t.TempDir()
	store := resultcache.Results{Store: cache.NewMemory(), Root: root, Getenv: func(k string) (string, bool) { v, ok := env[k]; return v, ok }}
	p, rf := &load.Package{ImportPath: "example.com/p", Dir: root}, goFlags{test: []string{"-test.timeout=10m"}}
	b, dir := binaries(t.TempDir()), t.TempDir()
	code := bytes.Repeat([]byte("code"), 200<<10)
	binary := func(name string, at int) string {
		t.Helper()
		c := bytes.Clone(code)
		if at >= 0 {
			c[at] ^= 1
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, c, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	inputs := []resultcache.Input{{Op: "getenv", Name: "MODE"}}
	keep := func(k cache.Key, at int, output string) {
		t.Helper()
		if err := b.keep(nil, p.ImportPath, k, binary(k.String()[:2], at), false); err != nil {
			t.Fatal(err)
		}
		age := time.Now().Add(-time.Hour + time.Duration(k[0])*time.Second)
		if err := os.Chtimes(filepath.Join(b.dir(p.ImportPath), k.String()), age, age); err != nil {
			t.Fatal(err)
		}
		if output == "" {
			return
		}
		if err := store.Put(resultcache.ArgsKey(k, rf.test), inputs, resultcache.Result{Package: p.ImportPath, Output: []byte(output)}); err != nil {
			t.Fatal(err)
		}
	}
	keep(cache.Key{1}, -1, "PASS\n")
	keep(cache.Key{2}, 300<<10, "other code\n")
	keep(cache.Key{3}, -1, "")
	replay := func(k cache.Key, at int, rf goFlags) (bool, outcome) {
		var out outcome
		return b.replayEqual(store, newSteady(nil, nil, nil, nil, time.Now()).hold(p, false, time.Now()), resultcache.ArgsKey(k, rf.test), k, binary("new", at), p, rf, &out, io.Discard), out
	}
	if ok, _ := replay(cache.Key{9}, 400<<10, rf); ok {
		t.Fatal("new code took an old result")
	}
	if ok, _ := replay(cache.Key{9}, -1, goFlags{test: []string{"-test.timeout=10m", "-test.short"}}); ok {
		t.Fatal("another argument took the result")
	}
	env["MODE"] = "changed"
	if ok, _ := replay(cache.Key{9}, -1, rf); ok {
		t.Fatal("a changed input took the result")
	}
	delete(env, "MODE")
	if ok, _ := replay(cache.Key{1}, -1, rf); ok {
		t.Fatal("only versions of other sources are asked, and the equal one has no result")
	}
	if ok, _ := replay(cache.Key{9}, -1, rf); !ok {
		t.Fatal("the equal version with a result must answer, though a newer equal one has none")
	}
	if _, err := store.Get(resultcache.ArgsKey(cache.Key{9}, rf.test), true); err != nil {
		t.Fatalf("the replay must answer for its own sources from now on: %v", err)
	}
	if ok, _ := replay(cache.Key{8}, 300<<10, rf); !ok {
		t.Fatal("the other version answers for its own code")
	}
}
