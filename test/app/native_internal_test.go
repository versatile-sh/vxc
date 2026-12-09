package app

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
)

func TestNativeInstrumentTakesOnlyTheFlagsTheNativeBuildApplies(t *testing.T) {
	stripped := []string{"-ldflags=-s -w"}
	cases := []struct {
		name       string
		flags      []string
		envGoFlags string
		ldflags    []string
		want       build.Instrument
		ok         bool
	}{
		{name: "plain", ldflags: stripped, ok: true},
		{name: "cover", flags: []string{"-cover"}, ldflags: stripped, want: build.Instrument{Cover: &build.Cover{Mode: "set"}}, ok: true},
		{name: "covermode", flags: []string{"-covermode=atomic"}, ldflags: stripped, want: build.Instrument{Cover: &build.Cover{Mode: "atomic"}}, ok: true},
		{name: "coverpkg", flags: []string{"-coverpkg=./a,./b"}, ldflags: stripped, want: build.Instrument{Cover: &build.Cover{Mode: "set", Patterns: []string{"./a", "./b"}, Selected: []string{"m/a"}}}, ok: true},
		{name: "fuzz", flags: []string{"-fuzz=FuzzF"}, ldflags: stripped, want: build.Instrument{Fuzz: true}, ok: true},
		{name: "profile keeps debug", flags: []string{"-cpuprofile=c.out"}, want: build.Instrument{KeepDebug: true}, ok: true},
		{name: "profile with user ldflags", flags: []string{"-cpuprofile=c.out"}, ldflags: []string{"-ldflags=-X a.b=c"}, want: build.Instrument{KeepDebug: true, Ldflags: build.PackageFlags{"-X a.b=c"}}, ok: true},
		{name: "user ldflags", ldflags: []string{"-ldflags=-s -w", "-ldflags=-X a.b=c -s -w"}, want: build.Instrument{KeepDebug: true, Ldflags: build.PackageFlags{"-s -w", "-X a.b=c -s -w"}}, ok: true},
		{name: "unsupported goflags ldflags", flags: []string{"-tags=x"}},
		{name: "race", flags: []string{"-race"}, ldflags: stripped, want: build.Instrument{Race: true}, ok: true},
		{name: "race cover", flags: []string{"-race", "-cover"}, ldflags: stripped, want: build.Instrument{Race: true, Cover: &build.Cover{Mode: "atomic"}}, ok: true},
		{name: "tags", flags: []string{"-tags=x"}, ldflags: stripped, want: build.Instrument{Tags: []string{"x"}}, ok: true},
		{name: "goflags tags", envGoFlags: "-tags=y -mod=mod", ldflags: stripped, want: build.Instrument{Tags: []string{"y"}}, ok: true},
		{name: "command line tags win", flags: []string{"-tags=x"}, envGoFlags: "-tags=y", ldflags: stripped, want: build.Instrument{Tags: []string{"x"}}, ok: true},
		{name: "goflags race", envGoFlags: "-race", ldflags: stripped, want: build.Instrument{Race: true}, ok: true},
		{name: "goflags gcflags", envGoFlags: "-gcflags=all=-N", ldflags: stripped, want: build.Instrument{Gcflags: build.PackageFlags{"all=-N"}}, ok: true},
		{name: "gcflags after goflags", flags: []string{"-gcflags=-l"}, envGoFlags: "-gcflags=all=-N", ldflags: stripped, want: build.Instrument{Gcflags: build.PackageFlags{"all=-N", "-l"}}, ok: true},
		{name: "asmflags", flags: []string{"-asmflags=./a=-D=X"}, ldflags: stripped, want: build.Instrument{Asmflags: build.PackageFlags{"./a=-D=X"}}, ok: true},
		{name: "trimpath", flags: []string{"-trimpath"}, ldflags: stripped, want: build.Instrument{Trimpath: true}, ok: true},
		{name: "goflags trimpath", envGoFlags: "-trimpath", ldflags: stripped, want: build.Instrument{Trimpath: true}, ok: true},
		{name: "goflags trimpath=1", envGoFlags: "-trimpath=1", ldflags: stripped, want: build.Instrument{Trimpath: true}, ok: true},
		{name: "goflags trimpath=F", envGoFlags: "-trimpath=F", ldflags: stripped, ok: true},
		{name: "goflags trimpath=yes", envGoFlags: "-trimpath=yes", ldflags: stripped},
		{name: "pgo file", flags: []string{"-pgo=prof.pgo"}, ldflags: stripped, want: build.Instrument{PGO: filepath.Join("/w", "prof.pgo")}, ok: true},
		{name: "goflags pgo off", envGoFlags: "-pgo=off", ldflags: stripped, want: build.Instrument{PGO: "off"}, ok: true},
		{name: "command line trimpath=false wins", flags: []string{"-trimpath=false"}, envGoFlags: "-trimpath", ldflags: stripped, ok: true},
		{name: "pgo auto", flags: []string{"-pgo=auto"}, ldflags: stripped, ok: true},
		{name: "fuzz with gcflags", flags: []string{"-fuzz=FuzzF", "-gcflags=-N"}, ldflags: stripped},
		{name: "goflags ldflags", envGoFlags: "-ldflags=-X=a.b=c", ldflags: []string{"-ldflags=-s -w", "-ldflags=-X=a.b=c -s -w"}, want: build.Instrument{KeepDebug: true, Ldflags: build.PackageFlags{"-s -w", "-X=a.b=c -s -w"}}, ok: true},
		{name: "goflags quoted", envGoFlags: "'-tags=a b'", ldflags: stripped},
		{name: "vet", flags: []string{"-vet=off"}, ldflags: stripped, ok: true},
		{name: "goflags vet", envGoFlags: "-vet=off", ldflags: stripped},
		{name: "goflags", envGoFlags: "-mod=mod", ldflags: stripped, ok: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rf := parseGoFlags(c.flags)
			rf.envGoFlags, rf.workDir = c.envGoFlags, "/w"
			want := c.want
			want.Cwd = "/w"
			if reflect.DeepEqual(c.ldflags, stripped) {
				want.KeepDebug, want.Ldflags = true, build.PackageFlags{"-s -w"}
			}
			if rf.coverpkg != "" {
				rf.coverSet = &coverSet{selected: []*load.Package{{ImportPath: "m/a"}}}
			}
			got, ok := nativeInstrument(rf, c.ldflags)
			if ok != c.ok || ok && !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v %v, want %+v %v", got, ok, want, c.ok)
			}
		})
	}
}

