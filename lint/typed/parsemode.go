package typed

import (
	"go/parser"
	"slices"

	"golang.org/x/tools/go/analysis"
)

var objectReaders = map[string]bool{
	"errorlint":        true,
	"fatcontext":       true,
	"gocritic":         true,
	"gosec":            true,
	"httpresponse":     true,
	"ineffassign":      true,
	"makezero":         true,
	"revive":           true,
	"sigchanyzer":      true,
	"testinggoroutine": true,
	"thelper":          true,
	"unreachable":      true,
}

func readsObjects(a *analysis.Analyzer) bool { return objectReaders[a.Name] }

func parseMode(m mode, run []*analysis.Analyzer) parser.Mode {
	if m == modeSig {
		return parser.SkipObjectResolution
	}
	pmode := parser.AllErrors | parser.ParseComments
	if !slices.ContainsFunc(run, readsObjects) {
		pmode |= parser.SkipObjectResolution
	}
	return pmode
}
