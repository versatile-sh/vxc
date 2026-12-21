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
	"sync"

	"github.com/versatile-sh/vxc/kit/load"
)

var embedDirective = []byte("//go:embed")

type embedUse struct {
	patterns []string
	single   bool
}

type embedDirFacts struct{ allowed, shadowed bool }

func provenEmbeds(fset *token.FileSet, f *ast.File, src []byte) ([]embedUse, bool) {
	total := 0
	for _, g := range f.Comments {
		for _, c := range g.List {
			if strings.HasPrefix(c.Text, string(embedDirective)) {
				total++
			}
		}
	}
	if total == 0 {
		return nil, true
	}
	name, ok := embedImport(f)
	if !ok {
		return nil, false
	}
	var uses []embedUse
	seen := 0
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
			patterns, n, ok := embedPatterns(fset, doc, src)
			if !ok {
				return nil, false
			}
			if n == 0 {
				continue
			}
			single, ok := embedTarget(spec, name)
			if !ok {
				return nil, false
			}
			seen += n
			uses = append(uses, embedUse{patterns: patterns, single: single})
		}
	}
	return uses, seen == total
}

func embedImport(f *ast.File) (name string, ok bool) {
	for _, s := range f.Imports {
		switch {
		case s.Path.Value != `"embed"`:
		case s.Name == nil:
			return "embed", true
		case s.Name.Name == "_":
			ok = true
		case s.Name.Name != ".":
			return s.Name.Name, true
		}
	}
	return "", ok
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
		if !ok || dir.Tool != "go" || dir.Name != "embed" || !wholeLine(src, fset.PositionFor(c.Pos(), false).Offset, c.Text) {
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

func wholeLine(src []byte, off int, text string) bool {
	start := bytes.LastIndexByte(src[:off], '\n') + 1
	line, _, _ := bytes.Cut(src[off:], []byte("\n"))
	return len(bytes.Trim(src[start:off], " \t")) == 0 && string(bytes.TrimSuffix(line, []byte("\r"))) == text
}

func embedTarget(spec *ast.ValueSpec, imported string) (single, ok bool) {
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
		return false, isIdent && imported != "" && pkg.Name == imported && t.Sel.Name == "FS"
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
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") || e.IsDir() {
			return false
		}
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || !info.Mode().IsRegular() {
			return true
		}
		facts, ok := m.facts(filepath.Join(dir, name))
		return !ok || facts.shadows
	})
}

func (m *parseMemo) embedDirOf(dir string) embedDirFacts {
	m.mu.Lock()
	d := m.embedDirs[dir]
	if d == nil {
		d = sync.OnceValue(func() embedDirFacts {
			return embedDirFacts{allowed: embedAllowed(dir), shadowed: m.shadowed(dir)}
		})
		if m.embedDirs == nil {
			m.embedDirs = map[string]func() embedDirFacts{}
		}
		m.embedDirs[dir] = d
	}
	m.mu.Unlock()
	return d()
}

func (m *parseMemo) risky(path string) (risk, embeds bool) {
	facts, _ := m.facts(path)
	if facts.risk || len(facts.embeds) == 0 {
		return facts.risk, false
	}
	dir := filepath.Dir(path)
	of := m.embedDirOf(dir)
	if !of.allowed || os.PathSeparator == '/' && strings.Contains(dir, `\`) {
		return true, true
	}
	for _, u := range facts.embeds {
		if u.single && of.shadowed || !embeddable(dir, u) {
			return true, true
		}
	}
	return false, true
}

const maxEmbedSize = 2e9

func embeddable(dir string, u embedUse) bool {
	byPattern, err := load.ResolveEmbedPatterns(dir, u.patterns)
	if err != nil {
		return false
	}
	files := map[string]bool{}
	for _, list := range byPattern {
		for _, f := range list {
			files[f] = true
		}
	}
	if u.single && len(files) != 1 {
		return false
	}
	for f := range files {
		if !readable(filepath.Join(dir, filepath.FromSlash(f))) {
			return false
		}
	}
	return true
}

func readable(path string) bool {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return false
	}
	info, err := f.Stat()
	_ = f.Close()
	return err == nil && info.Mode().IsRegular() && info.Size() <= maxEmbedSize
}

func dependsOutsideScan(modRoot string) bool {
	if modRoot == "" {
		return true
	}
	if _, err := os.Stat(filepath.Join(modRoot, "vendor")); err == nil {
		return true
	}
	switch os.Getenv("GOWORK") {
	case "off":
		return false
	case "":
	default:
		return true
	}
	dir, err := filepath.Abs(modRoot)
	for err == nil {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
	return true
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
