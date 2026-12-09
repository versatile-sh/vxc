package typed

import (
	"fmt"
	"runtime"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
)

func TestACgoFindingNamesTheSourceInThePackageDirectory(t *testing.T) {
	n := &node{pkg: &Package{Dir: "/work/m", CgoFiles: []string{"c.go"}, GoFiles: []string{"a.go"}}}
	for name, want := range map[string]string{
		"/other/m/c.go":       "/work/m/c.go",
		"/work/m/c.go":        "/work/m/c.go",
		"/other/m/a.go":       "/other/m/a.go",
		"/cache/go-build/x-d": "/cache/go-build/x-d",
	} {
		if got := n.sourcePath(name); got != want {
			t.Errorf("sourcePath(%q) = %q, want %q", name, got, want)
		}
	}
	plain := &node{pkg: &Package{Dir: "/work/m", GoFiles: []string{"a.go"}}}
	if got := plain.sourcePath("/other/m/a.go"); got != "/other/m/a.go" {
		t.Errorf("pure Go package rewrote %q", got)
	}
}

func TestAModuleWithoutAGoDirectiveIsCheckedAsGo116(t *testing.T) {
	for _, tc := range []struct {
		mod  *Module
		want string
	}{
		{&Module{Path: "m"}, "go1.16"},
		{&Module{Path: "m", GoVersion: "1.22"}, "go1.22"},
		{nil, release(runtime.Version())},
	} {
		if got := (&node{pkg: &Package{Module: tc.mod}}).goVersion(); got != tc.want {
			t.Errorf("goVersion(%+v) = %q, want %q", tc.mod, got, tc.want)
		}
	}
}

func TestAStandardLibraryPackageIsCheckedAtTheToolchainVersion(t *testing.T) {
	for _, tc := range []struct{ toolchain, built, want string }{
		{"go1.27.3", "go1.27.3", "go1.27.3"},
		{"go1.27.0", "go1.27.3", "go1.27.0"},
		{"go1.27.4 X:nocoverageredesign", "go1.27.3", "go1.27.4"},
		{"go1.28.0", "go1.27.3", "go1.27.3"},
		{"devel go1.28-abc Sat", "go1.27.3", "go1.27.3"},
		{"", "go1.27.3", "go1.27.3"},
	} {
		if got := toolchainVersion(tc.toolchain, tc.built); got != tc.want {
			t.Errorf("toolchainVersion(%q, %q) = %q, want %q", tc.toolchain, tc.built, got, tc.want)
		}
	}
	n := &node{g: &graph{ext: hosted, env: Env{GoVersion: runtime.Version()}}, pkg: &Package{Standard: true}}
	if got, want := n.goVersion(), release(runtime.Version()); got != want {
		t.Errorf("goVersion of a standard library package = %q, want %q", got, want)
	}
}

func TestRelatedFindingsAreKeptPerMainAndDroppedWithADuplicateMain(t *testing.T) {
	at := func(line int, msg string) finding {
		return finding{File: "a.go", Line: line, Col: 1, Rule: "SA5011", Message: msg}
	}
	rel := "SA5011" + port.RelatedInfo + "this check suggests that the pointer can be nil"
	run := []finding{at(5, "m1"), at(2, rel), at(6, "m2"), at(2, rel), at(5, "m1"), at(2, rel)}
	var got []string
	for _, f := range appendUnique(nil, map[port.Finding]bool{}, run) {
		got = append(got, fmt.Sprintf("%d:%s", f.Pos.Line, f.Message))
	}
	want := []string{"5:m1", "2:" + rel, "6:m2", "2:" + rel}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestOnlyADependencyThatNoRunReportsOnHasItsBodiesStripped(t *testing.T) {
	for name, tc := range map[string]struct {
		n    *node
		want bool
	}{
		"module dependency":   {&node{mode: modeFacts, pkg: &Package{DepOnly: true, Module: &Module{Path: "m", Main: true}}}, true},
		"vendored dependency": {&node{mode: modeFacts, pkg: &Package{DepOnly: true, Dir: "/w/vendor/x", Module: &Module{Path: "x", Version: "v1.0.0"}}}, true},
		"root":                {&node{mode: modeFacts, root: true, pkg: &Package{Module: &Module{Path: "m"}}}, false},
		"tested variant":      {&node{mode: modeFacts, pkg: &Package{Module: &Module{Path: "m"}}}, false},
		"signature mode":      {&node{mode: modeSig, pkg: &Package{DepOnly: true, Module: &Module{Path: "m"}}}, false},
		"cgo":                 {&node{mode: modeFacts, pkg: &Package{DepOnly: true, CgoFiles: []string{"c.go"}, Module: &Module{Path: "m"}}}, false},
		"no module":           {&node{mode: modeFacts, pkg: &Package{DepOnly: true}}, false},
	} {
		tc.n.g = &graph{ext: hosted}
		if got := tc.n.strippable(); got != tc.want {
			t.Errorf("%s: strippable = %v, want %v", name, got, tc.want)
		}
	}
}
