package format

import (
	"bytes"
	"cmp"
	"context"
	"slices"
	"strconv"

	"github.com/versatile-sh/vxc/fmt/internal/goimports"
	"github.com/versatile-sh/vxc/fmt/internal/printer"
	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/semantic"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// Checker is GofmtClean with its own parser, printer and buffer, kept warm across files; one goroutine uses it at a time.
// SplitLongLines mirrors gofumpt's GOFUMPT_SPLIT_LONG_LINES: when set, the gofumpt proof answers unknown.
type Checker struct {
	SplitLongLines bool
	parser         syntax.Parser
	printer        printer.Printer
	fumpt          fumptCheck
	read           []byte
	scopes         semantic.Resolver
	info           semantic.Info
	memo           cleanMemo
}

type cleanMemo struct {
	data     *byte
	n        int
	simplify bool
	clean    bool
}

// GofmtClean reports whether gofmt (with -s when simplify is set) leaves src as it is, proved with vxc_parser and
// vxc_printer and no go/ast tree; false means unknown, not unformatted.
func GofmtClean(src []byte, simplify bool) bool { return (*Checker)(nil).Clean(src, simplify) }

// Clean is GofmtClean on the checker's buffers; a nil checker uses a fresh one.
func (c *Checker) Clean(src []byte, simplify bool) bool {
	if c == nil {
		c = new(Checker)
	}
	defer c.release(src)
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil {
		return false
	}
	return c.cleanFile(f, src, simplify)
}

// Format prints src as gofmt (with -s when asked) would, natively, when the node store proves it exact.
// ok is false when the file needs gofmt's own printer; a nil checker uses a fresh one.
func (c *Checker) Format(src []byte, simplify bool) (out []byte, ok bool) {
	if c == nil {
		c = new(Checker)
	}
	defer c.release(src)
	return c.format(src, simplify, 1)
}

func (c *Checker) format(src []byte, simplify bool, rewrites int) ([]byte, bool) {
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil || !importsSorted(f) {
		return nil, false
	}
	if simplify && simplifiable(f) {
		spans, ok := simplifyEdits(f)
		if !ok || rewrites == 0 {
			return nil, false
		}
		next, ok := applySpans(src, spans)
		if !ok {
			return nil, false
		}
		return c.format(next, simplify, rewrites-1)
	}
	var buf bytes.Buffer
	if ok, _ := c.printer.Print(&buf, f); !ok {
		return nil, false
	}
	return buf.Bytes(), true
}

// ImportsClean reports whether goimports (with gofmt -s when simplify is set) leaves src as it is, proved on the node
// store alone; false means unknown, not unformatted, and includes every file that needs its siblings or the module graph.
func (c *Checker) ImportsClean(src []byte, simplify bool, localPrefix string, formatOnly bool) bool {
	if c == nil {
		c = new(Checker)
	}
	clean, _ := c.importsClean(src, simplify, func(f *vx.File) (bool, bool) { return c.ownImports(f, localPrefix, formatOnly), true })
	return clean
}

func (c *Checker) storeImports(ctx context.Context, f *vx.File, filename string, source goimports.Source, localPrefix string, formatOnly bool) (clean, local bool) {
	if formatOnly || source == nil {
		return c.ownImports(f, localPrefix, formatOnly), true
	}
	c.scopes.Resolve(f, &c.info)
	ok, known, local := goimports.StoreCleanAmong(ctx, f, &c.info, localPrefix, filename, source)
	return ok && known, local
}

func (c *Checker) ownImports(f *vx.File, localPrefix string, formatOnly bool) bool {
	if !formatOnly {
		c.scopes.Resolve(f, &c.info)
	}
	ok, known := goimports.StoreClean(f, &c.info, localPrefix, formatOnly)
	return ok && known
}

func (c *Checker) importsClean(src []byte, simplify bool, imports func(*vx.File) (bool, bool)) (clean, local bool) {
	if c == nil {
		c = new(Checker)
	}
	defer c.release(src)
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil || !c.cleanFile(f, src, simplify) {
		return false, true
	}
	return imports(f)
}

func (c *Checker) cleanFile(f *vx.File, src []byte, simplify bool) bool {
	clean := importsSorted(f) && (!simplify || !simplifiable(f)) && c.printsAs(f, src)
	if len(src) > 0 {
		c.memo = cleanMemo{data: &src[0], n: len(src), simplify: simplify, clean: clean}
	}
	return clean
}

func (c *Checker) printsAs(f *vx.File, src []byte) bool {
	return c.printer.Matches(f, src)
}

const keptSourceBytes = 128 << 10

func (c *Checker) release(src []byte) {
	if len(src) > keptSourceBytes {
		*c = Checker{SplitLongLines: c.SplitLongLines, read: c.read, memo: c.memo}
	}
}

func lineOf(f *vx.File, off uint32) int {
	lo, hi := 0, len(f.Lines)
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if f.Lines[mid] <= off {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

func importsSorted(f *vx.File) bool {
	for _, d := range f.Root(1).Decls() {
		if f.Kind[d] != vx.KindGenDecl || f.TokKind[f.Tok[d]].Token().String() != "import" {
			return true
		}
		g := f.GenDecl(d)
		if g.Lparen() == vx.NoTok {
			continue
		}
		specs := g.Specs()
		if len(specs) == 0 {
			continue
		}
		for j, s := range specs {
			if !specSane(f, s) {
				return false
			}
			if j == 0 || lineOf(f, specStart(f, s)) > 1+lineOf(f, specStart(f, specs[j-1])) {
				continue
			}
			pp, pn := importKey(f, specs[j-1])
			np, nn := importKey(f, s)
			if pp > np || pp == np && pn >= nn {
				return false
			}
		}
		if lineOf(f, f.TokOff[g.Rparen()]) > lineOf(f, specStart(f, specs[len(specs)-1]))+1 {
			return false
		}
	}
	return true
}

func specStart(f *vx.File, s vx.NodeID) uint32 {
	is := f.ImportSpec(s)
	if is.Name() != 0 {
		return f.IdentOffset(is.Name())
	}
	return f.TokOff[f.Tok[is.Path()]]
}

func specSane(f *vx.File, s vx.NodeID) bool {
	is := f.ImportSpec(s)
	path := is.Path()
	if f.Kind[path] != vx.KindBasicLit {
		return false
	}
	start, end := specStart(f, s), f.TokEnd[f.Tok[path]]
	if lineOf(f, start) != lineOf(f, end) {
		return false
	}
	i, _ := slices.BinarySearchFunc(f.Comments, start, func(t uint32, off uint32) int { return cmp.Compare(f.TokOff[t], off+1) })
	return i == len(f.Comments) || f.TokOff[f.Comments[i]] >= end
}

func importKey(f *vx.File, s vx.NodeID) (path, name string) {
	is := f.ImportSpec(s)
	path, err := strconv.Unquote(string(f.TokText(f.Tok[is.Path()])))
	if err != nil {
		path = ""
	}
	if is.Name() != 0 {
		name = string(f.Name(f.Ident(is.Name()).NameID()))
	}
	return path, name
}

var simplifyRules = []struct {
	kind vx.Kind
	hit  func(f *vx.File, id vx.NodeID) bool
}{
	{vx.KindGenDecl, func(f *vx.File, id vx.NodeID) bool { return len(f.GenDecl(id).Specs()) == 0 }},
	{vx.KindCompositeLit, elidable},
	{vx.KindSliceExpr, lenSlice},
	{vx.KindRangeStmt, blankRange},
}

func simplifiable(f *vx.File) bool {
	hit := false
	for _, r := range simplifyRules {
		if f.Seen[r.kind>>6]&(1<<(r.kind&63)) == 0 {
			continue
		}
		f.Each(r.kind, func(id vx.NodeID) { hit = hit || r.hit(f, id) })
		if hit {
			return true
		}
	}
	return false
}

func blankRange(f *vx.File, id vx.NodeID) bool {
	r := f.RangeStmt(id)
	return isBlankIdent(f, r.Value()) || r.Value() == 0 && isBlankIdent(f, r.Key())
}

func isBlankIdent(f *vx.File, id vx.NodeID) bool {
	return id != 0 && f.Kind[id] == vx.KindIdent && f.Ident(id).NameID() == vx.Blank
}

func elidable(f *vx.File, id vx.NodeID) bool {
	var key, elt vx.NodeID
	switch t := f.CompositeLit(id).Type(); f.Kind[t] {
	case vx.KindArrayType:
		elt = f.ArrayType(t).Elt()
	case vx.KindMapType:
		key, elt = f.MapType(t).Key(), f.MapType(t).Value()
	default:
		return false
	}
	for _, x := range f.CompositeLit(id).Elts() {
		if f.Kind[x] == vx.KindKeyValueExpr {
			if key != 0 && literalOf(f, key, f.KeyValueExpr(x).Key()) {
				return true
			}
			x = f.KeyValueExpr(x).Value()
		}
		if literalOf(f, elt, x) {
			return true
		}
	}
	return false
}

func literalOf(f *vx.File, typ, x vx.NodeID) bool {
	if f.Kind[x] == vx.KindCompositeLit {
		if t := f.CompositeLit(x).Type(); t != 0 && printer.SameTokens(f, typ, t) {
			return true
		}
	}
	if f.Kind[typ] == vx.KindStarExpr && f.Kind[x] == vx.KindUnaryExpr && f.TokKind[f.Tok[x]].Token().String() == "&" {
		inner := f.UnaryExpr(x).X()
		if f.Kind[inner] == vx.KindCompositeLit {
			if t := f.CompositeLit(inner).Type(); t != 0 && printer.SameTokens(f, f.StarExpr(typ).X(), t) {
				return true
			}
		}
	}
	return false
}

func lenSlice(f *vx.File, id vx.NodeID) bool {
	s := f.SliceExpr(id)
	if s.Max() != 0 || f.Kind[s.X()] != vx.KindIdent || f.Kind[s.High()] != vx.KindCallExpr {
		return false
	}
	call := f.CallExpr(s.High())
	args := call.Args()
	if len(args) != 1 || call.Ellipsis() != vx.NoTok || f.Kind[call.Fun()] != vx.KindIdent || f.Kind[args[0]] != vx.KindIdent {
		return false
	}
	return string(f.Name(f.Ident(call.Fun()).NameID())) == "len" && f.Ident(args[0]).NameID() == f.Ident(s.X()).NameID()
}

func (c *Checker) rememberClean(src []byte) {
	if len(src) > 0 {
		c.memo = cleanMemo{data: &src[0], n: len(src), clean: true}
	}
}

func (c *Checker) cleanOf(src []byte, simplify bool) bool {
	if m := c.memoFor(src, simplify); m != nil {
		return *m
	}
	return c.Clean(src, simplify)
}

func (c *Checker) memoFor(src []byte, simplify bool) *bool {
	if c == nil || len(src) == 0 || c.memo.data != &src[0] || c.memo.n != len(src) || c.memo.simplify != simplify {
		return nil
	}
	return &c.memo.clean
}
