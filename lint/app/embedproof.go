package app

import (
	"bytes"
	"go/ast"
	"go/token"
	"go/version"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
)

var embedDirective = []byte("//go:embed")

type embedUse struct {
	patterns []string
	single   bool
}

func provenEmbeds(fset *token.FileSet, f *ast.File, src []byte) ([]embedUse, bool) {
	total := bytes.Count(src, embedDirective)
	if total == 0 {
		return nil, true
	}
	if f == nil || !importsEmbed(f) {
		return nil, false
	}
	var uses []embedUse
	seen := 0
	collect := func(doc *ast.CommentGroup, spec *ast.ValueSpec) bool {
		patterns, n, ok := embedPatterns(fset, doc, src)
		if !ok || n == 0 {
			return ok
		}
		single, ok := embedTarget(spec)
		if !ok {
			return false
		}
		seen += n
		uses = append(uses, embedUse{patterns: patterns, single: single})
		return true
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, s := range g.Specs {
			spec := s.(*ast.ValueSpec)
			doc := spec.Doc
			if !g.Lparen.IsValid() {
				doc = g.Doc
			}
			if !collect(doc, spec) {
				return nil, false
			}
		}
	}
	return uses, seen == total
}

func importsEmbed(f *ast.File) bool {
	for _, s := range f.Imports {
		if s.Path.Value == `"embed"` && (s.Name == nil || s.Name.Name == "_") {
			return true
		}
	}
	return false
}

func embedPatterns(fset *token.FileSet, doc *ast.CommentGroup, src []byte) (patterns []string, n int, ok bool) {
	if doc == nil {
		return nil, 0, true
	}
	for _, c := range doc.List {
		if !strings.HasPrefix(c.Text, string(embedDirective)) {
			continue
		}
		dir, ok := ast.ParseDirective(c.Pos(), c.Text)
		if !ok || dir.Tool != "go" || dir.Name != "embed" || strings.Contains(c.Text, "\r") || !aloneOnLine(src, fset.PositionFor(c.Pos(), false).Offset) {
			return nil, 0, false
		}
		args, err := dir.ParseArgs()
		if err != nil || len(args) == 0 {
			return nil, 0, false
		}
		n++
		for _, a := range args {
			patterns = append(patterns, a.Arg)
		}
	}
	return patterns, n, true
}

func aloneOnLine(src []byte, off int) bool {
	start := bytes.LastIndexByte(src[:off], '\n') + 1
	return len(bytes.Trim(src[start:off], " \t")) == 0
}

func embedTarget(spec *ast.ValueSpec) (single, ok bool) {
	if len(spec.Names) != 1 || len(spec.Values) != 0 {
		return false, false
	}
	switch t := spec.Type.(type) {
	case *ast.Ident:
		return true, t.Name == "string"
	case *ast.ArrayType:
		elem, isIdent := t.Elt.(*ast.Ident)
		return true, t.Len == nil && isIdent && elem.Name == "byte"
	case *ast.SelectorExpr:
		pkg, isIdent := t.X.(*ast.Ident)
		return false, isIdent && pkg.Name == "embed" && t.Sel.Name == "FS"
	}
	return false, false
}

func shadowsBuiltins(f *ast.File) bool {
	builtin := func(id *ast.Ident) bool { return id != nil && (id.Name == "string" || id.Name == "byte") }
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && builtin(d.Name) {
				return true
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					if builtin(s.Name) {
						return true
					}
				case *ast.ValueSpec:
					if slices.ContainsFunc(s.Names, builtin) {
						return true
					}
				case *ast.ImportSpec:
					if builtin(s.Name) || s.Name != nil && s.Name.Name == "." || strings.HasSuffix(s.Path.Value, "string\"") || strings.HasSuffix(s.Path.Value, "byte\"") {
						return true
					}
				}
			}
		}
	}
	return false
}

func (m *parseMemo) shadowed(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return true
	}
	return slices.ContainsFunc(entries, func(e os.DirEntry) bool {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			return false
		}
		facts, ok := m.facts(filepath.Join(dir, e.Name()))
		return !ok || facts.shadows
	})
}

func (m *parseMemo) risky(path string) bool {
	facts, _ := m.facts(path)
	if facts.risk || len(facts.embeds) == 0 {
		return facts.risk
	}
	dir := filepath.Dir(path)
	if !embedAllowed(dir) || slices.ContainsFunc(facts.embeds, func(u embedUse) bool { return u.single }) && m.shadowed(dir) {
		return true
	}
	for _, u := range facts.embeds {
		byPattern, err := load.ResolveEmbedPatterns(dir, u.patterns)
		if err != nil {
			return true
		}
		if !u.single {
			continue
		}
		files := map[string]bool{}
		for _, list := range byPattern {
			for _, f := range list {
				files[f] = true
			}
		}
		if len(files) != 1 {
			return true
		}
	}
	return false
}

func embedAllowed(dir string) bool {
	for {
		data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "go.mod")))
		if err == nil {
			return embedLanguage(string(data))
		}
		parent := filepath.Dir(dir)
		if !os.IsNotExist(err) || parent == dir {
			return false
		}
		dir = parent
	}
}

func embedLanguage(mod string) bool {
	for line := range strings.Lines(mod) {
		line, _, _ = strings.Cut(line, "//")
		if f := strings.Fields(line); len(f) == 2 && f[0] == "go" {
			v := f[1]
			if q, err := strconv.Unquote(v); err == nil {
				v = q
			}
			return version.IsValid("go"+v) && version.Compare("go"+v, "go1.16") >= 0
		}
	}
	return true
}
