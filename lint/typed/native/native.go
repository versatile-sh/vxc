// Package native lists the staticcheck checks ported into vxc: each reports exactly what the hosted upstream analyzer
// of the same name reports, on go/ast and go/types alone, without staticcheck's pattern matcher or IR.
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
)

// Checks holds the ported checks, each under the name of the staticcheck analyzer it replaces.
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
}
