package varnamelen_test

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/varnamelen"
)

func TestTieOrderIsStableAcrossRuns(t *testing.T) {
	var first []string
	for range 20 {
		results := analysistest.Run(t, analysistest.TestData(), varnamelen.Analyzer, "tie")
		var got []string
		for _, d := range results[0].Diagnostics {
			got = append(got, d.Message)
		}
		if first == nil {
			first = got
			continue
		}
		if !slices.Equal(got, first) {
			t.Fatalf("diagnostics order changed between runs:\nfirst: %q\nthis:  %q", first, got)
		}
	}
}
