package app

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/resultcache"
)

type steadyModule struct {
	dir    string
	all    []*load.Package
	tested []*load.Package
	hashes *resultcache.FileHashes
}

func newSteadyModule(t *testing.T, n int, more ...func(dir string, side *load.Package)) steadyModule {
	t.Helper()
	m := steadyModule{dir: t.TempDir(), hashes: resultcache.NewFileHashes(time.Now)}
	pkg := func(name string, deps ...*load.Package) *load.Package {
		dir := filepath.Join(m.dir, name)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		p := &load.Package{ImportPath: "m/" + name, Name: name, Dir: dir, GoFiles: []string{"a.go"}, Imported: deps}
		m.write(t, name, "old")
		m.all = append(m.all, p)
		return p
	}
	base, side := pkg("base"), pkg("side")
	for _, f := range more {
		f(m.dir, side)
	}
	var mains []*load.Package
	for i := range n {
		deps := []*load.Package{base}
		if i == n-1 {
			deps = append(deps, side)
		}
		p := pkg("p"+strconv.Itoa(i), deps...)
		m.tested = append(m.tested, p)
		mains = append(mains, &load.Package{ImportPath: p.ImportPath + ".test", GoFiles: []string{"_testmain.go"}, Imported: []*load.Package{p}})
	}
	m.all = append(m.all, mains...)
	time.Sleep(30 * time.Millisecond)
	(&resultcache.Sources{Files: m.hashes}).Keys(mains)
	return m
}

