// Package analyzer holds the types a registry fills and the typed engine runs, so a registry needs no engine import.
package analyzer

import (
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Analyzer is an analyzer the engine can run; a package importing none of Imports (nil: any; ImportsFor: by settings)
// gets no finding. Native is the vxc port; Ext is the extension of the registry it came from (nil: none).
type Analyzer struct {
	*analysis.Analyzer
	Imports           []string
	ImportsFor        func(settings map[string]any) []string
	Linter            string
	Configure         func(settings map[string]any) (*analysis.Analyzer, error)
	Native            *analysis.Analyzer
	NativeConfigure   func(settings map[string]any) (*analysis.Analyzer, error)
	NativeConfigureAt func(settings map[string]any, workdir string) (*analysis.Analyzer, error)
	Ext               *Extension
}

// Extension is what a registry of hosted analyzers plugs into a run of its analyzers: the unscoped fact sources, the
// IR builders, the staticcheck config, the result names of wrapcheck and the contextcheck scope.
type Extension struct {
	All               func() []*analysis.Analyzer
	AwaitingFlip      func(name string) bool
	StaticcheckConfig *analysis.Analyzer
	IRBuilders        []*analysis.Analyzer
	IRFactOnly        []*analysis.Analyzer
	SkipIRBodies      func(skip func(*types.Package) func(*types.Func) bool)
	ResultNames       ResultNames
	ContextcheckScope func(linted []string) func(pkgPath string) bool
}

// ResultNames hooks the analyzer named Analyzer that prints callee signatures as the compiler's export data spells them.
type ResultNames struct {
	Analyzer       string
	Set            func(pkg *types.Package, named func(*token.FileSet, *types.Func) bool) func()
	RangesOverFunc func(types.Type) bool
}
