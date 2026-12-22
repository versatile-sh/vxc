package typed

import (
	"fmt"
	"runtime/debug"

	"github.com/versatile-sh/vxc/lint/typedapi"
	"github.com/versatile-sh/vxc/tools/staticcheck/config"
	"golang.org/x/tools/go/analysis"
)

// AnalyzerError is an analyzer that panicked or returned an error on one package; the other analyzers still report.
type AnalyzerError struct {
	Package  string
	Analyzer string
	Err      error
}

// Error names the package, the analyzer and the failure, with the stack of a panic.
func (e *AnalyzerError) Error() string { return e.Package + ": " + e.Analyzer + ": " + e.Err.Error() }

// Unwrap returns the failure of the analyzer.
func (e *AnalyzerError) Unwrap() error { return e.Err }

func (g *graph) runAnalyzer(a *analysis.Analyzer, pass *analysis.Pass) (any, error) {
	if a == config.Analyzer && g.opts.Staticcheck != nil {
		return g.opts.Staticcheck, nil
	}
	return runPass(a, pass)
}

func runPass(a *analysis.Analyzer, pass *analysis.Pass) (res any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &typedapi.AnalyzerPanicError{Analyzer: a.Name, Message: fmt.Sprint(r), Stack: string(debug.Stack())}
		}
	}()
	return a.Run(pass)
}
