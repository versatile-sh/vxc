package predeclared

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	run := func(t *testing.T, setup func(), pattern ...string) {
		t.Helper()
		resetFlags()
		setup()
		analysistest.Run(t, analysistest.TestData(), Analyzer, pattern...)
	}

	run(t, func() { fModes = modeSet{declare, shadow} }, "foo")
	run(t, func() { fModes = modeSet{declare, shadow} }, "testfiles")
	run(t, func() { fModes = modeSet{declare, shadow}; fField = true }, "field")
	run(t, func() { fModes = modeSet{shadow}; fPkgLevel = true }, "pkglevel")
	run(t, func() { fModes = modeSet{declare, shadow}; fIgnore = "complex,print,max,len" }, "ign")
	run(t, func() { fModes = modeSet{declare, shadow}; fField = true }, "syncmap")
}