func TestCompiledTestVariantsLiveInGoCacheSoAVxtestCacheWipeKeepsThem(t *testing.T) {
	root := t.TempDir()
	o := options{cache: filepath.Join(root, "vxtest")}
	cases := []struct{ goCache, want string }{
		{filepath.Join(root, "go-build"), filepath.Join(root, "go-build", "vxtest-obj")},
		{"go-build", filepath.Join(root, "vxtest", "obj")},
		{"off", filepath.Join(root, "vxtest", "obj")},
		{"", filepath.Join(root, "vxtest", "obj")},
	}
	for _, c := range cases {
		if got := o.objects(c.goCache).Dir(); got != c.want {
			t.Errorf("GOCACHE=%q: objects at %q, want %q", c.goCache, got, c.want)
		}
	}
	if (options{}).objects(filepath.Join(root, "go-build")) != nil {
		t.Error("with the result cache off, objects are kept anyway")
	}
}

func TestVetCachesLiveInGoCacheSoAVxtestCacheWipeKeepsThem(t *testing.T) {
	root := t.TempDir()
	o := options{cache: filepath.Join(root, "vxtest")}
	cases := []struct{ goCache, want string }{
		{filepath.Join(root, "go-build"), filepath.Join(root, "go-build", "vxtest-vet")},
		{"go-build", filepath.Join(root, "vxtest", "vet")},
		{"off", filepath.Join(root, "vxtest", "vet")},
		{"", filepath.Join(root, "vxtest", "vet")},
	}
	for _, c := range cases {
		if got := o.vetRoot(c.goCache); got != c.want {
			t.Errorf("GOCACHE=%q: vet caches at %q, want %q", c.goCache, got, c.want)
		}
	}
}

