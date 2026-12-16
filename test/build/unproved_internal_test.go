//go:build linux && amd64

package build

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

type patched struct {
	t       *testing.T
	l       *PatchLinks
	version string
	stock   string
}

func newPatched(t *testing.T, l *PatchLinks) *patched {
	t.Helper()
	v, err := l.version(l.Linker)
	if err != nil {
		t.Fatal(err)
	}
	stock := filepath.Join(t.TempDir(), "stock")
	return &patched{t: t, l: l, version: v, stock: stock}
}

func (p *patched) links(binary string) {
	p.t.Helper()
	script := "#!/bin/sh\nprintf %s '" + binary + "' > \"$2\"\n"
	if err := os.WriteFile(p.stock, []byte(script), 0o700); err != nil {
		p.t.Fatal(err)
	}
}

func (p *patched) patch(pkg, saved, binary, kind string) {
	p.t.Helper()
	dir := p.t.TempDir()
	bin, slot := filepath.Join(dir, "x.test"), filepath.Join(p.l.Dir, "slot "+pkg[2:])
	at := filepath.Join(slot, saved)
	if err := errors.Join(os.MkdirAll(at, 0o750), os.WriteFile(bin, []byte(binary), 0o700)); err != nil {
		p.t.Fatal(err)
	}
	p.l.mark(pkg, p.version)
	p.l.choose(linkInput{pkg: pkg, linker: p.stock, files: map[string]string{"main": bin}, env: os.Environ(), settled: compiler{}.settled}, slot, at, p.version, bin, []string{kind})
}

func nextRun(t *testing.T, l *PatchLinks) (next *PatchLinks, news string) {
	t.Helper()
	l.release()
	next = NewPatchLinks(l.PatchConfig)
	news = next.Open(l.Dir)
	next.release()
	return next, news
}

func finishForTest(t *testing.T, l *PatchLinks, results string) error {
	t.Helper()
	l.Finish(results, func(string) error { return nil })
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	return workerForTest(l.Dir, 1<<40).Run(ctx)
}

func TestAComparisonThatDiffersDropsTheResultsOfPackagesThatWereNotCompared(t *testing.T) {
	for _, tc := range []struct{ name, stock string }{{"differs", "right"}, {"same", "patched b"}} {
		t.Run(tc.name, func(t *testing.T) {
			differs := tc.name == "differs"
			l := patchLinksForTest(t, CheckSome)
			p := newPatched(t, l)
			p.links(tc.stock)
			proper := cache.Dir(t.TempDir())
			ka, kb := cache.Key{1}, cache.Key{2}
			p.patch("m/b", "saved", "patched b", "kind 1")
			p.patch("m/a", "saved", "WRONG a", "kind 2")
			if len(l.jobs) != 1 || l.jobs[0].Package != "m/b" {
				t.Fatalf("%d comparisons, want one, of m/b", len(l.jobs))
			}
			keptB := filepath.Join(t.TempDir(), "kept", "b")
			if dir, _ := l.BinaryDir("m/b", keptB, 1); dir == "" {
				t.Fatal("a patched binary goes to the proven ones")
			}
			dirA, _ := l.BinaryDir("m/a", "nowhere", 1)
			binA := filepath.Join(dirA, "a")
			err := errors.Join(l.ResultsOf("m/a", proper).Put(ka, []byte("ok a")), l.ResultsOf("m/b", proper).Put(kb, []byte("ok b")), os.MkdirAll(filepath.Dir(binA), 0o750), os.WriteFile(binA, []byte("WRONG a"), 0o700))
			if err != nil {
				t.Fatal(err)
			}
			if _, ok, _ := proper.Get(ka); ok {
				t.Fatal("an unproved result reached the result cache")
			}
			before, _ := nextRun(t, l)
			if v, ok, _ := before.Results(proper).Get(ka); !ok || string(v) != "ok a" {
				t.Fatalf("the next run does not see the stored result: %q", v)
			}
			err = finishForTest(t, l, string(proper))
			if (err != nil) != differs {
				t.Fatalf("comparison: %v", err)
			}
			after, news := nextRun(t, l)
			_, seenA, _ := after.Results(proper).Get(ka)
			_, provenB, _ := proper.Get(kb)
			_, binErr := os.Stat(binA)
			_, keptErr := os.Stat(keptB)
			if seenA == differs || (binErr == nil) == differs || len(after.BinaryDirs()) == 0 != differs {
				t.Errorf("a, never compared: result seen %v, binary there %v", seenA, binErr == nil)
			}
			if provenB == differs || (keptErr == nil) == differs {
				t.Errorf("b, compared: result proven %v, binary kept %v", provenB, keptErr == nil)
			}
			if _, ok, _ := proper.Get(ka); ok {
				t.Error("the result of a was proven by the comparison of b")
			}
			if (news != "") != differs || after.isOff(p.version) != differs || strings.Contains(news, "\n") {
				t.Errorf("news %q, off %v", news, after.isOff(p.version))
			}
			if _, again := nextRun(t, l); again != "" {
				t.Errorf("told twice: %q", again)
			}
		})
	}
}

