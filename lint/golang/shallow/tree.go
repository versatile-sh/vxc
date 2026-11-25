package shallow

import (
	"bytes"
	"go/ast"
	"go/token"
	"math"
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/parser/scan"
	"github.com/versatile-sh/vxc/parser/semantic"
	"github.com/versatile-sh/vxc/parser/syntax"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Tree is one file as a rule reads it from vxc_parser's node store: Store holds the declarations and every token, and its
// function bodies once Full; Base is the token.Pos of offset 0, so findings resolve in the run's file set.
type Tree struct {
	port.File
	Store *vx.File
	Base  token.Pos
	Full  bool
	res   *Resolution
}

// Resolution holds one file's identifier resolution, computed once for every rule that asks; reuse it across files.
type Resolution struct {
	r       semantic.Resolver
	info    semantic.Info
	done    bool
	imports []Import
	listed  bool
	paths   map[string]string

	generated int8
	pkg       string
	pkgDone   bool
	unmarked  bool
}

// IgnoreGeneratedMarker makes Generated answer false for every file, as golangci-lint's exclusions.generated: disable.
func (r *Resolution) IgnoreGeneratedMarker() { r.unmarked = true }

// Reset forgets the resolution and the imports of the previous file or of its lazy bodies.
func (r *Resolution) Reset() {
	r.done, r.listed, r.generated, r.pkgDone = false, false, 0, false
}

// NewTree returns the Tree of store s for f, at base, resolving identifiers into res when a rule asks.
func NewTree(f port.File, s *vx.File, base token.Pos, full bool, res *Resolution) Tree {
	return Tree{File: f, Store: s, Base: base, Full: full, res: res}
}

// Resolved returns what each identifier of the store refers to, as go/parser's object resolution.
func (t Tree) Resolved() *semantic.Info {
	if !t.res.done {
		t.res.r.Resolve(t.Store, &t.res.info)
		t.res.done = true
	}
	return &t.res.info
}

// Rule is a port.SyntaxRule that reads the node store once per file, or by node kind when it is a NodeRule. CheckStore
// returns false when it needs the function bodies, so the engine parses them and calls it again with a Full tree.
type Rule interface {
	port.SyntaxRule
	CheckStore(t Tree, report port.Report) bool
}

// PackageRule is a Rule whose package-level check also reads the node store.
type PackageRule interface {
	Rule
	CheckPackageStore(t Tree, report port.Report)
}

// FromAST parses f.Src, bodies included, into a store whose positions are those of f.AST, so a go/ast caller can run a
// store check.
func FromAST(f port.File) Tree {
	var p Parser
	return p.FullTree(f, &Resolution{})
}

// FromHeader parses the package clause of f.Src, which go/parser read into f.AST, into a store with the positions of
// f.AST: the cost of the clause, not of the file.
func FromHeader(f port.File) Tree {
	p := syntax.Parser{Bodies: syntax.All}
	s, _ := p.Parse(f.Src[:f.AST.Name.End()-f.AST.FileStart])
	return Tree{File: f, Store: s, Base: f.AST.FileStart, Full: true, res: &Resolution{}}
}

// Tok returns the position of token t, or token.NoPos for vx.NoTok.
func (t Tree) Tok(tok uint32) token.Pos {
	if tok == vx.NoTok {
		return token.NoPos
	}
	return t.Base + token.Pos(t.Store.TokOff[tok])
}

// Ident returns the name and position of identifier node id.
func (t Tree) Ident(id vx.NodeID) ([]byte, token.Pos) {
	n := t.Store.Ident(id)
	if n.Tok() == vx.NoTok {
		return t.Store.Name(n.NameID()), t.Base + token.Pos(n.Pos()) - 1
	}
	return t.Store.Name(n.NameID()), t.Tok(n.Tok())
}

// Exported reports whether name starts with an upper-case letter, as go/ast's IsExported.
func Exported(name []byte) bool {
	r, _ := utf8.DecodeRune(name)
	return unicode.IsUpper(r)
}

// Text returns the text go/ast gives token t: comments and raw strings lose their carriage returns.
func (t Tree) Text(tok uint32) []byte {
	b := t.Store.TokText(tok)
	if bytes.IndexByte(b, '\r') < 0 {
		return b
	}
	return []byte(t.Store.LitText(tok))
}

// Group returns the comment tokens of comment group g, a Doc or Comment field (0 is none).
func (t Tree) Group(g uint32) []uint32 {
	if g == 0 {
		return nil
	}
	grp := t.Store.Groups[g-1]
	return t.Store.Comments[grp.Start:grp.End]
}

// Package returns the token of the package keyword.
func (t Tree) Package() uint32 { return t.Store.Root(1).Tok() }

// PackageName returns the name of the package clause.
func (t Tree) PackageName() string {
	if t.res.pkgDone {
		return t.res.pkg
	}
	name, _ := t.Ident(t.Store.Root(1).Name())
	t.res.pkg, t.res.pkgDone = string(name), true
	return t.res.pkg
}

var generatedPrefix, generatedSuffix = []byte("// Code generated "), []byte(" DO NOT EDIT.")

// Generated reports whether a comment before the package clause marks the file generated, as go/ast's IsGenerated.
func (t Tree) Generated() bool {
	if t.res.generated == 0 {
		t.res.generated = 2
		if !t.res.unmarked && t.markedGenerated() {
			t.res.generated = 1
		}
	}
	return t.res.generated == 1
}

func (t Tree) markedGenerated() bool {
	pkg := t.Store.TokOff[t.Package()]
	for _, c := range t.Store.Comments {
		if t.Store.TokOff[c] > pkg {
			break
		}
		text := t.Text(c)
		if !bytes.Contains(text, generatedPrefix) {
			continue
		}
		for line := range bytes.SplitSeq(text, []byte("\n")) {
			if rest, ok := bytes.CutPrefix(line, generatedPrefix); ok && bytes.HasSuffix(rest, generatedSuffix) {
				return true
			}
		}
	}
	return false
}

// Import is one import spec: its unquoted path (ok false when the path does not unquote), its explicit name (nil when
// none) and its position.
type Import struct {
	Path string
	OK   bool
	Name []byte
	Pos  token.Pos
}

// Imports returns the file's imports in source order, listed once per file; the slice is valid until the next file.
func (t Tree) Imports() []Import {
	if t.res.listed {
		return t.res.imports
	}
	out := t.res.imports[:0]
	for _, id := range t.Store.Imports {
		spec := t.Store.ImportSpec(id)
		var imp Import
		if path := spec.Path(); t.Store.Kind[path] == vx.KindBasicLit {
			tok := t.Store.Tok[path]
			imp.Path, imp.OK = t.res.unquote(t.Text(tok))
			imp.Pos = t.Tok(tok)
		} else {
			imp.Pos = t.Tok(t.Store.Tok[path])
		}
		if spec.Name() != 0 {
			imp.Name, imp.Pos = t.Ident(spec.Name())
		}
		out = append(out, imp)
	}
	t.res.imports, t.res.listed = out, true
	return out
}

func (r *Resolution) unquote(b []byte) (string, bool) {
	if len(b) >= 2 && (b[0] == '"' || b[0] == '`') && b[len(b)-1] == b[0] && !bytes.ContainsAny(b[1:len(b)-1], "\\\"`\n") {
		inner := b[1 : len(b)-1]
		if s, ok := r.paths[string(inner)]; ok {
			return s, true
		}
		if r.paths == nil {
			r.paths = map[string]string{}
		}
		s := string(inner)
		r.paths[s] = s
		return s, true
	}
	s, err := strconv.Unquote(string(b))
	return s, err == nil
}

// Selects reports whether the tokens hold qualifier.Name, comments allowed around the period, with Name accepted by
// match, or a bare identifier bare accepts; it is a superset of the selectors and identifiers go/ast holds.
func (t Tree) Selects(qualifier func(q []byte) bool, match func(q, name []byte) bool, bare func(name []byte) bool) bool {
	return t.SelectsIn(0, math.MaxUint32, qualifier, match, bare)
}

// SelectsIn is Selects over the tokens from, inclusive, to to, exclusive.
func (t Tree) SelectsIn(from, to uint32, qualifier func(q []byte) bool, match func(q, name []byte) bool, bare func(name []byte) bool) bool {
	kinds := t.Store.TokKind
	for tok := from; tok < to && int(tok) < len(kinds); tok++ {
		switch k := kinds[tok]; {
		case k == scan.Period && qualifier != nil:
			x, sel := t.skip(tok, -1), t.skip(tok, 1)
			if x != vx.NoTok && sel != vx.NoTok && kinds[x] == scan.Ident && kinds[sel] == scan.Ident {
				if q := t.Store.TokText(x); qualifier(q) && match(q, t.Store.TokText(sel)) {
					return true
				}
			}
		case k == scan.Ident && bare != nil:
			if bare(t.Store.TokText(tok)) {
				return true
			}
		}
	}
	return false
}

func (t Tree) skip(tok uint32, step int) uint32 {
	kinds := t.Store.TokKind
	if step < 0 {
		for i := tok; i > 0; i-- {
			if kinds[i-1] != scan.Comment {
				return i - 1
			}
		}
		return vx.NoTok
	}
	for i, k := range kinds[tok+1:] {
		if k != scan.Comment {
			return tok + 1 + uint32(i)
		}
	}
	return vx.NoTok
}

// ASTImports returns the imports of a go/ast tree in the form Tree.Imports gives them.
func ASTImports(f *ast.File) []Import {
	out := make([]Import, 0, len(f.Imports))
	for _, spec := range f.Imports {
		imp := Import{Pos: spec.Pos()}
		imp.Path, imp.OK = unquote([]byte(spec.Path.Value))
		if spec.Name != nil {
			imp.Name = []byte(spec.Name.Name)
		}
		out = append(out, imp)
	}
	return out
}

func unquote(b []byte) (string, bool) {
	s, err := strconv.Unquote(string(b))
	return s, err == nil
}
