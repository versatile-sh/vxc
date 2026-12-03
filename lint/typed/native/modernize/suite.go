package modernize

import (
	"slices"

	"golang.org/x/tools/go/analysis"
)

// Suite lists the ported sub-analyzers of x/tools v0.52.0's modernize suite, in the order of its Suite.
var Suite = []*analysis.Analyzer{
	AnyAnalyzer,
	ErrorsAsTypeAnalyzer,
	ForVarAnalyzer,
	MapsLoopAnalyzer,
	MinMaxAnalyzer,
	NewExprAnalyzer,
	OmitZeroAnalyzer,
	PlusBuildAnalyzer,
	RangeIntAnalyzer,
	ReflectTypeForAnalyzer,
	slicesClipAnalyzer,
	SlicesContainsAnalyzer,
	SlicesSortAnalyzer,
	StdIteratorsAnalyzer,
	StringsBuilderAnalyzer,
	StringsCutPrefixAnalyzer,
	TestingContextAnalyzer,
	WaitGroupGoAnalyzer,
}

// Names are the sub-analyzers ported so far, in the order of Suite.
func Names() []string {
	out := make([]string, len(Suite))
	for i, a := range Suite {
		out[i] = a.Name
	}
	return out
}

// Without returns the analyzers of Suite whose name is not in disable.
func Without(disable []string) []*analysis.Analyzer {
	return slices.DeleteFunc(slices.Clone(Suite), func(a *analysis.Analyzer) bool { return slices.Contains(disable, a.Name) })
}
