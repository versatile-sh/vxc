package host

import (
	"github.com/nunnatsa/ginkgolinter"
	"github.com/nunnatsa/ginkgolinter/config"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func ginkgolinterLinter(s typedapi.GinkgolinterSettings) (*analysis.Analyzer, error) {
	return ginkgolinter.NewAnalyzerWithConfig(&config.Config{
		SuppressLen:               s.SuppressLen,
		SuppressNil:               s.SuppressNil,
		SuppressErr:               s.SuppressErr,
		SuppressCompare:           s.SuppressCompare,
		SuppressAsync:             s.SuppressAsync,
		SuppressTypeCompare:       s.SuppressTypeCompare,
		ForbidFocus:               s.ForbidFocus,
		AllowHaveLen0:             s.AllowHaveLenZero,
		ForceExpectTo:             s.ForceExpectTo,
		ValidateAsyncIntervals:    s.ValidateAsyncIntervals,
		ForbidSpecPollution:       s.ForbidSpecPollution,
		ForceSucceedForFuncs:      s.ForceSucceed,
		ForceAssertionDescription: s.ForceAssertionDescription,
		ForeToNot:                 s.ForceToNot,
	}), nil
}
