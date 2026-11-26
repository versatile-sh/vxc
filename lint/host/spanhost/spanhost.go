// Package spanhost runs spancheck as an analyzer; it is a package of its own because spancheck reads go/ast objects,
// which the typed engine resolves only for the analyzers that name such a reader.
package spanhost

import (
	"slices"
	"sync"

	"github.com/jjti/go-spancheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/ctrlflow"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const doc = "Checks for mistakes with OpenTelemetry/Census spans."

// Analyzer returns spancheck configured with s.
func Analyzer(s typedapi.SpancheckSettings) *analysis.Analyzer {
	cfg := spancheck.NewDefaultConfig()
	if len(s.Checks) > 0 {
		cfg.EnabledChecks = s.Checks
	}
	cfg.IgnoreChecksSignaturesSlice = s.IgnoreCheckSignatures
	cfg.StartSpanMatchersSlice = append(slices.Clone(cfg.StartSpanMatchersSlice), s.ExtraStartSpanSignatures...)
	return spancheck.NewAnalyzerWithConfig(cfg)
}

// Default returns spancheck with its default settings, building the upstream analyzer on its first run.
func Default() *analysis.Analyzer {
	var once sync.Once
	var real *analysis.Analyzer
	return &analysis.Analyzer{
		Name:     "spancheck",
		Doc:      doc,
		Requires: []*analysis.Analyzer{ctrlflow.Analyzer, inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			once.Do(func() { real = Analyzer(typedapi.SpancheckSettings{}) })
			return real.Run(pass)
		},
	}
}
