package typed

import "github.com/versatile-sh/vxc/lint/typed/analyzer"

// Analyzer is an analyzer the engine can run, as package analyzer defines it.
type Analyzer = analyzer.Analyzer

// Extension is what a registry of hosted analyzers plugs into a run, as package analyzer defines it.
type Extension = analyzer.Extension

func extensionOf(as []Analyzer) Extension {
	for _, a := range as {
		if a.Ext != nil {
			return *a.Ext
		}
	}
	return Extension{}
}
