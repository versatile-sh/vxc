// Package nolint reads //nolint directives with the semantics of golangci-lint and filters findings by them.
package nolint

import (
	"go/ast"
	"go/token"
	"math"
	"regexp"
	"strings"

	"github.com/versatile-sh/go-versatile/port"
)

// Unused is the rule id of a directive that suppresses nothing.
const Unused = "nolint-unused"

var aliases = map[string]string{"gochecknoinits": "no-init", "forbidigo": "forbid-call", "depguard": "deny-import"}

var directive = regexp.MustCompile(`^//\s*nolint(?::\s*([\w-]+(?:\s*,\s*[\w-]+)*))?\b`)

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

// Parse reads every //nolint directive of f. A directive covers its own line; one that starts a line covers the
// declaration, statement or field that starts on the line after its comment group; one that ends a declaration's first
// line covers that whole declaration; one before the package clause covers the file.
func Parse(fset *token.FileSet, f *ast.File) *Index {
	x := &Index{}
	var found []*ast.Comment
	groupEnd := map[*ast.Comment]int{}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if directive.MatchString(c.Text) {
				found = append(found, c)
				groupEnd[c] = fset.Position(cg.End()).Line
			}
		}
	}
	if len(found) == 0 {
		return x
	}
	code, starts := layout(fset, f)
	for _, c := range found {
		e := newEntry(fset.Position(c.Pos()), directive.FindStringSubmatch(c.Text)[1])
		x.entries = append(x.entries, e)
		line := e.pos.Line
		switch {
		case c.Pos() < f.Package:
			x.spans = append(x.spans, span{1, math.MaxInt, e})
		case code[line] != token.NoPos && code[line] < c.Pos():
			x.spans = append(x.spans, span{line, line, e})
			for _, n := range starts[line] {
				if isDecl(n) {
					x.spans = append(x.spans, span{line, fset.Position(n.End()).Line, e})
				}
			}
		default:
			x.spans = append(x.spans, span{line, groupEnd[c], e})
			for _, n := range starts[groupEnd[c]+1] {
				x.spans = append(x.spans, span{line, fset.Position(n.End()).Line, e})
			}
		}
	}
	return x
}

func newEntry(pos token.Position, list string) *entry {
	e := &entry{pos: pos, used: map[string]bool{}}
	if list == "" {
		e.all = true
	}
	for name := range strings.SplitSeq(list, ",") {
		if name = strings.TrimSpace(name); name == "all" {
			e.all = true
		} else if name != "" {
			e.names = append(e.names, resolve(name))
		}
	}
	return e
}

func resolve(name string) string {
	if id, ok := aliases[name]; ok {
		return id
	}
	return name
}

func isDecl(n ast.Node) bool {
	switch n.(type) {
	case ast.Decl, *ast.TypeSpec, *ast.ValueSpec:
		return true
	}
	return false
}

func layout(fset *token.FileSet, f *ast.File) (code map[int]token.Pos, starts map[int][]ast.Node) {
	code, starts = map[int]token.Pos{}, map[int][]ast.Node{}
	mark := func(pos token.Pos) {
		line := fset.Position(pos).Line
		if p, ok := code[line]; !ok || pos < p {
			code[line] = pos
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case nil, *ast.File, *ast.Comment, *ast.CommentGroup:
			return true
		case ast.Decl, ast.Spec, ast.Stmt, *ast.Field:
			line := fset.Position(n.Pos()).Line
			starts[line] = append(starts[line], n)
		}
		mark(n.Pos())
		mark(n.End() - 1)
		return true
	})
	return code, starts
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
			if n == f.Rule {
				s.entry.used[n] = true
				hit = true
			}
		}
	}
	return hit
}

// Unused returns a finding for every named directive of an active rule that suppressed nothing in Suppress. A bare or
// "all" directive is never reported, because gvlint cannot see what other linters it silences.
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
