// Package shallow parses a Go file without its function bodies when no rule reads them: vxc_parser builds the
// declarations with every body left lazy and converts them to go/ast, so every other node, offset and comment is real.
package shallow

import (
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/parser/goast"
	"github.com/versatile-sh/vxc/parser/scan"
	"github.com/versatile-sh/vxc/parser/syntax"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

const mode = parser.ParseComments | parser.SkipObjectResolution

// Parser holds the buffers of one worker; it is not safe for concurrent use.
type Parser struct {
	p      syntax.Parser
	f      *vx.File
	bodies []body
}

type body struct{ open, close uint32 }

// Parse returns the tree of src, and whether its function bodies are empty: when need, given the tree with empty bodies,
// asks for none. A file vxc_parser rejects, or whose bodies a rule reads, gets go/parser's full tree.
func (p *Parser) Parse(fset *token.FileSet, path string, src []byte, need func(*ast.File) port.Need) (*ast.File, bool, error) {
	if !p.prepare(src) || len(p.bodies) == 0 {
		f, err := parser.ParseFile(fset, path, src, mode)
		return f, false, err
	}
	f := goast.Convert(fset, path, p.f)
	if p.needsBodies(need(f)) {
		f, err := parser.ParseFile(fset, path, src, mode)
		return f, false, err
	}
	return f, true, nil
}

func (p *Parser) prepare(src []byte) bool {
	f, err := p.p.Parse(src)
	if err != nil {
		return false
	}
	p.f = f
	p.bodies = p.bodies[:0]
	f.Each(vx.KindBlockStmt, func(id vx.NodeID) {
		open := f.Tok[id]
		p.bodies = append(p.bodies, body{open, f.Match[open]})
	})
	return true
}

func (p *Parser) needsBodies(need port.Need) bool {
	if need.All {
		return true
	}
	if len(need.Uses) == 0 && need.Literal == nil {
		return false
	}
	kinds := p.f.TokKind
	for _, b := range p.bodies {
		for t := b.open + 1; t < b.close; t++ {
			switch kinds[t] {
			case scan.Ident:
				for _, u := range need.Uses {
					if p.uses(u, t, b.close) {
						return true
					}
				}
			case scan.String:
				if need.Literal != nil && need.Literal(p.f.TokText(t)) {
					return true
				}
			}
		}
	}
	return false
}

func (p *Parser) uses(u port.Use, t, limit uint32) bool {
	if u.Qualifier == "" {
		return u.Match(p.f.TokText(t))
	}
	if string(p.f.TokText(t)) != u.Qualifier {
		return false
	}
	dot := p.next(t, limit)
	sel := p.next(dot, limit)
	kinds := p.f.TokKind
	return sel < limit && kinds[dot] == scan.Period && kinds[sel] == scan.Ident && u.Match(p.f.TokText(sel))
}

func (p *Parser) next(t, limit uint32) uint32 {
	kinds := p.f.TokKind
	for t++; t < limit && kinds[t] == scan.Comment; t++ {
	}
	return t
}
