// Package nolint reads //nolint directives with the semantics of golangci-lint and filters findings by them.
package nolint

import (
	"bytes"
	"go/ast"
	"go/token"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/port"
)

// Unused is the rule id of a directive that suppresses nothing.
const Unused = "nolint-unused"

var aliases = map[string][]string{"gochecknoinits": {"no-init"}, "forbidigo": {"forbid-call"}, "depguard": {"deny-import", "import-policy"}, "lll": {"max-line-length"}, "nonamedreturns": {"named-result"}, "dogsled": {"blank-assign"}, "goheader": {"file-header"}, "grouper": {"decl-groups"}}

var groups = map[string][]string{"govet": {"copylocks", "errorsas", "lostcancel", "nilness", "printf", "unusedresult"}}

var directive = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^nolint( |:|$)`) })

func read(comment string) (list string, bare, ok bool) {
	text := strings.TrimLeft(comment, "/ ")
	if !directive().MatchString(text) {
		return "", false, false
	}
	list, named := strings.CutPrefix(text, "nolint:")
	if !named {
		return "", true, true
	}
	list, _, _ = strings.Cut(list, "//")
	return list, false, true
}

type entry struct {
	pos   token.Position
	all   bool
	names []string
	used  map[string]bool
}

type span struct {
	from, to int
	entry    *entry
}

// Index holds the directives of one file and the line ranges they cover; build it with Parse, use it from one goroutine.
type Index struct {
	entries []*entry
	spans   []span
}

// Parse reads every //nolint directive of f. Each covers its comment block and, as in golangci-lint, the longest node
// that starts on the next line at the column of the block; the package tests list the placement cases.
func Parse(fset *token.FileSet, f *ast.File) *Index {
	x := &Index{}
	var found []*ast.Comment
	blocks := map[*ast.Comment]block{}
	leaders := map[*ast.Comment]bool{}
	for _, cg := range f.Comments {
		first := true
		for _, c := range cg.List {
			if _, _, ok := read(c.Text); ok {
				from := fset.PositionFor(cg.Pos(), false)
				found = append(found, c)
				blocks[c] = block{from.Line, fset.PositionFor(cg.End(), false).Line, from.Column}
				leaders[c], first = first, false
			}
		}
	}
	if len(found) == 0 {
		return x
	}
	want := make([]start, 0, len(found))
	for _, c := range found {
		want = append(want, blocks[c].next())
	}
	last := ends(fset, f, want)
	for _, c := range found {
		list, bare, _ := read(c.Text)
		e := newEntry(fset.PositionFor(c.Pos(), false), list, bare)
		x.entries = append(x.entries, e)
		b := blocks[c]
		to := b.to
		if leaders[c] {
			to = max(to, last[b.next()])
		}
		x.spans = append(x.spans, span{b.from, to, e})
	}
	return x
}

type block struct{ from, to, col int }

func (b block) next() start { return start{b.to + 1, b.col} }

type start struct{ line, col int }

func newEntry(pos token.Position, list string, bare bool) *entry {
	e := &entry{pos: pos, used: map[string]bool{}, all: bare}
	for name := range strings.SplitSeq(list, ",") {
		if name = strings.ToLower(strings.TrimSpace(name)); name == "all" {
			e.all, e.names = true, nil
			break
		} else if name != "" {
			e.names = append(e.names, resolve(name)...)
		}
	}
	return e
}

func resolve(name string) []string {
	if ids, ok := aliases[name]; ok {
		return ids
	}
	return []string{name}
}

func ends(fset *token.FileSet, f *ast.File, want []start) map[start]int {
	tf := fset.File(f.Package)
	if tf == nil {
		return endsAll(fset, f, want)
	}
	at := make(map[token.Pos]start, len(want))
	lo, hi := token.Pos(math.MaxInt), token.NoPos
	for _, s := range want {
		if s.line < 1 || s.line > tf.LineCount() {
			continue
		}
		pos := tf.LineStart(s.line) + token.Pos(s.col-1)
		if s.line < tf.LineCount() && pos >= tf.LineStart(s.line+1) {
			continue
		}
		at[pos] = s
		lo, hi = min(lo, pos), max(hi, pos)
	}
	last := make(map[start]int, len(at))
	if len(at) == 0 {
		return last
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case nil:
			return false
		case *ast.File, *ast.Comment, *ast.CommentGroup:
		default:
			if from, to := bounds(n); from.IsValid() && to.IsValid() && (to < lo || from > hi) {
				return false
			}
		}
		if s, ok := at[n.Pos()]; ok {
			last[s] = max(last[s], fset.PositionFor(n.End(), false).Line)
		}
		return true
	})
	return last
}

func bounds(n ast.Node) (from, to token.Pos) {
	from, to = n.Pos(), n.End()
	widen := func(g *ast.CommentGroup) {
		if g != nil {
			from, to = min(from, g.Pos()), max(to, g.End())
		}
	}
	switch n := n.(type) {
	case *ast.DeclStmt:
		f, t := bounds(n.Decl)
		from, to = min(from, f), max(to, t)
	case *ast.GenDecl:
		widen(n.Doc)
		for _, s := range n.Specs {
			f, t := bounds(s)
			from, to = min(from, f), max(to, t)
		}
	case *ast.CaseClause:
		from, to = lastOf(from, to, n.Body)
	case *ast.CommClause:
		from, to = lastOf(from, to, n.Body)
	case *ast.LabeledStmt:
		f, t := bounds(n.Stmt)
		from, to = min(from, f), max(to, t)
	case *ast.FuncDecl:
		widen(n.Doc)
	case *ast.ValueSpec:
		widen(n.Doc)
		widen(n.Comment)
	case *ast.TypeSpec:
		widen(n.Doc)
		widen(n.Comment)
	case *ast.ImportSpec:
		widen(n.Doc)
		widen(n.Comment)
	case *ast.Field:
		widen(n.Doc)
		widen(n.Comment)
	}
	return from, to
}

func lastOf(from, to token.Pos, body []ast.Stmt) (token.Pos, token.Pos) {
	if len(body) == 0 {
		return from, to
	}
	f, t := bounds(body[len(body)-1])
	return min(from, f), max(to, t)
}

func endsAll(fset *token.FileSet, f *ast.File, want []start) map[start]int {
	last := make(map[start]int, len(want))
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		pos := fset.PositionFor(n.Pos(), false)
		if s := (start{pos.Line, pos.Column}); slices.Contains(want, s) {
			last[s] = max(last[s], fset.PositionFor(n.End(), false).Line)
		}
		return true
	})
	return last
}

// Suppress drops the findings a directive covers and records which directives matched; findings must be of this file.
func (x *Index) Suppress(found []port.Finding) []port.Finding {
	if len(x.spans) == 0 {
		return found
	}
	kept := found[:0:0]
	for _, f := range found {
		if !x.covers(f) {
			kept = append(kept, f)
		}
	}
	return kept
}

func (x *Index) covers(f port.Finding) bool {
	hit := false
	for _, s := range x.spans {
		if f.Pos.Line < s.from || f.Pos.Line > s.to {
			continue
		}
		if s.entry.all {
			s.entry.used[""] = true
			hit = true
		}
		for _, n := range s.entry.names {
			if n == f.Rule || slices.Contains(groups[n], f.Rule) || n == "staticcheck" && strings.HasPrefix(f.Rule, "SA") {
				s.entry.used[n] = true
				hit = true
			}
		}
	}
	return hit
}

// Unused returns a finding for every named directive of an active rule that suppressed nothing in Suppress. A bare or
// "all" directive is never reported, because vxlint cannot see what other linters it silences.
func (x *Index) Unused(active func(rule string) bool) []port.Finding {
	var out []port.Finding
	for _, e := range x.entries {
		done := map[string]bool{}
		for _, n := range e.names {
			if active(n) && !e.used[n] && !done[n] {
				done[n] = true
				out = append(out, port.Finding{Pos: e.pos, Rule: Unused, Message: "//nolint directive for " + n + " suppresses nothing"})
			}
		}
	}
	return out
}

var mark, slashes = []byte("nolint"), []byte("//")

// Relevant reports whether src may hold a directive that Parse reads and that names a rule running(name) accepts, or
// all rules; when it reports false, Suppress and Unused change nothing. A file with a carriage return is always relevant.
func Relevant(src []byte, running func(rule string) bool) bool {
	if bytes.IndexByte(src, '\r') >= 0 {
		return bytes.Contains(src, mark)
	}
	for at := 0; ; at++ {
		i := bytes.Index(src[at:], slashes)
		if i < 0 {
			return false
		}
		at += i
		start := at + len(slashes)
		for start < len(src) && (src[start] == ' ' || src[start] == '/') {
			start++
		}
		if !bytes.HasPrefix(src[start:], mark) {
			continue
		}
		end := bytes.IndexByte(src[start:], '\n')
		if end < 0 {
			end = len(src) - start
		}
		list, bare, ok := read(string(src[at : start+end]))
		if !ok {
			continue
		}
		e := newEntry(token.Position{}, list, bare)
		if e.all || slices.ContainsFunc(e.names, running) {
			return true
		}
	}
}
