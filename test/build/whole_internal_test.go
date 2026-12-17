package build

import (
	"maps"
	"slices"
	"testing"
)

func TestOnlyPackagesGoVetsWithoutTheirTestFilesGiveFactsFromTheirOwnVet(t *testing.T) {
	deps := map[string]listed{}
	for _, id := range []string{"m/bare", "m/outside", "m/outside_test [m/outside.test]", "m/inside", "m/inside [m/inside.test]", "m/c"} {
		deps[id] = listed{ImportPath: id, listedVet: listedVet{GoFiles: []string{"a.go"}}}
	}
	pkgs := []Package{{ImportPath: "m/bare"}, {ImportPath: "m/outside", XTestGoFiles: []string{"x_test.go"}}, {ImportPath: "m/inside", TestGoFiles: []string{"a_test.go"}}, {ImportPath: "m/c", CgoFiles: []string{"c.go"}}}
	v := &vetter{cfg: Vet{Flags: []string{"-atomic", "-printf"}}, deps: deps}
	if got := slices.Sorted(maps.Keys(v.wholeAmong(pkgs))); !slices.Equal(got, []string{"m/bare", "m/outside"}) {
		t.Errorf("%v", got)
	}
	for _, flags := range [][]string{nil, {"-atomic"}} {
		v.cfg.Flags = flags
		if got := v.wholeAmong(pkgs); len(got) > 0 {
			t.Errorf("flags %q: %v, want none", flags, got)
		}
	}
}
