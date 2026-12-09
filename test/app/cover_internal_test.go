package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestCoverScanTakesTheFirstCoverageLineAsGoTestDoes(t *testing.T) {
	cases := []struct {
		writes []string
		want   string
	}{
		{[]string{"PASS\ncoverage: 50.0% of statements\nok\n"}, "\tcoverage: 50.0% of statements"},
		{[]string{"cover", "age: 1.0% of statements in ./a\n", "coverage: 2.0%\n"}, "\tcoverage: 1.0% of statements in ./a"},
		{[]string{"x coverage: [no statements]\n"}, "\tcoverage: [no statements]"},
		{[]string{"coverage: 9.0% of statements"}, ""},
		{[]string{"PASS\n"}, ""},
	}
	for _, c := range cases {
		var s coverScan
		for _, w := range c.writes {
			_, _ = s.Write([]byte(w))
		}
		if got := s.suffix(); got != c.want {
			t.Errorf("%q: got %q, want %q", c.writes, got, c.want)
		}
	}
}

func TestCoverModeFollowsGoTestDefaults(t *testing.T) {
	cases := []struct {
		flags  []string
		race   bool
		goflag string
		want   string
	}{
		{[]string{"-cover"}, false, "", "set"},
		{[]string{"-cover", "-race"}, true, "", "atomic"},
		{[]string{"-cover"}, false, "-race -tags=x", "atomic"},
		{[]string{"-cover"}, false, "-race=false", "set"},
		{[]string{"-covermode=count"}, false, "-race", "count"},
	}
	for _, c := range cases {
		g := parseGoFlags(c.flags)
		if got := g.coverMode(g.race || raceIn(c.goflag)); got != c.want || g.race != c.race {
			t.Errorf("%q GOFLAGS %q: mode %q race %v, want %q", c.flags, c.goflag, got, g.race, c.want)
		}
	}
}

func TestCoverprofileLandsWhereGoTestWritesIt(t *testing.T) {
	cases := []struct {
		flags []string
		want  string
	}{
		{[]string{"-coverprofile=c.out"}, "/w/c.out"},
		{[]string{"-coverprofile=c.out", "-outputdir=o"}, "/w/o/c.out"},
		{[]string{"-coverprofile=/abs/c.out", "-outputdir=o"}, "/abs/c.out"},
		{[]string{"-coverprofile=c.out", "-outputdir=/o"}, "/o/c.out"},
	}
	for _, c := range cases {
		g := parseGoFlags(c.flags)
		g.workDir = "/w"
		if got := g.coverprofilePath(); got != c.want {
			t.Errorf("%q: got %q, want %q", c.flags, got, c.want)
		}
	}
}

func TestProfileMergeWritesTheHeaderOnceAndEachFragmentBody(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.out")
	m, err := newProfileMerge(path, "set")
	if err != nil {
		t.Fatal(err)
	}
	var errs bytes.Buffer
	m.add(&errs, "m/a", []byte("mode: set\nm/a/a.go:3.14,3.24 1 1\n"))
	m.add(&errs, "m/b", nil)
	m.add(&errs, "m/c", []byte("mode: count\nm/c/c.go:1.1,1.2 1 1\n"))
	m.add(&errs, "m/d", []byte("mode: set\nm/d/d.go:3.14,3.24 1 0\n"))
	m.close(&errs)
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "mode: set\nm/a/a.go:3.14,3.24 1 1\nm/d/d.go:3.14,3.24 1 0\n"; string(got) != want {
		t.Errorf("profile %q, want %q", got, want)
	}
	if !bytes.Contains(errs.Bytes(), []byte("malformed coverage profile for m/c")) {
		t.Errorf("malformed fragment not reported: %q", errs.String())
	}
}

func TestCoverRunPointsTheBinaryAtItsOwnCoverageDir(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "p.test")
	if args, env, profile := parseGoFlags(nil).coverRun(bin); args != nil || env != nil || profile != "" {
		t.Errorf("no cover: %q %q %q", args, env, profile)
	}
	args, env, profile := parseGoFlags([]string{"-coverprofile=c.out"}).coverRun(bin)
	dir := bin + ".gocoverdir"
	if len(args) != 2 || args[0] != "-test.gocoverdir="+dir || args[1] != "-test.coverprofile="+profile || len(env) != 1 || env[0] != "GOCOVERDIR="+dir {
		t.Errorf("coverprofile: %q %q %q", args, env, profile)
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		t.Errorf("coverage dir: %v", err)
	}
}

func TestCoverpkgPatternsMatchAsGoTestMatchesThem(t *testing.T) {
	pkg := func(path, dir string) *load.Package {
		return &load.Package{ImportPath: path, Dir: dir, GoFiles: []string{"x.go"}}
	}
	a, ab, std, out := pkg("m/a", "/w/a"), pkg("m/a/b", "/w/a/b"), pkg("fmt", "/goroot/src/fmt"), pkg("m2/z", "/z")
	std.Standard = true
	cases := []struct {
		pattern string
		want    []*load.Package
	}{
		{"./...", []*load.Package{a, ab}},
		{"./a", []*load.Package{a}},
		{"./a/...", []*load.Package{a, ab}},
		{"m/...", []*load.Package{a, ab}},
		{"m/a", []*load.Package{a}},
		{"std", []*load.Package{std}},
		{"all", []*load.Package{a, ab, std, out}},
		{"../z", []*load.Package{out}},
	}
	for _, c := range cases {
		match := coverMatcher(c.pattern, "/w")
		var got []*load.Package
		for _, p := range []*load.Package{a, ab, std, out} {
			if match(p) {
				got = append(got, p)
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %d packages, want %d", c.pattern, len(got), len(c.want))
		}
	}
}

func TestCoverpkgSelectsWhatTheTestedPackagesReach(t *testing.T) {
	c := &load.Package{ImportPath: "m/c", Dir: "/w/c", GoFiles: []string{"c.go"}}
	b := &load.Package{ImportPath: "m/b", Dir: "/w/b", GoFiles: []string{"b.go"}, Imported: []*load.Package{c}}
	only := &load.Package{ImportPath: "m/t", Dir: "/w/t", TestGoFiles: []string{"t_test.go"}}
	h := &load.Package{ImportPath: "m/h", Dir: "/w/h", GoFiles: []string{"h.go"}}
	a := &load.Package{ImportPath: "m/a", Dir: "/w/a", GoFiles: []string{"a.go"}, Imported: []*load.Package{b}, TestImports: []string{"m/h"}}
	far := &load.Package{ImportPath: "m/far", Dir: "/w/far", GoFiles: []string{"f.go"}}
	set := selectCoverPkgs([]string{"./...", "m/none"}, "/w", "set", []*load.Package{a, only}, []*load.Package{a, b, c, h, only, far})
	var got []string
	for _, p := range set.selected {
		got = append(got, p.ImportPath)
	}
	if want := []string{"m/c", "m/b", "m/a", "m/h"}; !slices.Equal(got, want) || !slices.Equal(set.unused, []string{"m/none"}) || set.key == "" {
		t.Errorf("selected %q unused %q key %q", got, set.unused, set.key)
	}
	if !set.has("m/h") || set.has("m/far") || set.has("m/t") {
		t.Errorf("has: h %v far %v t %v", set.has("m/h"), set.has("m/far"), set.has("m/t"))
	}
}
