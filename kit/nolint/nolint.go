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

var aliases = map[string]string{"gochecknoinits": "no-init", "forbidigo": "forbid-call", "depguard": "deny-import"}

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

// Parse reads every //nolint directive of f; each covers a range of lines, see the package tests for the placement cases.
func Parse(fset *token.FileSet, f *ast.File) *Index {
	x := &Index{}
	var found []*ast.Comment
	groupEnd := map[*ast.Comment]int{}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if _, _, ok := read(c.Text); ok {
				found = append(found, c)
				groupEnd[c] = fset.PositionFor(cg.End(), false).Line
			}
		}
	}
	if len(found) == 0 {
		return x
	}
	targets := make([]int, 0, 2*len(found))
	for _, c := range found {
		targets = append(targets, fset.PositionFor(c.Pos(), false).Line, groupEnd[c]+1)
	}
	code, starts := layout(fset, f, targets)
	for _, c := range found {
		list, bare, _ := read(c.Text)
		e := newEntry(fset.PositionFor(c.Pos(), false), list, bare)
		x.entries = append(x.entries, e)
		line := e.pos.Line
		switch {
		case c.Pos() < f.Package && groupEnd[c]+1 >= fset.PositionFor(f.Package, false).Line:
			x.spans = append(x.spans, span{1, math.MaxInt, e})
		case code[line] != token.NoPos && code[line] < c.Pos():
			x.spans = append(x.spans, span{line, line, e})
		default:
			x.spans = append(x.spans, span{line, groupEnd[c], e})
			for _, n := range starts[groupEnd[c]+1] {
				x.spans = append(x.spans, span{line, fset.PositionFor(n.End(), false).Line, e})
			}
		}
	}
	return x
}

func newEntry(pos token.Position, list string, bare bool) *entry {
	e := &entry{pos: pos, used: map[string]bool{}, all: bare}
	for name := range strings.SplitSeq(list, ",") {
		if name = strings.ToLower(strings.TrimSpace(name)); name == "all" {
			e.all, e.names = true, nil
			break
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

type lineRange struct {
	line     int
	from, to token.Pos
}

func layout(fset *token.FileSet, f *ast.File, targets []int) (code map[int]token.Pos, starts map[int][]ast.Node) {
	tf := fset.File(f.Package)
	if tf == nil {
		return layoutAll(fset, f)
	}
	slices.Sort(targets)
	targets = slices.Compact(targets)
	ranges := make([]lineRange, 0, len(targets))
	for _, line := range targets {
		if line < 1 || line > tf.LineCount() {
			continue
		}
		to := token.Pos(tf.Base() + tf.Size() + 1)
		if line < tf.LineCount() {
			to = tf.LineStart(line + 1)
		}
		ranges = append(ranges, lineRange{line, tf.LineStart(line), to})
	}
	code, starts = map[int]token.Pos{}, map[int][]ast.Node{}
	if len(ranges) == 0 {
		return code, starts
	}
	lo, hi := ranges[0].from, ranges[len(ranges)-1].to
	find := func(pos token.Pos) int {
		i, ok := slices.BinarySearchFunc(ranges, pos, func(r lineRange, p token.Pos) int {
			switch {
			case p < r.from:
				return 1
			case p >= r.to:
				return -1
			}
			return 0
		})
		if !ok {
			return 0
		}
		return ranges[i].line
	}
	mark := func(pos token.Pos) {
		if line := find(pos); line != 0 {
			if p, ok := code[line]; !ok || pos < p {
				code[line] = pos
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case nil, *ast.File, *ast.Comment, *ast.CommentGroup:
			return true
		}
		if n.Pos().IsValid() && n.End().IsValid() && (n.End() < lo || n.Pos() >= hi) {
			return false
		}
		switch n.(type) {
		case ast.Decl, ast.Spec, ast.Stmt, *ast.Field:
			if line := find(n.Pos()); line != 0 {
				starts[line] = append(starts[line], n)
			}
		}
		mark(n.Pos())
		mark(n.End() - 1)
		return true
	})
	return code, starts
}

func layoutAll(fset *token.FileSet, f *ast.File) (code map[int]token.Pos, starts map[int][]ast.Node) {
	code, starts = map[int]token.Pos{}, map[int][]ast.Node{}
	mark := func(pos token.Pos) {
		line := fset.PositionFor(pos, false).Line
		if p, ok := code[line]; !ok || pos < p {
			code[line] = pos
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case nil, *ast.File, *ast.Comment, *ast.CommentGroup:
			return true
		case ast.Decl, ast.Spec, ast.Stmt, *ast.Field:
			line := fset.PositionFor(n.Pos(), false).Line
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
