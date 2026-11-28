package typed

import (
	"debug/buildinfo"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/coverage"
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
		{nil, peerGoVersion},
	} {
		if got := (&node{pkg: &Package{Module: tc.mod}}).goVersion(); got != tc.want {
			t.Errorf("goVersion(%+v) = %q, want %q", tc.mod, got, tc.want)
		}
	}
}

func TestAStandardLibraryPackageIsCheckedAtTheGoVersionThatBuiltThePeer(t *testing.T) {
	for _, goVersion := range []string{"go1.27.3", "go1.26.4", "devel go1.28-abc Sat", ""} {
		n := &node{g: &graph{env: Env{GoVersion: goVersion}}, pkg: &Package{Standard: true}}
		if got := n.goVersion(); got != peerGoVersion {
			t.Errorf("goVersion with GOVERSION %q = %q, want %q", goVersion, got, peerGoVersion)
		}
	}
}

func TestThePeerGoVersionIsTheOneThatBuiltThePinnedGolangciLint(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	bin, err := exec.LookPath("golangci-lint")
	if err != nil || testing.Short() {
		t.Skip("golangci-lint is not installed")
	}
	out, err := exec.Command(bin, "--version").Output()
	if err != nil || !strings.Contains(string(out), strings.TrimPrefix(inv.Peer, "golangci-lint ")) {
		if os.Getenv("VX_SKIP_PEER_VERSION") != "" {
			t.Skipf("the golangci-lint on PATH is not %s", inv.Peer)
		}
		t.Fatalf("the golangci-lint on PATH is not %s: run through mise, or set VX_SKIP_PEER_VERSION=1", inv.Peer)
	}
	info, err := buildinfo.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if info.GoVersion != peerGoVersion {
		t.Errorf("%s is built with %s, peerGoVersion is %s", inv.Peer, info.GoVersion, peerGoVersion)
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
		tc.n.g = &graph{}
		if got := tc.n.strippable(); got != tc.want {
			t.Errorf("%s: strippable = %v, want %v", name, got, tc.want)
		}
	}
}