func TestWhatARunningRunStoresAfterADifferenceIsNeverSeen(t *testing.T) {
	running := patchLinksForTest(t, CheckSome)
	p := newPatched(t, running)
	p.patch("m/a", "saved", "WRONG a", "kind")
	proper := cache.Dir(t.TempDir())
	turnOff(running.Dir, p.version, "differs")
	next, news := nextRun(t, running)
	if news == "" {
		t.Fatal("the next run says nothing")
	}
	bin, _ := running.BinaryDir("m/a", "", 1)
	if err := errors.Join(running.ResultsOf("m/a", proper).Put(cache.Key{1}, []byte("ok")), os.MkdirAll(bin, 0o750)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(bin); err != nil {
		t.Fatal("the running run did not bring the folder back, so this shows nothing")
	}
	unseen := func(name string, l *PatchLinks) {
		t.Helper()
		if _, ok, _ := l.Results(proper).Get(cache.Key{1}); ok {
			t.Errorf("%s uses a result of a version that is off", name)
		}
		if dirs := l.BinaryDirs(); len(dirs) != 0 {
			t.Errorf("%s uses binaries of a version that is off: %v", name, dirs)
		}
	}
	unseen("the run that had cleaned up already", next)
	last, _ := nextRun(t, running)
	unseen("the one after it", last)
	if _, err := os.Stat(bin); err == nil {
		t.Error("the folder that came back is never removed")
	}
}

func TestABinaryTakenFromTheUnprovedOnesStaysUnproved(t *testing.T) {
	l := patchLinksForTest(t, CheckSome)
	p := newPatched(t, l)
	p.patch("m/a", "saved", "a", "kind")
	dir, _ := l.BinaryDir("m/a", "", 1)
	next, _ := nextRun(t, l)
	if dirs := next.BinaryDirs(); len(dirs) != 1 || dirs[0] != dir {
		t.Fatalf("binaries in %v, want %s", dirs, dir)
	}
	next.Took("m/a", dir)
	proper := cache.Dir(t.TempDir())
	if err := next.ResultsOf("m/a", proper).Put(cache.Key{1}, []byte("ok")); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := proper.Get(cache.Key{1}); ok {
		t.Fatal("the result of an unproved binary counts as proven")
	}
}

func TestOneComparisonPerRunAndTheMostNeededFirst(t *testing.T) {
	l := patchLinksForTest(t, CheckSome)
	p := newPatched(t, l)
	p.links("binary")
	run := func(pkgs ...[3]string) string {
		t.Helper()
		now, _ := nextRun(t, l)
		q := &patched{t, now, p.version, p.stock}
		for _, x := range pkgs {
			q.patch(x[0], x[1], "binary", x[2])
		}
		if len(now.jobs) > 1 {
			t.Fatalf("%d comparisons in one run", len(now.jobs))
		}
		compared := ""
		if len(now.jobs) > 0 {
			compared = now.jobs[0].Package
		}
		if err := finishForTest(t, now, t.TempDir()); err != nil {
			t.Fatal(err)
		}
		return compared
	}
	a, b, c := [3]string{"m/a", "saved", "body"}, [3]string{"m/b", "saved", "body"}, [3]string{"m/c", "saved", "grown"}
	for i, want := range []string{"m/a", "m/c", "m/b"} {
		if i == 0 {
			if got := run(a); got != want {
				t.Fatalf("first patch: compared %q", got)
			}
			continue
		}
		if got := run(a, b, c); got != want {
			t.Fatalf("run %d compared %q, want %q: a new kind comes before a saved link, one that was left out stays due", i, got, want)
		}
	}
	counted := 0
	for range 2 * checkEvery {
		if run(a) != "" {
			counted++
		}
	}
	if counted != 2 {
		t.Errorf("%d comparisons in %d patches with nothing new, want 2", counted, 2*checkEvery)
	}
}
