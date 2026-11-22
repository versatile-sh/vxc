// Package mutate finds the sites where a known violation of one syntax rule can be injected into a Go file, and renders
// the edit with the finding a tool must report. It is pure: it reads source bytes and returns edits, never touching a disk.
package mutate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Rules lists the rule ids that have mutators, in a fixed order.
func Rules() []string {
	return []string{"doc-comment", "clock-seam", "env-root", "layout", "adr-ref"}
}

// Edit replaces Del lines from the 0-based line index At with the lines Ins.
type Edit struct {
	At, Del int
	Ins     []string
}

// Mutation is one injected violation: the edits to File in ascending, non-overlapping order, and the line of the new
// file where a tool must report it.
type Mutation struct {
	File  string
	Kind  string
	Edits []Edit
	Line  int
}

// Ctx is what a mutator needs to know about the corpus: the module path and every package directory relative to the root.
type Ctx struct {
	Module string
	Dirs   []string
}

// Apply returns src with the edits applied.
func (m Mutation) Apply(src []byte) []byte {
	lines := strings.SplitAfter(string(src), "\n")
	var b strings.Builder
	pos := 0
	for _, e := range m.Edits {
		for ; pos < e.At && pos < len(lines); pos++ {
			b.WriteString(lines[pos])
		}
		for _, l := range e.Ins {
			b.WriteString(l)
			b.WriteByte('\n')
		}
		pos = e.At + e.Del
	}
	for ; pos < len(lines); pos++ {
		b.WriteString(lines[pos])
	}
	return []byte(b.String())
}

// Map returns the line of the mutated file that holds the 1-based line of the original, or false when the edits deleted it.
func (m Mutation) Map(line int) (int, bool) {
	idx, delta := line-1, 0
	for _, e := range m.Edits {
		switch {
		case idx < e.At:
			return line + delta, true
		case idx < e.At+e.Del:
			return 0, false
		}
		delta += len(e.Ins) - e.Del
	}
	return line + delta, true
}

func (m *Mutation) expectInserted(edit, mark int) {
	delta := 0
	for _, e := range m.Edits[:edit] {
		delta += len(e.Ins) - e.Del
	}
	m.Line = m.Edits[edit].At + delta + mark + 1
}

type source struct {
	file  string
	lines []string
	fset  *token.FileSet
	ast   *ast.File
	rel   string
	top   string
	test  bool
	main  bool
}

// Find returns every mutation of rule that file (a slash path relative to the corpus root) can take; a file that does
// not parse, a generated file and a test file yield none unless the rule reads them.
func Find(rule string, c Ctx, file string, src []byte) []Mutation {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil || ast.IsGenerated(f) {
		return nil
	}
	rel := path.Dir(file)
	if rel == "." {
		rel = ""
	}
	top, _, _ := strings.Cut(rel, "/")
	s := source{file: file, lines: strings.Split(string(src), "\n"), fset: fset, ast: f, rel: rel, top: top,
		test: strings.HasSuffix(file, "_test.go"), main: f.Name.Name == "main"}
	if strategy, ok := strategies[rule]; ok {
		return strategy(s, c)
	}
	return nil
}

var strategies = map[string]func(source, Ctx) []Mutation{
	"doc-comment": func(s source, _ Ctx) []Mutation {
		return append(s.deleteDoc(), s.bodyComment("doc-comment/inline", "// injected comment")...)
	},
	"adr-ref": func(s source, _ Ctx) []Mutation {
		return s.bodyComment("adr-ref/comment", "// follows "+ADRID)
	},
	"clock-seam": func(s source, _ Ctx) []Mutation {
		return s.inject("time", "_ = time.Now()", "clock-seam/call", true)
	},
	"env-root": func(s source, _ Ctx) []Mutation {
		return s.inject("os", `_ = os.Getenv("GVBENCH_INJECTED")`, "env-root/call", false)
	},
	"layout": func(s source, c Ctx) []Mutation { return s.layout(c) },
}

// ADRID is the design-record id the adr-ref mutator injects, spelled in two parts so this file never carries one.
const ADRID = "ADR" + "-0042"

var directive = regexp.MustCompile(`^//(go:|line |export |extern |[a-z0-9]+:\S)`)

func (s source) line(p token.Pos) int { return s.fset.Position(p).Line }

func exportedFunc(f *ast.FuncDecl) bool {
	if !f.Name.IsExported() {
		return false
	}
	if f.Recv == nil || len(f.Recv.List) == 0 {
		return true
	}
	t := f.Recv.List[0].Type
	if st, ok := t.(*ast.StarExpr); ok {
		t = st.X
	}
	id, ok := t.(*ast.Ident)
	return ok && id.IsExported()
}

