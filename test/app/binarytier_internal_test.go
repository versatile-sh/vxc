package app

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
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
		return b.replayEqual(nil, store, newSteady(nil, nil, nil, nil, time.Now()).hold(p, false, time.Now()), resultcache.ArgsKey(k, rf.test), k, binary("new", at), p, rf, &out, io.Discard), out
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

func TestTheResultOfAnUnprovedBinaryAnswersForAnEqualOneAndGoesWithItsLinker(t *testing.T) {
	for _, linked := range []string{"in full", "by the same linker"} {
		t.Run(linked, func(t *testing.T) {
			links, root := t.TempDir(), t.TempDir()
			if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
				t.Skip("patched linking is for linux/amd64")
			}
			patch := build.NewPatchLinks(build.PatchConfig{Linker: "link", Now: time.Now})
			if patch == nil {
				t.Fatal("no patched linking here")
			}
			if why := patch.Open(links); why != "" {
				t.Fatal(why)
			}
			unproved, proven := filepath.Join(links, "unproved", "v1"), cache.Dir(t.TempDir())
			p, rf := &load.Package{ImportPath: "example.com/p", Dir: root}, goFlags{json: true, test: []string{"-test.timeout=10m"}}
			results := func(s cache.Store) resultcache.Results {
				return resultcache.Results{Store: s, Root: root, Getenv: func(string) (string, bool) { return "", false }}
			}
			name := func(k byte) cache.Key { return resultcache.ArgsKey(cache.Key{k}, rf.test) }
			binary := func(code string) string {
				path := filepath.Join(t.TempDir(), "bin")
				if err := os.WriteFile(path, []byte(code), 0o600); err != nil {
					t.Fatal(err)
				}
				return path
			}
			err := errors.Join(binaries(filepath.Join(unproved, "bin")).keep(nil, p.ImportPath, cache.Key{1}, binary("code"), false),
				results(cache.Dir(filepath.Join(unproved, "results"))).Put(name(1), nil, resultcache.Result{Package: p.ImportPath, Output: []byte("PASS\n"), Profile: []byte("profile")}))
			if err != nil {
				t.Fatal(err)
			}
			if linked != "in full" {
				patch.Took(p.ImportPath, filepath.Join(unproved, "bin"))
			}
			replay := func(k byte, code string) bool {
				var out outcome
				store := results(patch.ResultsOf(p.ImportPath, patch.Results(proven)))
				h := newSteady(nil, nil, nil, nil, time.Now()).hold(p, false, time.Now())
				return binaries(t.TempDir()).replayEqual(patch, store, h, name(k), cache.Key{k}, binary(code), p, rf, &out, io.Discard) && out.cached
			}
			whole := func(s cache.Store, k byte) bool {
				r, err := results(s).Get(name(k), true)
				if err != nil {
					return false
				}
				profile, ok := results(s).Profile(r)
				return ok && string(r.Output) == "PASS\n" && string(profile) == "profile"
			}
			if replay(2, "edit") {
				t.Fatal("another program took the result")
			}
			if !replay(3, "code") {
				t.Fatal("the same program ran again, because no comparison had confirmed the binary of the run before")
			}
			if got := whole(proven, 3); got != (linked == "in full") {
				t.Fatalf("a result for a binary linked %s is whole in the result cache: %v", linked, got)
			}
			if err := errors.Join(os.WriteFile(filepath.Join(links, "off-v1"), []byte("it differed\n"), 0o600), os.RemoveAll(unproved)); err != nil {
				t.Fatal(err)
			}
			if replay(4, "code") {
				t.Fatal("a binary of a linker that was found wrong gave its result")
			}
			now := patch.Results(proven)
			if whole(now, 1) {
				t.Fatal("the result of the wrong linker is still there")
			}
			if _, err := results(now).Get(name(3), false); (err == nil) != (linked == "in full") || whole(now, 3) != (linked == "in full") {
				t.Fatalf("after its linker was found wrong, the result for a binary linked %s: %v, whole %v", linked, err, whole(now, 3))
			}
			if entries, err := os.ReadDir(string(proven)); linked != "in full" && (err != nil || len(entries) > 0) {
				t.Fatalf("an unproved result reached the result cache: %v %v", entries, err)
			}
		})
	}
}
