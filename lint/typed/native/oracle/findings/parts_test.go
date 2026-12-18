package findings_test

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/internal/oracletest"
)

func TestTheVariantRunsOfGosecSpreadOverEveryPart(t *testing.T) {
	t.Parallel()
	const heaviest = "gosec"
	assign := parts(t)
	spread := map[int]int{}
	for _, r := range oracletest.Variants {
		if r.Settings[heaviest] == nil {
			continue
		}
		unit := runUnit(heaviest, r)
		part, ok := assign[unit]
		if !ok || unit == heaviest {
			t.Fatalf("the %s run of %s is not a unit of its own, so it cannot leave the part of the default run", r.Name, heaviest)
		}
		spread[part]++
	}
	if len(spread) != oracletest.Parts {
		t.Errorf("the variant runs of %s, which take about two thirds of the time of this test under -race, land on %d of %d parts (%v), so one part outlasts the CI shards around it", heaviest, len(spread), oracletest.Parts, spread)
	}
}

func TestEachOwnDataNameIsJudgedInThePartThatRanItsLeaves(t *testing.T) {
	t.Parallel()
	for _, f := range oracletest.Fixtures(t) {
		for _, r := range fixtureRuns(t, f, allRuns()) {
			name := f.Check
			if r.Settings != nil {
				name += "." + r.Name
			}
			if got, want := nameUnit(name), runUnit(f.Check, r); got != want {
				t.Errorf("%s: its leaves of %s run in unit %s, but its own data is judged in unit %s", name, f.Dir, want, got)
			}
		}
	}
}
