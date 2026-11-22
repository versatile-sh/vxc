// Package goast converts a vxc_parser node store into the go/ast tree go/parser builds for the same file with
// ParseComments and SkipObjectResolution: same nodes, positions, comment groups and Doc and Comment links.
package goast

import (
	"bytes"
	"go/ast"
	"go/token"
	"path/filepath"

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
	file := fset.AddFile(filename, -1, len(f.Src))
	lines := make([]int, len(f.Lines))
	for i, l := range f.Lines {
		lines[i] = int(l)
	}
	file.SetLines(lines)
	dir, _ := filepath.Split(filename)
	for _, d := range f.LineDirs {
		name := d.Filename
		if name == "" && d.HasColumn {
			name = file.Position(file.Pos(d.Offset)).Filename
		} else if name != "" {
			name = filepath.Clean(name)
			if !filepath.IsAbs(name) {
				name = filepath.Join(dir, name)
			}
		}
		file.AddLineColumnInfo(d.Next, name, d.Line, d.Column)
	}
	c := &converter{f: f, file: file, base: file.Base(), names: make([]string, len(f.NameOff))}
	c.groups = make([]*ast.CommentGroup, len(f.Groups))
	for i, g := range f.Groups {
		list := make([]*ast.Comment, g.End-g.Start)
		for j, t := range f.Comments[g.Start:g.End] {
			list[j] = &ast.Comment{Slash: c.pos(t), Text: commentText(f.TokText(t))}
		}
		c.groups[i] = &ast.CommentGroup{List: list}
	}
	return c.root(1)
}

func (c *converter) root(id vx.NodeID) *ast.File {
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
	return &ast.Ident{NamePos: c.pos(n.Tok()), Name: c.names[name]}
}

func (c *converter) pos(t uint32) token.Pos {
	if t == vx.NoTok {
		return token.NoPos
	}
	return token.Pos(c.base + int(c.f.TokOff[t]))
}

func (c *converter) end(t uint32) token.Pos { return token.Pos(c.base + int(c.f.TokEnd[t])) }

func (c *converter) closing(t uint32) token.Pos {
	if t == vx.NoTok {
		return token.NoPos
	}
	return c.pos(c.f.Match[t])
}

func (c *converter) op(t uint32) token.Token { return c.f.TokKind[t].Token() }

func (c *converter) text(t uint32) string {
	b := c.f.TokText(t)
	if len(b) > 0 && b[0] == '`' && bytes.IndexByte(b, '\r') >= 0 {
		return string(stripCR(b, false))
	}
	return string(b)
}

func (c *converter) group(g uint32) *ast.CommentGroup {
	if g == 0 {
		return nil
	}
	return c.groups[g-1]
}

func commentText(b []byte) string {
	if bytes.IndexByte(b, '\r') < 0 {
		return string(b)
	}
	if b[1] == '/' && b[len(b)-1] == '\r' {
		b = b[:len(b)-1]
	}
	return string(stripCR(b, b[1] == '*'))
}

func stripCR(b []byte, comment bool) []byte {
	c := make([]byte, len(b))
	i := 0
	for j, ch := range b {
		if ch != '\r' || comment && i > len("/*") && c[i-1] == '*' && j+1 < len(b) && b[j+1] == '/' {
			c[i] = ch
			i++
		}
	}
	return c[:i]
}
