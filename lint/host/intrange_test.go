package host

import (
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestIntrangeSkipsModulesBelowGo122(t *testing.T) {
	a := intrangeGated()
	pass := &analysis.Pass{Module: &analysis.Module{GoVersion: "1.15"}}
	if _, err := a.Run(pass); err != nil {
		t.Fatalf("Run on a go 1.15 module: %v, want no analysis and no error", err)
	}
}

func TestIntrangeReportsModulesAt122(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), intrangeGated(), "intrange")
}
