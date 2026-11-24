// Package shallow parses a Go file without its function bodies when no rule reads them: vxc_parser builds the
// declarations with every body left lazy and converts them to go/ast, so every other node, offset and comment is real.
package shallow

import (
	"fmt"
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
	full   syntax.Parser
	f      *vx.File
	bodies []body
	ids    []vx.NodeID

	skipped []vx.NodeID
}

type body struct {
	id          vx.NodeID
	open, close uint32
}

// Parse returns the tree of src and whether its bodies are empty, when need, given that tree, asks for none; those bodies
// are only recognized, and a file vxc_parser rejects gets go/parser's tree and error.
func (p *Parser) Parse(fset *token.FileSet, path string, src []byte, need func(*ast.File) port.Need) (*ast.File, bool, error) {
	if !p.prepare(src) {
		return fallback(fset, path, src)
	}
	if len(p.bodies) > 0 {
		if f := goast.Convert(fset, path, p.f); !p.needsBodies(need(f)) {
			if p.checkBodies() {
				return f, true, nil
			}
			return fallback(fset, path, src)
		}
		if !p.parseBodies() {
			return fallback(fset, path, src)
		}
	}
	return goast.Convert(fset, path, p.f), false, nil
}

// Full returns the full tree of src: vxc_parser with every body parsed, or go/parser's tree for a file it rejects.
func (p *Parser) Full(fset *token.FileSet, path string, src []byte) (*ast.File, error) {
	if !p.prepare(src) || !p.parseBodies() {
		f, _, err := fallback(fset, path, src)
		return f, err
	}
	return goast.Convert(fset, path, p.f), nil
}

// Store parses src with lazy bodies and returns its node store, valid until the next parse; false when vxc_parser
// reports an error outside the bodies.
func (p *Parser) Store(src []byte) (*vx.File, bool) {
	if !p.prepare(src) {
		return nil, false
	}
	return p.f, true
}

// FullTree parses f.Src, bodies included, into the worker's buffers and returns the Tree for f.AST's positions, valid
// until the next parse; res is shared by every rule that reads it.
func (p *Parser) FullTree(f port.File, res *Resolution) Tree {
	p.full.Bodies = syntax.All
	s, _ := p.full.Parse(f.Src)
	return Tree{File: f, Store: s, Base: f.AST.FileStart, Full: true, res: res}
}

// Valid reports whether vxc_parser accepts src, every body included, without building a function body's nodes. False is
// no verdict: go/parser may accept src, so the caller parses it to learn its error.
func (p *Parser) Valid(src []byte) bool { return p.prepare(src) && p.checkBodies() }

// Lazy reports whether the last store has function bodies left unparsed.
func (p *Parser) Lazy() bool { return len(p.bodies) > 0 }

// ParseBodies parses the lazy bodies of the last store, src; when vxc_parser rejects one it returns go/parser's error.
func (p *Parser) ParseBodies(fset *token.FileSet, path string, src []byte) error {
	return p.settle(p.parseBodies(), fset, path, src)
}

// ParseBodiesIf parses the lazy bodies of the last store for which want, given the tokens of the braces, is true and only
// validates the others; when vxc_parser rejects one it returns go/parser's error.
func (p *Parser) ParseBodiesIf(fset *token.FileSet, path string, src []byte, want func(open, close uint32) bool) error {
	p.ids, p.skipped = p.ids[:0], p.skipped[:0]
	for _, b := range p.bodies {
		if want(b.open, b.close) {
			p.ids = append(p.ids, b.id)
		} else {
			p.skipped = append(p.skipped, b.id)
		}
	}
	return p.settle(p.p.ParseBodies(p.ids) == nil && p.p.CheckBodies(p.skipped) == nil, fset, path, src)
}

// CheckBodies validates the lazy bodies of the last store without building their nodes; when one is not proven valid it
// returns go/parser's error for src.
func (p *Parser) CheckBodies(fset *token.FileSet, path string, src []byte) error {
	return p.settle(p.checkBodies(), fset, path, src)
}

func (p *Parser) settle(ok bool, fset *token.FileSet, path string, src []byte) error {
	if ok {
		return nil
	}
	if _, _, err := fallback(fset, path, src); err != nil {
		return err
	}
	return fmt.Errorf("%s: vxc_parser rejects a function body that go/parser accepts", path)
}

// Convert returns the go/ast tree of the last store.
func (p *Parser) Convert(fset *token.FileSet, path string) *ast.File {
	return goast.Convert(fset, path, p.f)
}

func fallback(fset *token.FileSet, path string, src []byte) (*ast.File, bool, error) {
	f, err := parser.ParseFile(fset, path, src, mode)
	return f, false, err
}

func (p *Parser) prepare(src []byte) bool {
	f, err := p.p.Parse(src)
	if err != nil {
		return false
	}
	p.f = f
	p.bodies = p.bodies[:0]
	f.Each(vx.KindBlockStmt, func(id vx.NodeID) {
		if f.BlockStmt(id).Lazy()&1 != 0 {
			open := f.Tok[id]
			p.bodies = append(p.bodies, body{id, open, f.Match[open]})
		}
	})
	return true
}

func (p *Parser) parseBodies() bool { return p.p.ParseBodies(p.bodyIDs()) == nil }

func (p *Parser) checkBodies() bool { return p.p.CheckBodies(p.bodyIDs()) == nil }

func (p *Parser) bodyIDs() []vx.NodeID {
	p.ids = p.ids[:0]
	for _, b := range p.bodies {
		p.ids = append(p.ids, b.id)
	}
	return p.ids
}

func (p *Parser) needsBodies(need port.Need) bool {
	if need.All {
		return true
	}
	if len(need.Uses) == 0 && need.Literal == nil {
		return false
	}
	var bare, qualified []port.Use
	for _, u := range need.Uses {
		if u.Qualifier == "" {
			bare = append(bare, u)
		} else {
			qualified = append(qualified, u)
		}
	}
	kinds := p.f.TokKind
	for _, b := range p.bodies {
		for t := b.open + 1; t < b.close; t++ {
			switch kinds[t] {
			case scan.Period:
				if len(qualified) > 0 && p.selects(qualified, b.open, t, b.close) {
					return true
				}
			case scan.Ident:
				for _, u := range bare {
					if u.Match(p.f.TokText(t)) {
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

func (p *Parser) selects(uses []port.Use, open, dot, limit uint32) bool {
	kinds := p.f.TokKind
	x := dot - 1
	for x > open && kinds[x] == scan.Comment {
		x--
	}
	sel := p.next(dot, limit)
	if x <= open || kinds[x] != scan.Ident || sel >= limit || kinds[sel] != scan.Ident {
		return false
	}
	qual, name := p.f.TokText(x), p.f.TokText(sel)
	for _, u := range uses {
		if string(qual) == u.Qualifier && u.Match(name) {
			return true
		}
	}
	return false
}

func (p *Parser) next(t, limit uint32) uint32 {
	kinds := p.f.TokKind
	for t++; t < limit && kinds[t] == scan.Comment; t++ {
	}
	return t
}
