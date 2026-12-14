package findings_test

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/internal/oracletest"
)

func ownFlagset(own map[string]int, check string) bool {
	for k, v := range own {
		if v > 0 && strings.HasPrefix(k, check+".") {
			return true
		}
	}
	return false
}

func TestPortedChecksMatchTheHostedOnesOnTestData(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	own := map[string]int{}
	runs := []oracletest.Variant{{Name: "", Settings: nil}}
	runs = append(runs, oracletest.Variants...)
	t.Run("fixtures", func(t *testing.T) {
		t.Parallel()
		for _, f := range oracletest.Fixtures(t) {
			if !f.Selected(t) {
				continue
			}
			fixtureRuns := runs
			if f.Flags != "" {
				fixtureRuns = oracletest.FlagsetRuns(t, f.Flags)
			}
			if reason := notCompared[filepath.Join(f.Set, f.Check)]; reason != "" {
				t.Logf("%s is not compared here: %s", f.Dir, reason)
				continue
			}
			for _, r := range fixtureRuns {
				if r.Settings != nil && r.Settings[f.Check] == nil {
					continue
				}
				t.Run(filepath.Join(f.Set, f.Check, f.Version, r.Name), func(t *testing.T) {
					pairs, label := oracletest.Ported(), ""
					t.Parallel()
					if hostBound[f.Check] && runtime.GOOS+"/"+runtime.GOARCH != oracletest.RecordedHost {
						t.Skipf("%s reads the GOOS and GOARCH of the process, and its record holds for %s only", f.Check, oracletest.RecordedHost)
					}
					if r.Settings != nil {
						pairs, label = r.Pairs(t), "."+r.Name
					}
					pairs = oracletest.SelectedPairs(t, pairs)
					compared := 0
					verdicts := f.Compare(t, pairs)
					f.Recorded(t, label, verdicts)
					for name, v := range verdicts {
						for _, d := range v.Diffs {
							t.Errorf("%s: %s", name, d)
						}
						compared += v.Compared
						if name == f.Check && (f.Set == "upstream" || f.Set == "extra" && !oracletest.HasUpstream(f.Check)) {
							mu.Lock()
							own[name+label] += v.Compared
							mu.Unlock()
						}
					}
					if err := f.Uncompared(verdicts); err != nil {
						t.Error(err)
					}
					t.Logf("%d diagnostics compared", compared)
				})
			}
		}
	})
	t.Cleanup(func() {
		names := typed.Ported()
		for _, r := range append(slices.Clone(oracletest.Variants), oracletest.FlagsetVariants...) {
			for n := range r.Settings {
				names = append(names, n+"."+r.Name)
			}
		}
		for _, n := range names {
			if base, _, _ := strings.Cut(n, "."); !oracletest.Selected(t, base) {
				continue
			}
			if base, _, _ := strings.Cut(n, "."); ownDataElsewhere[base] != "" {
				continue
			}
			if own[n] == 0 && (!oracletest.FlagsetChecks[n] || !ownFlagset(own, n)) && (!hostBound[n] || onRecordedHost()) {
				t.Errorf("the hosted %s reported nothing on its own test data (testdata/upstream, or testdata/extra when there is none): nothing was compared", n)
			}
			t.Logf("%s: %d diagnostics compared on its own upstream test data", n, own[n])
		}
	})
}

var notCompared = map[string]string{
	filepath.Join("upstream", "revive"): ownDataElsewhere["revive"],
}

var ownDataElsewhere = map[string]string{
	"revive":       "its upstream fixtures are bare statements that do not type-check, so lint/typed/native/revive TestNativeReportsWhatTheHostedReviveReports compares native and hosted on its own packages",
	"ginkgolinter": "its upstream fixtures import github.com/onsi, which the oracle module cannot resolve without a go.mod requirement; lint/typed/native/ginkgolinter TestB1FixtureMatchesHosted compares native and hosted on lint/host/testdata",
}
