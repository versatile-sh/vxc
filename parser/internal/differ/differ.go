// Package differ compares vxc_parser, through the go/ast converter, with go/parser on one file, and classifies the
// outcome: equal trees, both rejecting, go/parser's first error inside a lazy body, or an unexplained difference.
package differ

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"reflect"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/goast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// Class is the outcome of one comparison.
type Class string

// The classes; only Equal, BothReject and BodyReject are explained.
const (
	Equal      Class = "equal"
	BothReject Class = "both-reject"
	BodyReject Class = "body-reject"
	OnlyVxc    Class = "unexplained: only vxc rejects"
	OnlyGo     Class = "unexplained: only go/parser rejects, outside bodies"
	TreeDiff   Class = "unexplained: trees differ"
)

// Explained reports whether the class is an accepted outcome.
func (c Class) Explained() bool { return c == Equal || c == BothReject || c == BodyReject }

// Differ holds a vxc parser; it is not safe for concurrent use.
type Differ struct {
	p syntax.Parser
}

// Compare parses src with both parsers and returns the class and, when unexplained, the first difference.
func (d *Differ) Compare(filename string, src []byte) (Class, string) {
	gset := token.NewFileSet()
	want, gerr := parser.ParseFile(gset, filename, src, parser.ParseComments|parser.SkipObjectResolution)
	f, verr := d.p.Parse(src)
	switch {
	case gerr != nil && verr != nil:
		return BothReject, ""
	case verr != nil:
		return OnlyVxc, verr.Error()
	case gerr != nil:
		if insideBodies(f, gerr) {
			return BodyReject, ""
		}
		return OnlyGo, gerr.Error()
	}
	vset := token.NewFileSet()
	got := goast.Convert(vset, filename, f)
	emptyBodies(want)
	c := cmp{gset: gset, vset: vset}
	c.value(reflect.ValueOf(want), reflect.ValueOf(got), "File")
	if c.diff != "" {
		return TreeDiff, c.diff
	}
	return Equal, ""
}

func insideBodies(f *vx.File, err error) bool {
	var list scanner.ErrorList
	if !errors.As(err, &list) || len(list) == 0 {
		return false
	}
	first := uint32(list[0].Pos.Offset)
	in := false
	f.Each(vx.KindBlockStmt, func(id vx.NodeID) {
		t := f.Tok[id]
		if first > f.TokOff[t] && first <= f.TokOff[f.Match[t]] {
			in = true
		}
	})
	return in
}

func emptyBodies(f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if n.Body != nil {
				n.Body.List = nil
			}
		case *ast.FuncLit:
			n.Body.List = nil
		}
		return true
	})
}

type cmp struct {
	gset, vset *token.FileSet
	diff       string
}

var posType = reflect.TypeFor[token.Pos]()

func (c *cmp) fail(path, format string, args ...any) {
	if c.diff == "" {
		c.diff = path + ": " + fmt.Sprintf(format, args...)
	}
}

func (c *cmp) value(a, b reflect.Value, path string) {
	if c.diff != "" {
		return
	}
	if a.Type() == posType {
		pa, pb := token.Pos(a.Int()), token.Pos(b.Int())
		if pa.IsValid() != pb.IsValid() {
			c.fail(path, "go/parser %v, vxc %v", pa, pb)
			return
		}
		if !pa.IsValid() {
			return
		}
		qa, qb := c.gset.PositionFor(pa, true), c.vset.PositionFor(pb, true)
		ra, rb := c.gset.PositionFor(pa, false), c.vset.PositionFor(pb, false)
		if qa != qb || ra != rb {
			c.fail(path, "go/parser %v (%v), vxc %v (%v)", qa, ra, qb, rb)
		}
		return
	}
	switch a.Kind() {
	case reflect.Interface, reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			if a.IsNil() != b.IsNil() {
				c.fail(path, "go/parser nil=%t, vxc nil=%t", a.IsNil(), b.IsNil())
			}
			return
		}
		if a.Kind() == reflect.Interface && a.Elem().Type() != b.Elem().Type() {
			c.fail(path, "go/parser %v, vxc %v", a.Elem().Type(), b.Elem().Type())
			return
		}
		c.value(a.Elem(), b.Elem(), path)
	case reflect.Struct:
		for i := range a.NumField() {
			name := a.Type().Field(i).Name
			if name == "Scope" || name == "Unresolved" || name == "Obj" {
				continue
			}
			c.value(a.Field(i), b.Field(i), path+"."+name)
		}
	case reflect.Slice:
		if a.IsNil() != b.IsNil() || a.Len() != b.Len() {
			c.fail(path, "go/parser len %d nil=%t, vxc len %d nil=%t", a.Len(), a.IsNil(), b.Len(), b.IsNil())
			return
		}
		for i := range a.Len() {
			c.value(a.Index(i), b.Index(i), fmt.Sprintf("%s[%d]", path, i))
		}
	default:
		if !reflect.DeepEqual(a.Interface(), b.Interface()) {
			c.fail(path, "go/parser %v, vxc %v", a.Interface(), b.Interface())
		}
	}
}
