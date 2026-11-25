// Package native lists the analyzers ported into vxc, each reporting exactly what the hosted upstream one of its name
// reports: Checks take no settings, Linters are hosted linters ported with their settings.
package native

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/qf1008"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1010"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1012"
	"github.com/versatile-sh/vxc/lint/typed/native/s1008"
	"github.com/versatile-sh/vxc/lint/typed/native/s1019"
	"github.com/versatile-sh/vxc/lint/typed/native/s1038"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1012"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1019"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4026"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4027"
	"github.com/versatile-sh/vxc/lint/typed/native/unparam"
	"github.com/versatile-sh/vxc/lint/typed/native/wastedassign"
)

// Checks holds the ported checks, each under the name of the hosted analyzer it replaces.
var Checks = []*analysis.Analyzer{
	qf1008.Analyzer,
	qf1010.Analyzer,
	qf1012.Analyzer,
	s1008.Analyzer,
	s1019.Analyzer,
	s1038.Analyzer,
	sa1012.Analyzer,
	sa1019.Analyzer,
	sa4026.Analyzer,
	sa4027.Analyzer,
	wastedassign.Analyzer,
}

// Linter is a ported hosted linter: the analyzer with the default settings and Configure, which builds it from the
// linters.settings entry its hosted analyzer reads.
type Linter struct {
	Analyzer  *analysis.Analyzer
	Configure func(settings map[string]any) (*analysis.Analyzer, error)
}

// Linters holds the ported hosted linters, each under the name of the linter it replaces.
var Linters = []Linter{
	{Analyzer: unparam.Analyzer, Configure: unparam.Configure},
}
