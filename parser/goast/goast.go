// Package goast converts a vxc_parser node store into the go/ast tree go/parser builds for the same file with
// ParseComments and SkipObjectResolution: same nodes, positions, comment groups and Doc and Comment links.
package goast

import (
	"go/ast"
	"go/token"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

type converter struct {
	f      *vx.File
	file   *token.File
	base   int
	groups []*ast.CommentGroup
	names  []string
}

// Convert adds the file to fset under filename, with its line table and line directives, and returns its go/ast tree.
// Function bodies the store left lazy convert to blocks without statements.
func Convert(fset *token.FileSet, filename string, f *vx.File) *ast.File {
	file := f.TokenFile(fset, filename)
	c := &converter{f: f, file: file, base: file.Base(), names: make([]string, len(f.NameOff))}
	c.groups = make([]*ast.CommentGroup, len(f.Groups))
	for i, g := range f.Groups {
		list := make([]*ast.Comment, g.End-g.Start)
		for j, t := range f.Comments[g.Start:g.End] {
			list[j] = &ast.Comment{Slash: c.pos(t), Text: f.LitText(t)}
		}
		c.groups[i] = &ast.CommentGroup{List: list}
	}
	return c.root(1)
}

func (c *converter) root(id vx.NodeID) *ast.File {
	if c.f.Aborted {
		return &ast.File{Name: new(ast.Ident), FileStart: token.Pos(c.base), FileEnd: token.Pos(c.base + len(c.f.Src))}
	}
	r := c.f.Root(id)
	out := &ast.File{
		Doc:       c.group(r.Doc()),
		Package:   c.pos(r.Tok()),
		Name:      c.asIdent(r.Name()),
		Decls:     c.listDecl(r.Decls()),
		FileStart: token.Pos(c.base),
		FileEnd:   token.Pos(c.base + len(c.f.Src)),
		GoVersion: c.f.GoVersion,
	}
	if len(c.groups) > 0 {
		out.Comments = c.groups
	}
	for _, d := range out.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			for _, s := range g.Specs {
				out.Imports = append(out.Imports, s.(*ast.ImportSpec))
			}
		}
	}
	return out
}

func (c *converter) ident(id vx.NodeID) *ast.Ident {
	n := c.f.Ident(id)
	name := n.NameID()
	if c.names[name] == "" {
		c.names[name] = string(c.f.Name(name))
	}
	pos := c.pos(n.Tok())
	if n.Tok() == vx.NoTok {
		pos = c.raw(n.Pos())
	}
	return &ast.Ident{NamePos: pos, Name: c.names[name]}
}

func (c *converter) emptyPath(id vx.NodeID) *ast.BasicLit {
	pos := c.pos(c.f.Tok[id])
	return &ast.BasicLit{ValuePos: pos, ValueEnd: pos, Kind: token.STRING}
}

func (c *converter) raw(v uint32) token.Pos {
	if v == 0 {
		return token.NoPos
	}
	return token.Pos(c.base + int(v) - 1)
}

func (c *converter) tokOp(t uint32) token.Token {
	if t == vx.NoTok {
		return token.ILLEGAL
	}
	return c.f.TokKind[t].Token()
}

func (c *converter) pos(t uint32) token.Pos {
	if t == vx.NoTok {
		return token.NoPos
	}
	return token.Pos(c.base + int(c.f.TokOff[t]))
}

func (c *converter) end(t uint32) token.Pos { return token.Pos(c.base + int(c.f.TokEnd[t])) }

func (c *converter) op(t uint32) token.Token { return c.f.TokKind[t].Token() }

func (c *converter) text(t uint32) string { return c.f.LitText(t) }

func (c *converter) group(g uint32) *ast.CommentGroup {
	if g == 0 {
		return nil
	}
	return c.groups[g-1]
}

// Span returns the offsets go/ast's Pos and End give for node id, or -1 for an invalid position.
func Span(f *vx.File, id vx.NodeID) (pos, end int) {
	c := &converter{f: f, base: 1, names: make([]string, len(f.NameOff)), groups: make([]*ast.CommentGroup, len(f.Groups))}
	for i := range c.groups {
		c.groups[i] = &ast.CommentGroup{}
	}
	n := c.node(id)
	return int(n.Pos()) - 1, int(n.End()) - 1
}

func (c *converter) misplacedAssign(id vx.NodeID) *ast.BinaryExpr {
	n := c.f.MisplacedAssign(id)
	return &ast.BinaryExpr{X: c.asExpr(n.X()), OpPos: c.pos(n.Tok()), Op: token.EQL, Y: c.asExpr(n.Y())}
}
