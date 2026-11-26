// Package differ compares vxc_parser, through the go/ast converter, with go/parser on one file, and classifies the
// outcome: equal trees and errors, both rejecting, go/parser's first error inside a lazy body, or a difference.
package differ

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"reflect"
	"sort"
	"strings"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/goast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// Class is the outcome of one comparison.
type Class string

// The classes; Equal, Rejected, BothReject and BodyReject are explained.
const (
	Equal       Class = "equal"
	Rejected    Class = "equal, with equal errors"
	BothReject  Class = "both reject"
	BodyReject  Class = "go/parser's first error is inside a lazy body"
	TreeDiff    Class = "unexplained: trees differ"
	ErrorDiff   Class = "unexplained: errors differ"
	OnlyVxc     Class = "unexplained: only vxc rejects"
	OnlyGo      Class = "unexplained: only go/parser rejects, outside bodies"
	Gated       Class = "equal version errors"
	VersionDiff Class = "unexplained: version errors differ"
	ResolveDiff Class = "unexplained: resolution differs"
)

// Explained reports whether the class is an accepted outcome.
func (c Class) Explained() bool {
	return c == Equal || c == Rejected || c == BothReject || c == BodyReject || c == Gated || c == Recognized || c == Declined || c == Unrecognized
}

// Differ holds a vxc parser; it is not safe for concurrent use.
type Differ struct {
	p syntax.Parser
}

func goParse(filename string, src []byte) (*token.FileSet, *ast.File, scanner.ErrorList) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, parser.ParseComments|parser.SkipObjectResolution)
	var list scanner.ErrorList
	if err != nil && !errors.As(err, &list) {
		list = scanner.ErrorList{{Msg: err.Error()}}
	}
	return fset, f, list
}

// Compare parses src with every body, compares the whole trees, broken files included, and the error lists.
func (d *Differ) Compare(filename string, src []byte) (Class, string) {
	gset, want, gerrs := goParse(filename, src)
	d.p.Bodies = syntax.All
	f, verr := d.p.Parse(src)
	if f == nil {
		return OnlyVxc, verr.Error()
	}
	var verrs syntax.ParseErrors
	errors.As(verr, &verrs)
	if diff := diffErrors(gerrs, verrs); diff != "" {
		return ErrorDiff, diff
	}
	vset := token.NewFileSet()
	got := goast.Convert(vset, filename, f)
	c := cmp{gset: gset, vset: vset}
	c.value(reflect.ValueOf(want), reflect.ValueOf(got), "File")
	if c.diff != "" {
		return TreeDiff, c.diff
	}
	if len(gerrs) > 0 {
		return Rejected, ""
	}
	return Equal, ""
}

func diffErrors(g scanner.ErrorList, v syntax.ParseErrors) string {
	type e struct {
		off int
		msg string
	}
	var a, b []e
	for _, x := range g {
		a = append(a, e{x.Pos.Offset, x.Msg})
	}
	for _, x := range v {
		b = append(b, e{x.Offset, x.Msg})
	}
	less := func(s []e) func(i, j int) bool {
		return func(i, j int) bool { return s[i].off < s[j].off || s[i].off == s[j].off && s[i].msg < s[j].msg }
	}
	sort.Slice(a, less(a))
	sort.Slice(b, less(b))
	if reflect.DeepEqual(a, b) {
		return ""
	}
	return fmt.Sprintf("go/parser %v, vxc %v", a, b)
}

