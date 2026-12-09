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
		{[]string{"-coverprofile", "c.out", "-tags=x"}, true, []string{"-tags=x", "-cover"}, nil},
		{[]string{"-covermode=count", "-coverpkg=./..."}, true, []string{"-cover", "-covermode=count", "-coverpkg=./..."}, nil},
		{[]string{"-test.coverprofile=c.out"}, true, []string{"-cover"}, nil},
		{[]string{"-test.cover"}, false, nil, nil},
		{[]string{"-test.race"}, false, nil, nil},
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
		"":                                 "",
		"-short -v -count=1 -timeout=1m":   "",
		"-run=TestA -tags=x -mod=mod":      "-tags=x -mod=mod",
		"-race -parallel=2 -ldflags=-X=a":  "-race -ldflags=-X=a",
		"-vet=off -failfast":               "-vet=off -failfast",
		"'-ldflags=-X main.v=1' -short":    "'-ldflags=-X main.v=1' -short",
		"-cover -covermode=atomic -tags=x": "-tags=x",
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
		"-ldflags=-X=main.v=1":            {"-ldflags=-s -w", "-ldflags=-X=main.v=1 -s -w"},
		"--ldflags=-X=main.v=1 -trimpath": {"-ldflags=-s -w", "-ldflags=-X=main.v=1 -s -w"},
		"-ldflags=example.com/m=-X=a":     {"-ldflags=-s -w", "-ldflags=example.com/m=-X=a -s -w"},
		"'-ldflags=-X main.v=1'":          nil,
	}
	for env, want := range cases {
		if got := stripped(env); !slices.Equal(got, want) {
			t.Errorf("GOFLAGS %q: got %q, want %q", env, got, want)
		}
	}
}
