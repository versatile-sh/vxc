// Package clockseam is the clockseam rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: no wall-clock reads
// outside the composition root, tests, test kits and clock packages.
package clockseam

import (
	"go/ast"
	"path"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/module"
	"github.com/versatile-sh/vxc/lint/rules/internal/scope"
)

// Name is the rule name used in findings and in rule selection.
const Name = "clock-seam"

const message = "read time through the injected clock port"

var funcs = map[string]bool{"Now": true, "Since": true, "Until": true}

// Rule reports time.Now, time.Since and time.Until, as calls or function values, outside app/, cmd/, main packages, tests and clock packages.
// A clock package's folder or name starts or ends with "clock".
type Rule struct{ roots []string }

// Options configures the rule; the zero value keeps the shared defaults. AllowDirs lists the top-level folders, besides
// main packages, where the call is allowed.
type Options struct {
	AllowDirs []string `yaml:"allow-dirs"`
}

// Configure returns a copy of the rule that uses the options; a nil list keeps the default.
func (r Rule) Configure(o Options) Rule {
	r.roots = o.AllowDirs
	return r
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// Check runs the rule on one file; the time import is resolved by name, and a local that shadows it silences only the scope it is declared in.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs the rule on one file alone; the engine plans it with the other node rules instead.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	return shallow.RunNodes(r, t, report)
}

// Kinds is the node kinds the rule reads.
func (Rule) Kinds() shallow.KindSet { return scope.Kinds }

// Visitor reports the uses of the time names on Full trees, asking for the bodies when the tokens may hold one.
func (r Rule) Visitor() shallow.Visitor {
	return scope.NewVisitor("time", funcs, func(t shallow.Tree) bool { return r.applies(t.File, t.Generated(), t.PackageName()) }, "time.%s: "+message)
}

// Bodies asks for the bodies that use a name of the time package, when the rule applies to the file.
func (r Rule) Bodies(f port.File) port.Need {
	if !r.applies(f, ast.IsGenerated(f.AST), f.AST.Name.Name) {
		return port.Need{}
	}
	return port.Need{Uses: scope.Wants(f.AST, "time", funcs)}
}

func (r Rule) applies(f port.File, generated bool, pkg string) bool {
	if f.Test || generated {
		return false
	}
	rel, ok := module.Rel(f)
	exempt := module.CompositionRoot(pkg, rel, module.Roots(r.roots)) || module.TestKit(rel) || clockName(path.Base(rel)) || clockName(pkg)
	return !ok || !exempt
}

func clockName(name string) bool {
	return strings.HasPrefix(name, "clock") || strings.HasSuffix(name, "clock")
}
