package app

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestLinksAreNotSavedAheadWhereNobodyEdits(t *testing.T) {
	for _, c := range []struct {
		name          string
		env           map[string]string
		terminal      bool
		ahead, edited bool
	}{
		{"terminal", nil, true, true, true},
		{"no terminal", nil, false, false, true},
		{"CI", map[string]string{"CI": "true"}, true, false, false},
		{"GitHub", map[string]string{"GITHUB_ACTIONS": "true"}, false, false, false},
		{"off", map[string]string{"VXTEST_PATCH_LINK_AHEAD": "off"}, true, false, false},
		{"on in CI", map[string]string{"VXTEST_PATCH_LINK_AHEAD": "on", "CI": "1"}, false, true, false},
	} {
		if ahead, edited := linksAhead(func(k string) string { return c.env[k] }, c.terminal); ahead != c.ahead || edited != c.edited {
			t.Errorf("%s: %v %v, want %v %v", c.name, ahead, edited, c.ahead, c.edited)
		}
	}
}

func TestTheLastChangeOfAPackageCountsItsModulesPackages(t *testing.T) {
	dir, mod := t.TempDir(), &load.Module{Main: true}
	pkg := func(name string, m *load.Module, at int64, imports ...*load.Package) *load.Package {
		p := &load.Package{ImportPath: name, Dir: dir, Module: m, GoFiles: []string{name + ".go"}, Imported: imports}
		f := filepath.Join(dir, name+".go")
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(f, time.Unix(at, 0), time.Unix(at, 0)); err != nil {
			t.Fatal(err)
		}
		return p
	}
	dep := pkg("dep", &load.Module{}, 900)
	low := pkg("low", mod, 500, dep)
	top := pkg("top", mod, 100, low)
	alone := pkg("alone", mod, 200, dep)
	last := lastEdits([]*load.Package{top, alone, low, dep})
	for name, want := range map[string]int64{"top": 500, "alone": 200, "low": 500} {
		if got := last(name).Unix(); got != want {
			t.Errorf("%s: %d, want %d", name, got, want)
		}
	}
	if !last("missing").IsZero() {
		t.Error("an unknown package has a time")
	}
}

func TestPatchedLinksAreOnUnlessTurnedOff(t *testing.T) {
	served.Store(true)
	for _, c := range []struct {
		value string
		on    bool
	}{{"", true}, {"auto", true}, {"off", false}} {
		o := options{build: "scheduled", env: environment{vars: []string{"VXTEST_PATCH_LINK=" + c.value, "XDG_CACHE_HOME=" + t.TempDir()}, scoped: true}}
		if got := o.patchLinks(io.Discard) != nil; got != c.on {
			t.Errorf("VXTEST_PATCH_LINK=%q: patched links on %v, want %v", c.value, got, c.on)
		}
	}
}

func TestPatchedLinksAreNotBuiltByDefaultOnCI(t *testing.T) {
	served.Store(true)
	for _, c := range []struct {
		vars []string
		on   bool
	}{
		{[]string{"CI=true"}, false},
		{[]string{"GITHUB_ACTIONS=true"}, false},
		{[]string{"CI=true", "VXTEST_PATCH_LINK=auto"}, true},
		{nil, true},
	} {
		o := options{build: "scheduled", env: environment{vars: append(c.vars, "XDG_CACHE_HOME="+t.TempDir()), scoped: true}}
		if got := o.patchLinks(io.Discard) != nil; got != c.on {
			t.Errorf("%q: patched links on %v, want %v", c.vars, got, c.on)
		}
	}
}
