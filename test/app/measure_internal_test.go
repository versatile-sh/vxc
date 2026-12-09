package app

import (
	"bytes"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestMeasureFlagsRunThroughTheResultPath(t *testing.T) {
	cases := []struct {
		flags                   []string
		cacheable, fresh, whole bool
		streams                 bool
		profile                 string
		build                   []string
	}{
		{flags: []string{"-bench=.", "-benchmem"}, cacheable: true, fresh: true, whole: true, streams: true},
		{flags: []string{"-test.bench", "."}, cacheable: true, fresh: true, whole: true, streams: true},
		{flags: []string{"-benchtime=1x"}, cacheable: true},
		{flags: []string{"-fuzz=FuzzF", "-fuzztime=1x"}, cacheable: true, fresh: true, whole: true, streams: true, build: []string{"-fuzz=FuzzF"}},
		{flags: []string{"-trace=t.out", "-cpuprofile", "c.out"}, cacheable: true, fresh: true, whole: true, profile: "-cpuprofile"},
		{flags: []string{"-test.memprofile=m.out", "-memprofilerate=1"}, cacheable: true, fresh: true, whole: true, profile: "-memprofile"},
		{flags: []string{"-cpuprofile="}, cacheable: true, fresh: true},
		{flags: []string{"-outputdir=d"}, cacheable: true},
		{flags: []string{"-coverprofile=c.out"}, cacheable: true, whole: true, build: []string{"-cover"}},
		{flags: []string{"-cover"}, cacheable: true, whole: true, build: []string{"-cover"}},
		{flags: []string{"-cover=false"}, cacheable: true},
	}
	for _, c := range cases {
		g := parseGoFlags(c.flags)
		if g.cacheable != c.cacheable || g.fresh != c.fresh || g.whole() != c.whole || g.streams() != c.streams || g.profile() != c.profile || !slices.Equal(g.build(), c.build) {
			t.Errorf("%q: cacheable %v fresh %v whole %v streams %v profile %q build %q", c.flags, g.cacheable, g.fresh, g.whole(), g.streams(), g.profile(), g.build())
		}
	}
}

func TestRunArgsPlaceProfilesAndTheFuzzCacheAsGoTestDoes(t *testing.T) {
	g := parseGoFlags([]string{"-cpuprofile=c.out"})
	g.workDir, g.goCache = "/w", "/cache"
	if got := g.runArgs("m/p"); !slices.Equal(got, []string{"-test.outputdir=/w"}) {
		t.Errorf("profile: %q", got)
	}
	g = parseGoFlags([]string{"-outputdir=out", "-fuzz=F"})
	g.workDir, g.goCache = "/w", "/cache"
	if got := g.runArgs("m/p"); !slices.Equal(got, []string{"-test.outputdir=/w/out", "-test.fuzzcachedir=/cache/fuzz/m/p"}) {
		t.Errorf("outputdir and fuzz: %q", got)
	}
	if got := parseGoFlags([]string{"-run=A"}).runArgs("m/p"); got != nil {
		t.Errorf("plain run: %q", got)
	}
}

func TestCheckRefusesWhatGoTestRefuses(t *testing.T) {
	main := &load.Package{ImportPath: "m/a", Module: &load.Module{Path: "m", Main: true}}
	dep := &load.Package{ImportPath: "d/x", Module: &load.Module{Path: "d"}}
	linux := map[string]string{"GOOS": "linux", "GOARCH": "amd64"}
	cases := []struct {
		flags []string
		pkgs  []*load.Package
		env   map[string]string
		want  string
	}{
		{[]string{"-cpuprofile=c"}, []*load.Package{main}, linux, ""},
		{[]string{"-cpuprofile=c", "-trace=t"}, []*load.Package{main, main}, linux, "cannot use -cpuprofile flag with multiple packages"},
		{[]string{"-bench=."}, []*load.Package{main, main}, linux, ""},
		{[]string{"-fuzz=F"}, []*load.Package{main}, map[string]string{"GOOS": "plan9", "GOARCH": "amd64"}, "-fuzz flag is not supported on plan9/amd64"},
		{[]string{"-fuzz=F"}, []*load.Package{main, main}, linux, "cannot use -fuzz flag with multiple packages"},
		{[]string{"-fuzz=F", "-coverprofile=c"}, []*load.Package{main}, linux, "cannot use -coverprofile flag with -fuzz flag"},
		{[]string{"-fuzz=F", "-blockprofile=b"}, []*load.Package{main}, linux, "cannot use -blockprofile flag with -fuzz flag"},
		{[]string{"-fuzz=F"}, []*load.Package{dep}, linux, "cannot use -fuzz flag on package outside the main module"},
	}
	for _, c := range cases {
		if got := parseGoFlags(c.flags).check(c.pkgs, c.env); got != c.want {
			t.Errorf("%q: %q, want %q", c.flags, got, c.want)
		}
	}
}

func TestMarksNoteTheLastRunWarningAcrossWrites(t *testing.T) {
	cases := map[string][]string{
		"":                         {"PASS\n"},
		" [no tests to run]":       {"testing: warning: no tests ", "to run\nPASS\n"},
		" [no fuzz tests to fuzz]": {"x\ntesting: warning: no fuzz tests to fuzz\n"},
		"[-fuzz matches more than one fuzz test, won't fuzz]": {"testing: warning: -fuzz matches more than one fuzz test, won't fuzz\n"},
	}
	for want, writes := range cases {
		var out bytes.Buffer
		m := &marks{w: &out, win: []byte("\n")}
		for _, w := range writes {
			_, _ = m.Write([]byte(w))
		}
		if m.note() != want {
			t.Errorf("%q: note %q, want %q", writes, m.note(), want)
		}
	}
}
