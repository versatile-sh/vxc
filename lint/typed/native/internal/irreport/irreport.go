// Package irreport reports the diagnostics of the ported IR checks over the ranges staticcheck's report package gives
// them: the source node of an IR value or instruction, or the node itself.
package irreport

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"

	"golang.org/x/tools/go/analysis"
)

// Positioner is anything a diagnostic can be reported on: a syntax node, an IR value or an IR instruction.
type Positioner interface {
	Pos() token.Pos
}

type fullPositioner interface {
	Pos() token.Pos
	End() token.Pos
}

type sourcer interface {
	Source() ast.Node
}

func span(n Positioner) (pos, end token.Pos, ok bool) {
	switch n := n.(type) {
	case sourcer:
		s := n.Source()
		if s == nil {
			return 0, 0, false
		}
		return s.Pos(), s.End(), true
	case fullPositioner:
		return n.Pos(), n.End(), true
	default:
		return n.Pos(), token.NoPos, true
	}
}

// Related returns the related information upstream attaches for n, and false when n has no source to point at.
func Related(n Positioner, message string) (analysis.RelatedInformation, bool) {
	pos, end, ok := span(n)
	return analysis.RelatedInformation{Pos: pos, End: end, Message: message}, ok
}

// Report reports message over the range of n with its related information; like upstream, it panics when n has no
// source.
func Report(pass *analysis.Pass, n Positioner, message string, related ...analysis.RelatedInformation) {
	pos, end, ok := span(n)
	if !ok {
		panic(fmt.Sprintf("no valid position for reporting node %v", n))
	}
	if len(related) == 0 {
		related = nil
	}
	pass.Report(analysis.Diagnostic{Pos: pos, End: end, Message: message, Related: related})
}

// DisplayPosition is the position upstream prints for p: the one a //line directive gives when it names a Go file,
// the file's own otherwise.
func DisplayPosition(fset *token.FileSet, p token.Pos) token.Position {
	if p == token.NoPos {
		return token.Position{}
	}
	pos := fset.PositionFor(p, false)
	adj := fset.PositionFor(p, true)
	if filepath.Ext(adj.Filename) == ".go" {
		return adj
	}
	return pos
}
