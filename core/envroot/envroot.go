// Package envroot is the envroot rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: environment reads
// only in the composition root, tests and test kits.
package envroot

import (
	"go/ast"
	"path"
	"strconv"
	"strings"

	"github.com/versatile-sh/go-versatile/port"
)

// Name is the rule name used in findings and in rule selection.
const Name = "env-root"

var reads = map[string]bool{"Getenv": true, "LookupEnv": true, "Environ": true}

// Rule reports os.Getenv, os.LookupEnv and os.Environ used outside app/, cmd/, main packages, tests and test kits.
type Rule struct{}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file; generated and test files are skipped, and so is every file of a composition root.
func (Rule) Check(f port.File, report port.Report) {
	if f.Test || ast.IsGenerated(f.AST) {
		return
	}
	if rel, ok := relDir(f); ok && (compositionRoot(f.AST.Name.Name, rel) || testKit(rel)) {
		return
	}
	local := osName(f.AST)
	if local == "" {
		return
	}
	ast.Inspect(f.AST, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || !reads[sel.Sel.Name] {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == local {
			report(sel.Sel.Pos(), "os.%s: read configuration once in the composition root", sel.Sel.Name)
		}
		return true
	})
}

func relDir(f port.File) (string, bool) {
	if f.Module == "" {
		return "", false
	}
	if f.PkgPath == f.Module {
		return "", true
	}
	return strings.CutPrefix(f.PkgPath, f.Module+"/")
}

func osName(f *ast.File) string {
	for _, is := range f.Imports {
		if p, err := strconv.Unquote(is.Path.Value); err != nil || p != "os" {
			continue
		}
		switch {
		case is.Name == nil:
			return "os"
		case is.Name.Name == "_" || is.Name.Name == ".":
			return ""
		}
		return is.Name.Name
	}
	return ""
}

func compositionRoot(pkg, rel string) bool {
	top, _, _ := strings.Cut(rel, "/")
	return pkg == "main" || top == "app" || top == "cmd"
}

func testKit(rel string) bool {
	return rel != "" && strings.HasSuffix(path.Base(rel), "test")
}
