package findings_test

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/internal/oracletest"
	"github.com/versatile-sh/vxc/lint/typed/native"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

func dispatched() []oracletest.Pair {
	var out []oracletest.Pair
	for _, a := range native.Checks {
		if walking := callcheck.Walking(a); walking != nil {
			out = append(out, oracletest.Pair{Want: walking, Got: a})
		}
	}
	return out
}

func TestSharedCallDispatchMatchesOneWalkPerCheck(t *testing.T) {
	t.Parallel()
	pairs := dispatched()
	if len(pairs) == 0 {
		t.Fatal("no ported check is made with callcheck.New")
	}
	var mu sync.Mutex
	compared := map[string]int{}
	t.Run("fixtures", func(t *testing.T) {
		t.Parallel()
		for _, f := range oracletest.Fixtures(t) {
			if !oracletest.Selected(t, f.Check) || notCompared[filepath.Join(f.Set, f.Check)] != "" {
				continue
			}
			t.Run(filepath.Join(f.Set, f.Check, f.Version), func(t *testing.T) {
				t.Parallel()
				for name, v := range f.CompareAs(t, pairs, false) {
					for _, d := range v.Diffs {
						t.Errorf("%s: %s", name, d)
					}
					mu.Lock()
					compared[name] += v.Compared
					mu.Unlock()
				}
			})
		}
	})
	t.Cleanup(func() {
		for _, p := range pairs {
			if !oracletest.Selected(t, p.Want.Name) {
				continue
			}
			if compared[p.Want.Name] == 0 {
				t.Errorf("%s reported nothing on the test data, so its dispatch was not compared", p.Want.Name)
			}
			t.Logf("%s: %d diagnostics compared, one walk per check against the shared dispatch", p.Want.Name, compared[p.Want.Name])
		}
	})
}
