package app

import (
	"slices"
	"testing"
)

func TestParseGoFlags(t *testing.T) {
	cases := []struct {
		flags     []string
		cacheable bool
		build     []string
		test      []string
	}{
		{nil, true, nil, []string{"-test.timeout=10m0s", "-test.paniconexit0", "-test.v=test2json"}},
		{[]string{"-run", "TestA", "-short", "-count=1", "-tags", "a,b", "-race"}, true, []string{"-tags=a,b", "-race"}, []string{"-test.run=TestA", "-test.short", "-test.timeout=10m0s", "-test.paniconexit0", "-test.v=test2json"}},
		{[]string{"-timeout=1m", "-json"}, true, nil, []string{"-test.timeout=1m", "-test.paniconexit0", "-test.v=test2json"}},
		{[]string{"-json", "-v"}, true, nil, []string{"-test.timeout=10m0s", "-test.paniconexit0", "-test.v=test2json", "-test.v=true"}},
		{[]string{"-count=3"}, false, nil, nil},
		{[]string{"-coverprofile", "c.out", "-tags=x"}, true, []string{"-tags=x"}, nil},
		{[]string{"-covermode=bogus"}, false, nil, nil},
		{[]string{"-race", "-covermode=count"}, false, []string{"-race"}, nil},
		{[]string{"-outputdir", "out"}, false, nil, nil},
		{[]string{"-args", "-tags=x"}, false, nil, nil},
	}
	for _, tc := range cases {
		g := parseGoFlags(tc.flags)
		if g.cacheable != tc.cacheable || !slices.Equal(g.build(), tc.build) || tc.test != nil && !slices.Equal(g.test, tc.test) {
			t.Errorf("%q: cacheable %v build %q test %q", tc.flags, g.cacheable, g.build(), g.test)
		}
	}
}

func TestLinkGoFlagsDropOnlyTheTestRunFlags(t *testing.T) {
	cases := map[string]string{
		"":                                "",
		"-short -v -count=1 -timeout=1m":  "",
		"-run=TestA -tags=x -mod=mod":     "-tags=x -mod=mod",
		"-race -parallel=2 -ldflags=-X=a": "-race -ldflags=-X=a",
		"-vet=off -failfast":              "-vet=off -failfast",
		"'-ldflags=-X main.v=1' -short":   "'-ldflags=-X main.v=1' -short",
	}
	for env, want := range cases {
		if got := linkGoFlags(env); got != want {
			t.Errorf("GOFLAGS %q: got %q, want %q", env, got, want)
		}
	}
}

func TestStrippedKeepsTheUserLdflags(t *testing.T) {
	cases := map[string][]string{
		"":                                {"-ldflags=-s -w"},
		"-mod=mod":                        {"-ldflags=-s -w"},
		"-ldflags=-X=main.v=1":            {"-ldflags=-X=main.v=1 -s -w"},
		"--ldflags=-X=main.v=1 -trimpath": {"-ldflags=-X=main.v=1 -s -w"},
		"-ldflags=example.com/m=-X=a":     nil,
		"'-ldflags=-X main.v=1'":          nil,
	}
	for env, want := range cases {
		if got := stripped(env); !slices.Equal(got, want) {
			t.Errorf("GOFLAGS %q: got %q, want %q", env, got, want)
		}
	}
}

func TestParseGoFlagsReadsBooleansLikeTheFlagPackage(t *testing.T) {
	cases := []struct {
		flag          string
		json, verbose bool
		race          bool
		short         bool
		valid         bool
	}{
		{"-json", true, false, false, false, true},
		{"-json=true", true, false, false, false, true},
		{"-json=false", false, false, false, false, true},
		{"-json=0", false, false, false, false, true},
		{"-json=F", false, false, false, false, true},
		{"-json=1", true, false, false, false, true},
		{"-json=maybe", false, false, false, false, false},
		{"-v=false", false, false, false, false, true},
		{"-v=T", false, true, false, false, true},
		{"-race=false", false, false, false, false, true},
		{"-race=1", false, false, true, false, true},
		{"-short=false", false, false, false, false, true},
		{"-short=true", false, false, false, true, true},
	}
	for _, tc := range cases {
		g := parseGoFlags([]string{tc.flag})
		short := slices.Contains(g.test, "-test.short")
		if g.json != tc.json || g.verbose != tc.verbose || g.race != tc.race || short != tc.short || g.cacheable != tc.valid {
			t.Errorf("%s: json %v verbose %v race %v short %v cacheable %v", tc.flag, g.json, g.verbose, g.race, short, g.cacheable)
		}
	}
}

func TestCompileOnlyReadsItsBooleanLikeTheFlagPackage(t *testing.T) {
	for flag, want := range map[string]bool{"-c": true, "-c=true": true, "-c=false": false, "-c=0": false, "-c=1": true} {
		if got := compileOnly([]string{flag}); got != want {
			t.Errorf("%s: got %v, want %v", flag, got, want)
		}
	}
}

func TestParseGoFlagsCoverResolvesTheModeAndRunsUncached(t *testing.T) {
	cases := []struct {
		flags    []string
		on       bool
		mode     string
		patterns []string
		profile  string
	}{
		{nil, false, "", nil, ""},
		{[]string{"-cover"}, true, "set", nil, ""},
		{[]string{"-cover", "-race"}, true, "atomic", nil, ""},
		{[]string{"-covermode", "count"}, true, "count", nil, ""},
		{[]string{"-coverpkg=./...,m/x"}, true, "set", []string{"./...", "m/x"}, ""},
		{[]string{"-coverprofile=c.out"}, true, "set", nil, "c.out"},
		{[]string{"-cover=false"}, false, "", nil, ""},
	}
	for _, tc := range cases {
		g := parseGoFlags(tc.flags)
		if g.cover.on != tc.on || g.cover.mode != tc.mode || !slices.Equal(g.cover.patterns, tc.patterns) || g.cover.profile != tc.profile || g.fresh != tc.on || !g.cacheable {
			t.Errorf("%q: %+v fresh %v cacheable %v", tc.flags, g.cover, g.fresh, g.cacheable)
		}
	}
}