func (s source) deleteDoc() []Mutation {
	if s.test {
		return nil
	}
	var out []Mutation
	for _, d := range s.ast.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Doc == nil || !exportedFunc(fn) || hasDirective(fn.Doc) {
			continue
		}
		start, end := s.line(fn.Doc.Pos()), s.line(fn.Doc.End())
		m := Mutation{File: s.file, Kind: "doc-comment/delete-doc", Edits: []Edit{{At: start - 1, Del: end - start + 1}}}
		m.Line, _ = m.Map(s.line(fn.Name.Pos()))
		out = append(out, m)
	}
	return out
}

func hasDirective(cg *ast.CommentGroup) bool {
	for _, c := range cg.List {
		if directive.MatchString(c.Text) {
			return true
		}
	}
	return false
}

func (s source) bodies() []*ast.FuncDecl {
	var out []*ast.FuncDecl
	for _, d := range s.ast.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		if l := s.line(fn.Body.Lbrace); l <= len(s.lines) && strings.HasSuffix(strings.TrimRight(s.lines[l-1], " \t\r"), "{") && s.line(fn.Body.Rbrace) > l {
			out = append(out, fn)
		}
	}
	return out
}

func (s source) bodyComment(kind, text string) []Mutation {
	if s.test {
		return nil
	}
	var out []Mutation
	for _, fn := range s.bodies() {
		m := Mutation{File: s.file, Kind: kind, Edits: []Edit{{At: s.line(fn.Body.Lbrace), Ins: []string{"\t" + text}}}}
		m.expectInserted(0, 0)
		out = append(out, m)
	}
	return out
}

func (s source) importLine(pkg string) (needs, usable bool) {
	for _, im := range s.ast.Imports {
		p, err := strconv.Unquote(im.Path.Value)
		if err != nil {
			return false, false
		}
		if p == "C" {
			return false, false
		}
		if p == pkg {
			return false, im.Name == nil
		}
	}
	for _, d := range s.ast.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			if x.Recv == nil && x.Name.Name == path.Base(pkg) {
				return false, false
			}
		case *ast.GenDecl:
			for _, sp := range x.Specs {
				switch v := sp.(type) {
				case *ast.TypeSpec:
					if v.Name.Name == path.Base(pkg) {
						return false, false
					}
				case *ast.ValueSpec:
					for _, n := range v.Names {
						if n.Name == path.Base(pkg) {
							return false, false
						}
					}
				}
			}
		}
	}
	return true, true
}

func nameClashes(fn *ast.FuncDecl, name string) bool {
	qualifiers := map[*ast.Ident]bool{}
	ast.Inspect(fn, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				qualifiers[id] = true
			}
		}
		return true
	})
	clash := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name && !qualifiers[id] {
			clash = true
		}
		return !clash
	})
	return clash
}

func (s source) eligibleOutsideRoot(clockNames bool) bool {
	if s.test || s.main || s.top == "app" || s.top == "cmd" || strings.HasSuffix(path.Base(s.rel), "test") {
		return false
	}
	if clockNames {
		for _, n := range []string{path.Base(s.rel), s.ast.Name.Name} {
			if strings.HasPrefix(n, "clock") || strings.HasSuffix(n, "clock") {
				return false
			}
		}
	}
	return true
}

func (s source) inject(pkg, stmt, kind string, clockNames bool) []Mutation {
	if !s.eligibleOutsideRoot(clockNames) {
		return nil
	}
	needsImport, usable := s.importLine(pkg)
	if !usable {
		return nil
	}
	var out []Mutation
	for _, fn := range s.bodies() {
		if nameClashes(fn, path.Base(pkg)) {
			continue
		}
		m := Mutation{File: s.file, Kind: kind}
		bodyEdit := 0
		if needsImport {
			m.Edits = append(m.Edits, Edit{At: s.line(s.ast.Name.Pos()), Ins: []string{"import " + strconv.Quote(pkg)}})
			bodyEdit = 1
		}
		m.Edits = append(m.Edits, Edit{At: s.line(fn.Body.Lbrace), Ins: []string{"\t" + stmt}})
		m.expectInserted(bodyEdit, 0)
		out = append(out, m)
	}
	return out
}

var layerAllows = map[string]map[string]bool{
	"core": {"core": true, "port": true, "schema": true},
	"port": {"port": true, "schema": true, "api": true},
}

func (s source) layout(c Ctx) []Mutation {
	allowed := layerAllows[s.top]
	if allowed == nil || s.test || s.main || c.Module == "" {
		return nil
	}
	var out []Mutation
	for _, dir := range c.Dirs {
		top, _, _ := strings.Cut(dir, "/")
		if dir == "." || dir == s.rel || allowed[top] || top == "app" || top == "cmd" {
			continue
		}
		m := Mutation{File: s.file, Kind: "layout/import", Edits: []Edit{{At: s.line(s.ast.Name.Pos()), Ins: []string{"import _ " + strconv.Quote(c.Module+"/"+dir)}}}}
		m.expectInserted(0, 0)
		out = append(out, m)
	}
	return out
}
