package typed_test

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func TestPrefilterKeepsThePackageAnImportNames(t *testing.T) {
	as, err := full.Select([]string{"errstring"})
	if err != nil {
		t.Fatal(err)
	}
	as[0].Imports = []string{"example.com/m/q"}
	res, err := typed.Run(t.Context(), typed.Options{Dir: fixture(t), Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
	if err != nil || len(res.Errors) > 0 {
		t.Fatal(err, res.Errors)
	}
	if res.Stats.Roots != 3 || res.Stats.Prefilter != 1 {
		t.Fatalf("roots %d, prefiltered %d; want 3 and 1: p imports q, q is q, only r is skipped", res.Stats.Roots, res.Stats.Prefilter)
	}
}
