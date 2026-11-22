// Package forbidcall is forbidigo (Apache-2.0, see NOTICE) with the shared config's patterns and exclusions, as a syntax rule.
// It resolves a selector's package through the file's imports where forbidigo uses the type checker.
package forbidcall

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/module"
)

// Name is the rule name used in findings and in rule selection.
const Name = "forbid-call"

// Pattern is a regular expression tested on the qualified name, such as fmt.Println, and the reason it is forbidden.
type Pattern struct {
	Match   string `yaml:"match"`
	Message string `yaml:"message"`
}

// Options configures the rule; a field left nil keeps the shared default. Patterns replace the default list,
// ExcludeDirs names folders and ExcludeFiles base names where the calls are allowed; test and generated files always are.
type Options struct {
	Patterns     []Pattern `yaml:"patterns"`
	ExcludeDirs  []string  `yaml:"exclude-dirs"`
	ExcludeFiles []string  `yaml:"exclude-files"`
}

type compiled struct {
	re  *regexp.Regexp
	msg string
}

type settings struct {
	patterns []compiled
	dirs     []string
	files    []string
}

var defaults = settings{
	patterns: []compiled{
		{regexp.MustCompile(`^fmt\.Print.*$`), "write through an injected writer or logger"},
		{regexp.MustCompile(`^context\.(Background|TODO)$`), "inherit the caller context"},
	},
	dirs:  []string{"app", "cmd"},
	files: []string{"main.go"},
}

var versionDir = regexp.MustCompile(`^v[0-9]+$`)

// Rule reports uses of fmt.Print*, context.Background and context.TODO outside app/, cmd/, main.go and test files.
// The zero value uses those defaults; Configure returns a copy with other options.
type Rule struct{ cfg *settings }

// Configure returns a copy of the rule with the options applied, or an error naming the pattern that does not compile.
func (r Rule) Configure(o Options) (Rule, error) {
	s := defaults
	if o.Patterns != nil {
		s.patterns = make([]compiled, 0, len(o.Patterns))
		for _, p := range o.Patterns {
			re, err := regexp.Compile(p.Match)
			if err != nil {
				return r, fmt.Errorf("pattern %q: %w", p.Match, err)
			}
			s.patterns = append(s.patterns, compiled{re, p.Message})
		}
	}
	if o.ExcludeDirs != nil {
		s.dirs = o.ExcludeDirs
	}
	if o.ExcludeFiles != nil {
		s.files = o.ExcludeFiles
	}
	r.cfg = &s
	return r, nil
}

func (r Rule) settings() *settings {
	if r.cfg != nil {
		return r.cfg
	}
	return &defaults
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file. Differences from analyze-types: a local variable that shadows an import name is
// still matched, and only identifiers brought in by a dot import are matched bare.
func (r Rule) Check(f port.File, report port.Report) {
	s := r.settings()
	if !applies(f, ast.IsGenerated(f.AST), s) {
		return
	}
	names, dots := imports(shallow.ASTImports(f.AST))
	if len(names) == 0 && len(dots) == 0 {
		return
	}
	var walk func(n ast.Node)
	visit := func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			walk(n.Type)
			if n.Body != nil {
				walk(n.Body)
			}
			return false
		case *ast.ValueSpec:
			if n.Type != nil {
				walk(n.Type)
			}
			for _, v := range n.Values {
				walk(v)
			}
			return false
		case *ast.ImportSpec:
			return false
		case *ast.TypeSpec:
			if n.TypeParams != nil {
				walk(n.TypeParams)
			}
			walk(n.Type)
			return false
		case *ast.Field:
			if n.Type != nil {
				walk(n.Type)
			}
			return false
		case *ast.SelectorExpr:
			x, isIdent := n.X.(*ast.Ident)
			if !isIdent {
				walk(n.X)
				return false
			}
			if pkg, ok := names[x.Name]; ok {
				match(s.patterns, report, n.Pos(), x.Name+"."+n.Sel.Name, pkg+"."+n.Sel.Name)
			}
			return false
		case *ast.Ident:
			for _, pkg := range dots {
				match(s.patterns, report, n.Pos(), n.Name, pkg+"."+n.Name)
			}
		}
		return true
	}
	walk = func(n ast.Node) { ast.Inspect(n, visit) }
	walk(f.AST)
}

// CheckStore leaves the file to Check when its tokens may hold a selector or dot-imported name a pattern matches, and
// is done otherwise.
func (r Rule) CheckStore(t shallow.Tree, _ port.Report) bool {
	s := r.settings()
	if !applies(t.File, t.Generated(), s) {
		return true
	}
	names, dots := imports(t.Imports())
	if len(names) == 0 && len(dots) == 0 {
		return true
	}
	var bare func([]byte) bool
	if len(dots) > 0 {
		bare = func(id []byte) bool {
			return slices.ContainsFunc(dots, func(pkg string) bool { return forbidden(s.patterns, pkg, id) })
		}
	}
	qualifier := func(q []byte) bool {
		_, ok := names[string(q)]
		return ok
	}
	return !t.Selects(qualifier, func(q, sel []byte) bool { return forbidden(s.patterns, names[string(q)], sel) }, bare)
}

// Bodies asks for the bodies that use a name a pattern could match, through a named or dot import.
func (r Rule) Bodies(f port.File) port.Need {
	s := r.settings()
	if !applies(f, ast.IsGenerated(f.AST), s) {
		return port.Need{}
	}
	names, dots := imports(shallow.ASTImports(f.AST))
	var uses []port.Use
	for name, pkg := range names {
		uses = append(uses, port.Use{Qualifier: name, Match: func(sel []byte) bool { return forbidden(s.patterns, pkg, sel) }})
	}
	for _, pkg := range dots {
		uses = append(uses, port.Use{Match: func(id []byte) bool { return forbidden(s.patterns, pkg, id) }})
	}
	return port.Need{Uses: uses}
}

func applies(f port.File, generated bool, s *settings) bool {
	return !f.Test && !generated && !module.HasDir(f, s.dirs...) && !slices.Contains(s.files, path.Base(strings.ReplaceAll(f.Path, `\`, "/")))
}

func forbidden(patterns []compiled, pkg string, name []byte) bool {
	var buf [64]byte
	text := append(append(append(buf[:0], pkg...), '.'), name...)
	for _, p := range patterns {
		if p.re.Match(text) {
			return true
		}
	}
	return false
}

func match(patterns []compiled, report port.Report, pos token.Pos, src, text string) {
	for _, p := range patterns {
		switch {
		case !p.re.MatchString(text):
		case p.msg == "":
			report(pos, "use of `%s` forbidden by pattern `%s`", src, p.re.String())
		default:
			report(pos, "use of `%s` forbidden because %q", src, p.msg)
		}
	}
}

func imports(imps []shallow.Import) (names map[string]string, dots []string) {
	names = map[string]string{}
	for _, is := range imps {
		if !is.OK {
			continue
		}
		pkg := pkgName(is.Path)
		switch {
		case is.Name == nil:
			names[pkg] = pkg
		case string(is.Name) == ".":
			dots = append(dots, pkg)
		case string(is.Name) != "_":
			names[string(is.Name)] = pkg
		}
	}
	return names, dots
}

func pkgName(importPath string) string {
	base := path.Base(importPath)
	if dir := path.Dir(importPath); dir != "." && versionDir.MatchString(base) {
		return path.Base(dir)
	}
	return base
}
