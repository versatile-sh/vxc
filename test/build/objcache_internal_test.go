package build

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestAHitRenewsItsEntryAndTrimDropsWhatWentUnused(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := start
	o := NewObjects(t.TempDir(), func() time.Time { return now })
	slot := o.slot("example.com/m/p", "example.com/m/p")
	if err := os.MkdirAll(slot, 0o750); err != nil {
		t.Fatal(err)
	}
	write := func(name string, at time.Time) string {
		p := filepath.Join(slot, name)
		if err := os.WriteFile(p, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
		return p
	}
	used := write("used.a", start)
	unused := write("unused.a", start)
	tmp := write(".tmp-1", start)
	now = start.Add(4 * 24 * time.Hour)
	if !o.take(slot, "used", filepath.Join(t.TempDir(), "out.a")) {
		t.Fatal("take missed an entry that is there")
	}
	now = start.Add(6 * 24 * time.Hour)
	o.trimOld()
	for p, kept := range map[string]bool{used: true, unused: false, tmp: false} {
		if _, err := os.Stat(p); (err == nil) != kept {
			t.Errorf("%s: kept %v, want %v", filepath.Base(p), err == nil, kept)
		}
	}
	write("late.a", start)
	o.trimOld()
	if _, err := os.Stat(filepath.Join(slot, "late.a")); err != nil {
		t.Error("a second trim within a day ran again")
	}
}

func TestObjectsAreUsedOnlyWhenNoProfileCanApply(t *testing.T) {
	plain, withProfile := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(withProfile, "default.pgo"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cover := Cover{}
	for name, tc := range map[string]struct {
		in   Instrument
		dir  string
		want bool
	}{
		"no flags, no profile":          {Instrument{}, plain, true},
		"no flags, default.pgo present": {Instrument{}, withProfile, false},
		"pgo off, default.pgo present":  {Instrument{PGO: "off"}, withProfile, true},
		"pgo auto":                      {Instrument{PGO: "auto"}, plain, false},
		"pgo file":                      {Instrument{PGO: "/p/cpu.pprof"}, plain, false},
		"cover":                         {Instrument{Cover: &cover}, plain, false},
		"fuzz":                          {Instrument{Fuzz: true}, plain, false},
	} {
		if got := tc.in.objectsUsable(tc.dir); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

func TestAnObjectIsKeptOnlyWhenItsSourcesStoodStill(t *testing.T) {
	for name, tc := range map[string]struct {
		during func(source string) error
		kept   bool
	}{
		"still":         {func(string) error { return nil }, true},
		"other content": {func(f string) error { return os.WriteFile(f, []byte("package q\n"), 0o600) }, false},
		"there and back": {func(f string) error {
			return errors.Join(os.WriteFile(f, []byte("package q\n"), 0o600), os.WriteFile(f, []byte("package p\n"), 0o600))
		}, false},
		"generated again": {func(f string) error {
			return os.WriteFile(filepath.Join(filepath.Dir(f), "work", "gen.go"), []byte("package p\n"), 0o600)
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			source, work, out := filepath.Join(dir, "p.go"), filepath.Join(dir, "work"), filepath.Join(dir, "p.a")
			gen := filepath.Join(work, "gen.go")
			if err := errors.Join(os.Mkdir(work, 0o750), os.WriteFile(source, []byte("package p\n"), 0o600), os.WriteFile(gen, []byte("package p\n"), 0o600), os.WriteFile(out, []byte("object"), 0o600)); err != nil {
				t.Fatal(err)
			}
			old := time.Now().Add(-time.Hour)
			if err := os.Chtimes(source, old, old); err != nil {
				t.Fatal(err)
			}
			later := time.Now().Add(time.Minute)
			o := NewObjects(filepath.Join(dir, "obj"), func() time.Time { return later })
			o.ids.Store("tools\x00compile", "id")
			c := compiler{tools: "tools", work: work, objs: o, test: "p"}
			hit, keep := c.cached(t.Context(), "p", importcfg{}, nil, []string{source, gen}, out)
			if hit {
				t.Fatal("a hit in an empty cache")
			}
			if err := tc.during(source); err != nil {
				t.Fatal(err)
			}
			if info, err := os.Stat(source); err == nil && info.ModTime().After(old) {
				if err := os.Chtimes(source, later, later); err != nil {
					t.Fatal(err)
				}
			}
			keep()
			if hit, _ := c.cached(t.Context(), "p", importcfg{}, nil, []string{source, gen}, filepath.Join(dir, "again.a")); hit != tc.kept {
				t.Errorf("kept %t, want %t", hit, tc.kept)
			}
		})
	}
}

func TestAnObjectCompiledWithAnotherGOROOTHasAnotherKey(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake tools are shell scripts")
	}
	f, objs := newStdTree(t), NewObjects(t.TempDir(), time.Now)
	key := func(goroot string, exported ...string) string {
		t.Helper()
		c := f.s.c
		c.goroot, c.env = goroot, append([]string{"PATH=" + os.Getenv("PATH"), "GOOS=linux"}, exported...)
		k, err := objs.key(t.Context(), c, "example.com/m/d", importcfg{}, []string{"-p", "example.com/m/d"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	now := key("/go")
	for name, before := range map[string]string{
		"stored before the compiler got GOROOT":                            key(""),
		"stored before, with another GOROOT exported than the one go uses": key("", "GOROOT=/launcher"),
		"compiled for another GOROOT":                                      key("/other"),
	} {
		if before == now {
			t.Errorf("%s: the object would be used, though it names other files", name)
		}
	}
	if key("/go", "GOROOT=/launcher") != now {
		t.Error("the GOROOT go uses must win over the exported one")
	}
}
