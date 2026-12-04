package nilerr_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/nilerr"
)

func TestUpstreamTestData(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nilerr.Analyzer, "a")
}
