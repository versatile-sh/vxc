// Package doccomment is the comment rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: a doc comment of
// at most two lines on exported symbols, nothing else.
package doccomment

import (
	"bytes"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/parser/scan"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "doc-comment"

const maxLines = 2

// Rule reports missing, long or misplaced doc comments and every inline, trailing or block comment.
type Rule struct{ port.NoBodies }

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// Check runs the rule on one file; generated files are skipped, test files need no doc comment on exported symbols.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs Check on the node store.
func (Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	if t.Generated() {
		return true
	}
	c := &checker{t: t, s: t.Store, report: report, seen: make([]bool, len(t.Store.Groups)+1)}
	c.file()
	return true
}

type checker struct {
	t      shallow.Tree
	s      *vx.File
	report port.Report
	seen   []bool
}

func (c *checker) file() {
	root := c.s.Root(1)
	if root.Doc() != 0 {
		c.length(root.Doc())
	}
	for _, d := range root.Decls() {
		switch c.s.Kind[d] {
		case vx.KindFuncDecl:
			fn := c.s.FuncDecl(d)
			c.symbol(fn.Name(), c.funcExported(fn), fn.Doc())
		case vx.KindGenDecl:
			c.gen(c.s.GenDecl(d))
		}
	}
	pkg := int(c.s.TokOff[c.t.Package()])
	for i := range c.s.Groups {
		g := uint32(i) + 1
		if c.seen[g] {
			continue
		}
		list := c.t.Group(g)
		last := list[len(list)-1]
		end := int(c.s.TokOff[last]) + len(c.t.Text(last))
		if end < pkg || c.allDirectives(g) || isExampleOutput(c.t.Text(list[0])) {
			continue
		}
		c.report(c.t.Tok(list[0]), "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol")
	}
}

func (c *checker) gen(d vx.GenDecl) {
	grouped := d.Lparen() != vx.NoTok
	switch c.s.TokKind[d.Tok()] {
	case scan.Import:
		for _, id := range d.Specs() {
			if c.s.Kind[id] != vx.KindImportSpec {
				continue
			}
			is := c.s.ImportSpec(id)
			if path := is.Path(); c.s.Kind[path] == vx.KindBasicLit && string(c.s.TokText(c.s.Tok[path])) == `"C"` {
				c.seen[d.Doc()] = true
				c.seen[is.Doc()] = true
			}
		}
	case scan.Type:
		for _, id := range d.Specs() {
			ts := c.s.TypeSpec(id)
			doc := ts.Doc()
			if doc == 0 && !grouped {
				doc = d.Doc()
			}
			name, _ := c.t.Ident(ts.Name())
			c.symbol(ts.Name(), shallow.Exported(name), doc)
			c.members(ts.Type())
		}
		if grouped && d.Doc() != 0 {
			c.group(d)
		}
	case scan.Const, scan.Var:
		for _, id := range d.Specs() {
			vs := c.s.ValueSpec(id)
			names := vs.Names()
			exported := false
			for _, n := range names {
				name, _ := c.t.Ident(n)
				exported = exported || shallow.Exported(name)
			}
			doc := vs.Doc()
			if doc == 0 && !grouped {
				doc = d.Doc()
			}
			if doc != 0 || !grouped || d.Doc() == 0 || !exported {
				c.symbol(names[0], exported, doc)
			}
			c.trailing(vs.Comment())
		}
		if grouped && d.Doc() != 0 {
			c.group(d)
		}
	}
}

func (c *checker) group(d vx.GenDecl) {
	for _, id := range d.Specs() {
		var names []vx.NodeID
		switch c.s.Kind[id] {
		case vx.KindValueSpec:
			names = c.s.ValueSpec(id).Names()
		case vx.KindTypeSpec:
			names = []vx.NodeID{c.s.TypeSpec(id).Name()}
		}
		for _, n := range names {
			if name, _ := c.t.Ident(n); shallow.Exported(name) {
				c.length(d.Doc())
				return
			}
		}
	}
	c.seen[d.Doc()] = true
	c.report(c.t.Tok(c.t.Group(d.Doc())[0]), "doc comment on an unexported group: delete it")
}

func (c *checker) symbol(id vx.NodeID, exported bool, doc uint32) {
	if doc != 0 && c.allDirectives(doc) {
		c.seen[doc] = true
		doc = 0
	}
	name, pos := c.t.Ident(id)
	switch {
	case doc == 0 && exported && !c.t.Test && string(name) != "_":
		c.report(pos, "exported %s has no doc comment", name)
	case doc == 0:
	case exported:
		c.length(doc)
	default:
		c.seen[doc] = true
		c.report(c.t.Tok(c.t.Group(doc)[0]), "doc comment on unexported %s: delete it, the name and the test carry the intent", name)
	}
}

func (c *checker) members(typ vx.NodeID) {
	c.s.Walk(typ, func(id vx.NodeID) bool {
		var fields vx.NodeID
		switch c.s.Kind[id] {
		case vx.KindStructType:
			fields = c.s.StructType(id).Fields()
		case vx.KindInterfaceType:
			fields = c.s.InterfaceType(id).Methods()
		}
		if fields == 0 {
			return true
		}
		for _, fl := range c.s.FieldList(fields).List() {
			field := c.s.Field(fl)
			if field.Doc() != 0 {
				c.length(field.Doc())
			}
			c.trailing(field.Comment())
		}
		return true
	}, nil)
}

func (c *checker) trailing(g uint32) {
	if g != 0 && !c.allDirectives(g) {
		c.seen[g] = true
		c.report(c.t.Tok(c.t.Group(g)[0]), "trailing comment: delete it, or move it into the doc comment")
	}
}

func (c *checker) length(doc uint32) {
	c.seen[doc] = true
	lines := 0
	for _, cm := range c.t.Group(doc) {
		if text := c.t.Text(cm); !isDirective(text) {
			lines += bytes.Count(bytes.TrimRight(text, "\n"), []byte("\n")) + 1
		}
	}
	if lines > maxLines {
		c.report(c.t.Tok(c.t.Group(doc)[0]), "doc comment has %d lines, the limit is %d", lines, maxLines)
	}
}

func (c *checker) funcExported(fn vx.FuncDecl) bool {
	if name, _ := c.t.Ident(fn.Name()); !shallow.Exported(name) {
		return false
	}
	if fn.Recv() == 0 || len(c.s.FieldList(fn.Recv()).List()) == 0 {
		return true
	}
	t := c.s.Field(c.s.FieldList(fn.Recv()).List()[0]).Type()
	if c.s.Kind[t] == vx.KindStarExpr {
		t = c.s.StarExpr(t).X()
	}
	switch c.s.Kind[t] {
	case vx.KindIndexExpr:
		t = c.s.IndexExpr(t).X()
	case vx.KindIndexListExpr:
		t = c.s.IndexListExpr(t).X()
	}
	if c.s.Kind[t] != vx.KindIdent {
		return false
	}
	name, _ := c.t.Ident(t)
	return shallow.Exported(name)
}

func (c *checker) allDirectives(g uint32) bool {
	for _, cm := range c.t.Group(g) {
		if !isDirective(c.t.Text(cm)) {
			return false
		}
	}
	return true
}

func hasPrefix(b []byte, p string) bool { return len(b) >= len(p) && string(b[:len(p)]) == p }

func space(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' }

func isExampleOutput(b []byte) bool {
	if len(b) < 2 || b[0] != '/' || b[1] != '/' {
		return false
	}
	r := b[2:]
	for len(r) > 0 && space(r[0]) {
		r = r[1:]
	}
	return hasPrefix(r, "Output:") || hasPrefix(r, "Unordered output:")
}
