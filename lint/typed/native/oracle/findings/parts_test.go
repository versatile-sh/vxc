package findings_test

import (
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/internal/oracletest"
)

func TestTheVariantRunsOfGosecSpreadOverEveryPart(t *testing.T) {
	t.Parallel()
	const heaviest = "gosec"
	parts := map[int]int{}
	for unit, part := range oracletest.UnitParts(unitLeaves(t), oracletest.Parts) {
		if check, _, _ := strings.Cut(unit, "."); check == heaviest {
			parts[part]++
		}
	}
	if len(parts) != oracletest.Parts {
		t.Errorf("the runs of %s, which take about two thirds of the time of this test under -race, land on %d of %d parts (%v), so one part outlasts the CI shards around it", heaviest, len(parts), oracletest.Parts, parts)
	}
}