// CompareLazy parses src with lazy bodies and compares the trees with go/parser's, bodies emptied on its side.
func (d *Differ) CompareLazy(filename string, src []byte) (Class, string) {
	gset, want, gerrs := goParse(filename, src)
	d.p.Bodies = syntax.Lazy
	f, verr := d.p.Parse(src)
	if f == nil {
		return OnlyVxc, verr.Error()
	}
	var verrs syntax.ParseErrors
	errors.As(verr, &verrs)
	switch {
	case len(gerrs) > 0 && len(verrs) > 0:
		return BothReject, ""
	case len(verrs) > 0:
		return OnlyVxc, verr.Error()
	case len(gerrs) > 0:
		if insideBodies(f, gerrs) {
			return BodyReject, ""
		}
		return OnlyGo, gerrs.Error()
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

func insideBodies(f *vx.File, list scanner.ErrorList) bool {
	first := uint32(list[0].Pos.Offset)
	in := false
	f.Each(vx.KindBlockStmt, func(id vx.NodeID) {
		b := f.BlockStmt(id)
		if b.Lazy()&1 != 0 && first > f.TokOff[b.Tok()] && first <= f.TokOff[b.Rbrace()] {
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

type step struct {
	field string
	index int
}

type cmp struct {
	gset, vset *token.FileSet
	diff       string
	root       string
	path       []step
}

var posType = reflect.TypeFor[token.Pos]()

func (c *cmp) fail(format string, args ...any) {
	if c.diff != "" {
		return
	}
	var b strings.Builder
	b.WriteString(c.root)
	for _, s := range c.path {
		if s.field != "" {
			b.WriteString("." + s.field)
		} else {
			fmt.Fprintf(&b, "[%d]", s.index)
		}
	}
	c.diff = b.String() + ": " + fmt.Sprintf(format, args...)
}

func (c *cmp) value(a, b reflect.Value, root string) {
	c.root, c.path = root, c.path[:0]
	c.walk(a, b)
}

func (c *cmp) walk(a, b reflect.Value) {
	if c.diff != "" {
		return
	}
	if a.Type() == posType {
		pa, pb := token.Pos(a.Int()), token.Pos(b.Int())
		if pa.IsValid() != pb.IsValid() {
			c.fail("go/parser %v, vxc %v", pa, pb)
			return
		}
		if !pa.IsValid() {
			return
		}
		qa, qb := c.gset.PositionFor(pa, true), c.vset.PositionFor(pb, true)
		ra, rb := c.gset.PositionFor(pa, false), c.vset.PositionFor(pb, false)
		if qa != qb || ra != rb {
			c.fail("go/parser %v (%v), vxc %v (%v)", qa, ra, qb, rb)
		}
		return
	}
	switch a.Kind() {
	case reflect.Interface, reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			if a.IsNil() != b.IsNil() {
				c.fail("go/parser nil=%t, vxc nil=%t", a.IsNil(), b.IsNil())
			}
			return
		}
		if a.Kind() == reflect.Interface && a.Elem().Type() != b.Elem().Type() {
			c.fail("go/parser %v, vxc %v", a.Elem().Type(), b.Elem().Type())
			return
		}
		c.walk(a.Elem(), b.Elem())
	case reflect.Struct:
		for i := range a.NumField() {
			name := a.Type().Field(i).Name
			if name == "Scope" || name == "Unresolved" || name == "Obj" {
				continue
			}
			c.path = append(c.path, step{field: name})
			c.walk(a.Field(i), b.Field(i))
			c.path = c.path[:len(c.path)-1]
		}
	case reflect.Slice:
		if a.IsNil() != b.IsNil() || a.Len() != b.Len() {
			c.fail("go/parser len %d nil=%t, vxc len %d nil=%t", a.Len(), a.IsNil(), b.Len(), b.IsNil())
			return
		}
		for i := range a.Len() {
			c.path = append(c.path, step{index: i})
			c.walk(a.Index(i), b.Index(i))
			c.path = c.path[:len(c.path)-1]
		}
	default:
		if !reflect.DeepEqual(a.Interface(), b.Interface()) {
			c.fail("go/parser %v, vxc %v", a.Interface(), b.Interface())
		}
	}
}

// CompareOnDemand parses src with lazy bodies, then parses every body with ParseBody, and compares the result with
// go/parser's full tree; files go/parser rejects are skipped as BothReject.
func (d *Differ) CompareOnDemand(filename string, src []byte) (Class, string) {
	gset, want, gerrs := goParse(filename, src)
	if len(gerrs) > 0 {
		return BothReject, ""
	}
	d.p.Bodies = syntax.Lazy
	f, err := d.p.Parse(src)
	if err != nil {
		return OnlyVxc, err.Error()
	}
	for {
		var lazy []vx.NodeID
		f.Each(vx.KindBlockStmt, func(id vx.NodeID) {
			if f.BlockStmt(id).Lazy()&1 != 0 {
				lazy = append(lazy, id)
			}
		})
		if len(lazy) == 0 {
			break
		}
		for _, id := range lazy {
			if err := d.p.ParseBody(id); err != nil {
				return OnlyVxc, err.Error()
			}
		}
	}
	vset := token.NewFileSet()
	got := goast.Convert(vset, filename, f)
	c := cmp{gset: gset, vset: vset}
	c.value(reflect.ValueOf(want), reflect.ValueOf(got), "File")
	if c.diff != "" {
		return TreeDiff, c.diff
	}
	return Equal, ""
}

// Recognized and Unrecognized are the outcomes of CompareRecognize that need no explanation beyond their name.
const (
	Recognized   Class = "recognizer accepts what go/parser accepts"
	Unrecognized Class = "recognizer declines a file go/parser accepts"
	Declined     Class = "recognizer declines, as go/parser rejects"
	Unsound      Class = "unexplained: recognizer accepts a file go/parser rejects"
	CheckDiff    Class = "unexplained: CheckBodies and go/parser disagree"
)

// CompareRecognize parses src with lazy bodies and holds the body recognizer to go/parser: it must never accept a body
// of a file go/parser rejects, and CheckBodies must reject exactly the files go/parser rejects.
func (d *Differ) CompareRecognize(filename string, src []byte) (Class, string) {
	_, _, gerrs := goParse(filename, src)
	ids, ok := d.lazyBodies(src)
	if !ok {
		return BothReject, ""
	}
	recognized := d.p.Recognize(ids)
	if recognized && len(gerrs) > 0 {
		return Unsound, gerrs.Error()
	}
	if cerr := d.p.CheckBodies(ids); (cerr != nil) != (len(gerrs) > 0) {
		return CheckDiff, fmt.Sprintf("go/parser %v, CheckBodies %v", gerrs, cerr)
	}
	if len(gerrs) > 0 {
		ids, _ = d.lazyBodies(src)
		if first, ok := firstBodyError(&d.p, ids, gerrs[0], bytes.Contains(src, []byte("//line "))); !ok || first.Offset != gerrs[0].Pos.Offset || first.Msg != gerrs[0].Msg {
			return CheckDiff, fmt.Sprintf("first error: go/parser %v, vxc %v", gerrs[0], first)
		}
		return Declined, ""
	}
	if recognized {
		return Recognized, ""
	}
	return Unrecognized, ""
}

func (d *Differ) lazyBodies(src []byte) ([]vx.NodeID, bool) {
	d.p.Bodies = syntax.Lazy
	f, err := d.p.Parse(src)
	var verrs syntax.ParseErrors
	if err != nil && (!errors.As(err, &verrs) || f == nil) {
		return nil, false
	}
	var ids []vx.NodeID
	f.Each(vx.KindBlockStmt, func(id vx.NodeID) {
		if f.BlockStmt(id).Lazy()&1 != 0 {
			ids = append(ids, id)
		}
	})
	for _, e := range verrs {
		if !withinBodies(f, ids, uint32(e.Offset)) {
			return nil, false
		}
	}
	return ids, true
}

func withinBodies(f *vx.File, ids []vx.NodeID, off uint32) bool {
	for _, id := range ids {
		if b := f.BlockStmt(id); off > f.TokOff[b.Tok()] && off <= f.TokOff[b.Rbrace()] {
			return true
		}
	}
	return false
}

func firstBodyError(p *syntax.Parser, ids []vx.NodeID, want *scanner.Error, directives bool) (syntax.Error, bool) {
	var all syntax.ParseErrors
	for _, id := range ids {
		var errs syntax.ParseErrors
		if errors.As(p.ParseBody(id), &errs) {
			all = append(all, errs...)
		}
	}
	if len(all) == 0 {
		return syntax.Error{}, false
	}
	sort.SliceStable(all, func(i, j int) bool {
		return all[i].Offset < all[j].Offset || all[i].Offset == all[j].Offset && all[i].Msg < all[j].Msg
	})
	if directives {
		for _, e := range all {
			if e.Offset == want.Pos.Offset && e.Msg == want.Msg {
				return e, true
			}
		}
	}
	return all[0], true
}
