// Package forbidcall is forbidigo (Apache-2.0, see NOTICE) with the shared config's patterns and exclusions, as a syntax rule.
// It resolves a selector's package through the file's imports where forbidigo uses the type checker.
package forbidcall

import (
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/versatile-sh/go-versatile/core/internal/module"
	"github.com/versatile-sh/go-versatile/port"
)

// Name is the rule name used in findings and in rule selection.
const Name = "forbid-call"

type pattern struct {
	re  *regexp.Regexp
	msg string
}

var patterns = []pattern{
	{regexp.MustCompile(`^fmt\.Print.*$`), "write through an injected writer or logger"},
	{regexp.MustCompile(`^context\.(Background|TODO)$`), "inherit the caller context"},
}

var versionDir = regexp.MustCompile(`^v[0-9]+$`)

// Rule reports uses of fmt.Print*, context.Background and context.TODO outside app/, cmd/, main.go and test files.
type Rule struct{}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file. Differences from analyze-types: a local variable that shadows an import name is
// still matched, and only identifiers brought in by a dot import are matched bare.
func (Rule) Check(f port.File, report port.Report) {
	if f.Test || ast.IsGenerated(f.AST) || module.HasDir(f, "app", "cmd") || path.Base(strings.ReplaceAll(f.Path, `\`, "/")) == "main.go" {
		return
	}
	names, dots := imports(f.AST)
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
				match(report, n.Pos(), x.Name+"."+n.Sel.Name, pkg+"."+n.Sel.Name)
			}
			return false
		case *ast.Ident:
			for _, pkg := range dots {
				match(report, n.Pos(), n.Name, pkg+"."+n.Name)
			}
		}
		return true
	}
	walk = func(n ast.Node) { ast.Inspect(n, visit) }
	walk(f.AST)
}

func match(report port.Report, pos token.Pos, src, text string) {
	for _, p := range patterns {
		if p.re.MatchString(text) {
			report(pos, "use of `%s` forbidden because %q", src, p.msg)
		}
	}
}

func imports(f *ast.File) (names map[string]string, dots []string) {
	names = map[string]string{}
	for _, is := range f.Imports {
		p, err := strconv.Unquote(is.Path.Value)
		if err != nil {
			continue
		}
		pkg := pkgName(p)
		switch {
		case is.Name == nil:
			names[pkg] = pkg
		case is.Name.Name == ".":
			dots = append(dots, pkg)
		case is.Name.Name != "_":
			names[is.Name.Name] = pkg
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