func (m steadyModule) write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(m.dir, name, "a.go"), []byte("package "+name+" // "+text+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestNothingIsStoredBeforeTheSourcesWereLookedAtAgain(t *testing.T) {
	m := newSteadyModule(t, 20)
	s := newSteady(m.hashes, []func([]*load.Package) []*load.Package{m.hashes.Moved}, m.all, m.tested, time.Now())
	stored := make([][]int, len(m.tested))
	for i, p := range m.tested {
		h := s.hold(p, true, time.Now())
		for k := range 3 {
			h.store(func() { stored[i] = append(stored[i], k) })
		}
		if len(stored[i]) != 0 {
			t.Fatalf("%s was stored while the build went on", p.ImportPath)
		}
	}
	m.write(t, "side", "new")
	m.write(t, "side", "old")
	s.finish(t.Context())
	for i := range m.tested {
		want := []int{0, 1, 2}
		if i == len(m.tested)-1 {
			want = nil
		}
		if !slices.Equal(stored[i], want) {
			t.Errorf("package %d stored %v, want %v", i, stored[i], want)
		}
	}
	if s.looks != 1 {
		t.Errorf("%d looks at the sources for %d packages", s.looks, len(m.tested))
	}
	late := false
	s.hold(m.tested[0], true, time.Now()).store(func() { late = true })
	if !late {
		t.Error("a package that ends after the last build step waits")
	}
}

func TestALongBuildStoresOnTheWayWithFewLooks(t *testing.T) {
	m := newSteadyModule(t, 3)
	s := newSteady(m.hashes, []func([]*load.Package) []*load.Package{m.hashes.Moved}, m.all, m.tested, time.Now().Add(-3*firstLook))
	first, second := 0, 0
	h := s.hold(m.tested[0], true, time.Now())
	time.Sleep(time.Millisecond)
	h.store(func() { first++ })
	if first != 1 || s.looks != 1 {
		t.Errorf("stored %d, looks %d", first, s.looks)
	}
	s.hold(m.tested[1], true, time.Now()).store(func() { second++ })
	if second != 0 || s.looks != 1 {
		t.Errorf("the next look came at once: stored %d, looks %d", second, s.looks)
	}
}

func TestAPackageWithAKeptBinaryIsStoredAtOnce(t *testing.T) {
	m := newSteadyModule(t, 1)
	s := newSteady(m.hashes, []func([]*load.Package) []*load.Package{m.hashes.Moved}, m.all, nil, time.Now())
	m.write(t, "base", "new")
	done := false
	s.hold(m.tested[0], false, time.Now()).store(func() { done = true })
	if s.finish(t.Context()); !done || s.looks != 0 {
		t.Errorf("stored %t, looks %d", done, s.looks)
	}
}

func TestAFailureOfOtherSourcesIsNotRemembered(t *testing.T) {
	m := newSteadyModule(t, 2)
	s := newSteady(m.hashes, []func([]*load.Package) []*load.Package{m.hashes.Moved}, m.all, m.tested, time.Now())
	book := cost.Open(t.TempDir(), m.dir)
	m.write(t, "side", "new")
	var holds []*hold
	for i, p := range m.tested {
		h := s.hold(p, true, time.Now())
		h.failedBefore = "before"
		book.Record(p.ImportPath, cost.Entry{FailedKey: "now" + strconv.Itoa(i)})
		h.store(func() {})
		holds = append(holds, h)
	}
	s.finish(t.Context())
	for _, h := range holds {
		h.forgetFailure(book)
	}
	if got := book.Failing(); got["m/p0"] != "now0" || got["m/p1"] != "before" {
		t.Errorf("got %v", got)
	}
}

func storedOf(t *testing.T, m steadyModule, byGo bool, during func(begin func(i int), build func(i int))) []bool {
	t.Helper()
	s := newSteady(m.hashes, []func([]*load.Package) []*load.Package{m.hashes.Moved}, m.all, m.tested, time.Now())
	s.byGo.Store(byGo)
	out, holds := make([]bool, len(m.tested)), make([]*hold, len(m.tested))
	build := func(i int) {
		if holds[i] == nil {
			holds[i] = s.hold(m.tested[i], true, time.Now())
			holds[i].store(func() { out[i] = true })
			time.Sleep(time.Millisecond)
		}
	}
	during(func(i int) { build(i); s.testBegins(m.tested[i]) }, build)
	for i := range m.tested {
		build(i)
	}
	s.finish(t.Context())
	return out
}

func (m steadyModule) comeAndGo(t *testing.T, name string) {
	t.Helper()
	f := filepath.Join(m.dir, name)
	if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(12 * time.Millisecond)
	if err := os.Remove(f); err != nil {
		t.Fatal(err)
	}
}

func TestAFileThatComesAndGoesDuringABuild(t *testing.T) {
	for name, tc := range map[string]struct {
		file  string
		byGo  bool
		embed bool
		want  []bool
	}{
		"in an embedded folder":              {"side/data/x.txt", false, true, []bool{true, true, false}},
		"in an empty folder below it":        {"side/data/deep/x.txt", false, true, []bool{true, true, false}},
		"beside the sources, built here":     {"side/x.go", false, false, []bool{true, true, true}},
		"beside the sources, built by go":    {"side/x.go", true, false, []bool{true, true, false}},
		"beside sources with embedded files": {"side/x.txt", false, true, []bool{true, true, false}},
		"elsewhere":                          {"x.txt", true, true, []bool{true, true, true}},
	} {
		t.Run(name, func(t *testing.T) {
			m := newSteadyModule(t, 3, func(dir string, side *load.Package) {
				if err := os.MkdirAll(filepath.Join(dir, "side", "data", "deep"), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "side", "data", "a.txt"), []byte("a"), 0o600); err != nil {
					t.Fatal(err)
				}
				if tc.embed {
					side.EmbedFiles = []string{"data/a.txt"}
				}
			})
			if got := storedOf(t, m, tc.byGo, func(func(int), func(int)) { m.comeAndGo(t, tc.file) }); !slices.Equal(got, tc.want) {
				t.Errorf("stored %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWhatATestLeavesBesideItsSourcesIsItsOwn(t *testing.T) {
	m := newSteadyModule(t, 3)
	main := m.all[len(m.all)-1]
	main.Imported = append(main.Imported, m.tested[0])
	got := storedOf(t, m, true, func(begin, build func(int)) {
		build(1)
		begin(0)
		m.comeAndGo(t, "p0/scratch")
		build(2)
	})
	if want := []bool{true, true, false}; !slices.Equal(got, want) {
		t.Errorf("stored %v, want %v: only the package that links p0 and was built after its test began is in doubt", got, want)
	}
	m = newSteadyModule(t, 1)
	got = storedOf(t, m, true, func(begin, _ func(int)) {
		m.comeAndGo(t, "p0/x.go")
		begin(0)
		m.comeAndGo(t, "p0/scratch")
	})
	if got[0] {
		t.Error("a change from before the test is taken for the test's own")
	}
}

func TestABuildThatBeganBeforeTheKeysTrustsNoYoungSource(t *testing.T) {
	m := newSteadyModule(t, 2)
	from := time.Now()
	for _, tc := range []struct {
		from time.Time
		want bool
	}{{from, true}, {from.Add(-time.Minute), false}} {
		s := newSteady(m.hashes, []func([]*load.Package) []*load.Package{m.hashes.Moved}, m.all, m.tested, time.Now())
		s.builtFrom(tc.from)
		stored := false
		s.hold(m.tested[0], true, time.Now()).store(func() { stored = true })
		if s.finish(t.Context()); stored != tc.want {
			t.Errorf("stored %t, want %t", stored, tc.want)
		}
	}
}

func TestAFileMadeAndRemovedInASourceFolderIsHeldOnlyForTheBinariesBuiltBeforeItWentAway(t *testing.T) {
	for _, name := range []string{"gen.go", "x_test.go", "scratch.tmp"} {
		t.Run(name, func(t *testing.T) {
			m := newSteadyModule(t, 2)
			s := newSteady(m.hashes, []func([]*load.Package) []*load.Package{m.hashes.Moved}, m.all, m.tested, time.Now())
			s.byGo.Store(true)
			early := s.hold(m.tested[0], true, time.Now())
			churn := filepath.Join(m.dir, "base", name)
			time.Sleep(30 * time.Millisecond)
			if err := os.WriteFile(churn, []byte("package base\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(churn); err != nil {
				t.Fatal(err)
			}
			late := s.hold(m.tested[1], true, time.Now())
			var storedEarly, storedLate bool
			early.store(func() { storedEarly = true })
			late.store(func() { storedLate = true })
			s.finish(t.Context())
			if !storedEarly {
				t.Error("a binary built before the folder was written to must be stored")
			}
			if storedLate {
				t.Error("a binary built after a file was made and removed beside its sources must not be stored")
			}
		})
	}
}
