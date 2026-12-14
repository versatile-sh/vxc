package native_test

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

func dispatched() []pair {
	var out []pair
	for _, a := range native.Checks {
		if walking := callcheck.Walking(a); walking != nil {
			out = append(out, pair{want: walking, got: a})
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
		for _, f := range fixtures(t) {
			if !selected(t, f.check) || notCompared[filepath.Join(f.set, f.check)] != "" {
				continue
			}
			t.Run(filepath.Join(f.set, f.check, f.version), func(t *testing.T) {
				t.Parallel()
				for name, v := range f.compareAs(t, pairs, false) {
					for _, d := range v.diffs {
						t.Errorf("%s: %s", name, d)
					}
					mu.Lock()
					compared[name] += v.compared
					mu.Unlock()
				}
			})
		}
	})
	t.Cleanup(func() {
		for _, p := range pairs {
			if !selected(t, p.want.Name) {
				continue
			}
			if compared[p.want.Name] == 0 {
				t.Errorf("%s reported nothing on the test data, so its dispatch was not compared", p.want.Name)
			}
			t.Logf("%s: %d diagnostics compared, one walk per check against the shared dispatch", p.want.Name, compared[p.want.Name])
		}
	})
}