func TestVetAnalyzersFollowGoTestsVetFlag(t *testing.T) {
	for value, want := range map[string][]string{
		"":                 {"atomic", "bools", "buildtag", "directive", "errorsas", "ifaceassert", "nilfunc", "printf", "slog", "stdversion", "stringintconv", "tests"},
		"off":              nil,
		"printf,bool":      {"bools", "printf"},
		"rangeloops":       {"loopclosure"},
		"off,printf":       nil,
		"all,printf":       {"printf"},
		"printf,all":       vetSuite,
		"all":              vetSuite,
		"methods,errorsas": {"errorsas", "stdmethods"},
	} {
		got, err := vetAnalyzers(value)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("-vet=%s: got %v %v, want %v", value, got, err, want)
		}
	}
	for _, value := range []string{"a=b", "a b", "printf,", "nope", "all,printf,bools", "off,printf,bools"} {
		if _, err := vetAnalyzers(value); err == nil {
			t.Fatalf("-vet=%s: no error", value)
		}
	}
}

func TestAVetRootWhoseAnalyzerFailedWarnsInsteadOfPassingSilently(t *testing.T) {
	p := &load.Package{ImportPath: "m/a", Dir: "/w/a", GoFiles: []string{"a.go"}, TestGoFiles: []string{"a_test.go"}}
	clean := &load.Package{ImportPath: "m/b", Dir: "/w/b", GoFiles: []string{"b.go"}}
	s := &vetSink{jobs: map[string]*vetJob{"m/a": {pkg: p, done: make(chan struct{})}, "m/b": {pkg: clean, done: make(chan struct{})}}, names: []string{"printf"}, cwd: "/w"}
	s.Planned([]string{"m/a [m/a.test]", "m/b"})
	s.Done("m/b", nil, false)
	s.Done("m/a [m/a.test]", nil, true)
	select {
	case <-s.jobs["m/a"].done:
		t.Fatal("a failed root closed its package before the run ended")
	default:
	}
	s.settle(t.Context(), nil, errors.New("printf: boom"), nil)
	if got := s.jobs["m/a"].warn; got != "vxtest: warning: vet: printf: boom" {
		t.Errorf("failed package warn = %q", got)
	}
	if got := s.jobs["m/b"].warn; got != "" {
		t.Errorf("clean package warn = %q", got)
	}
}

func TestPerPackageFlagsKeyTheirScopeAndReachGoTestCAsTheWholeRunSeesThem(t *testing.T) {
	rf := parseGoFlags([]string{"-gcflags=-l", "-gcflags=./f=-N", "-asmflags=all=-D=X", "-trimpath=false"})
	rf.cmdline, rf.workDir = []string{"m/a", "m/b"}, "/w"
	if got, want := rf.goBuild(), []string{"-gcflags=m/a=-l", "-gcflags=m/b=-l", "-gcflags=./f=-N", "-asmflags=all=-D=X", "-trimpath=false"}; !slices.Equal(got, want) {
		t.Errorf("goBuild = %q, want %q", got, want)
	}
	if got, want := rf.flagScope(), []string{"cmdline=m/a,m/b", "cwd=/w"}; !slices.Equal(got, want) {
		t.Errorf("flagScope = %q, want %q", got, want)
	}
	if got := parseGoFlags([]string{"-gcflags=all=-N"}).flagScope(); len(got) != 0 {
		t.Errorf("an absolute pattern keys %q", got)
	}
	ld := parseGoFlags([]string{"-ldflags=-X a.v=1", "-ldflags=./f=-X a.v=2"})
	ld.cmdline, ld.workDir, ld.envGoFlags = []string{"m/a", "m/b"}, "/w", "-ldflags=-X=a.v=env"
	if got, want := ld.flagScope(), []string{"cwd=/w"}; !slices.Equal(got, want) {
		t.Errorf("ldflags scope = %q, want %q: only the tested package's own link reads them", got, want)
	}
}

func TestAProfileKeepsTheGoflagsLdflagsWithoutStripping(t *testing.T) {
	rf := parseGoFlags([]string{"-ldflags=-X a.b=c"})
	if got, want := rf.linkArgs("-ldflags=-X=a.v=env", true), []string{"-ldflags=-X=a.v=env", "-ldflags=-X a.b=c"}; !slices.Equal(got, want) {
		t.Errorf("linkArgs = %q, want %q", got, want)
	}
}
