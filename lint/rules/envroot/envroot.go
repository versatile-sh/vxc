// Package envroot is the envroot rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: environment reads
// only in the composition root, tests and test kits.
package envroot

import (
	"go/ast"
	"go/token"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/module"
	"github.com/versatile-sh/vxc/lint/rules/internal/scope"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "env-root"

var reads = map[string]bool{"Getenv": true, "LookupEnv": true, "Environ": true}

// Rule reports os.Getenv, os.LookupEnv and os.Environ used outside app/, cmd/, main packages, tests and test kits.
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

// Check runs the rule on one file; generated and test files are skipped, and so is every file of a composition root.
// Every import name of os counts, dot imports included, and a local that shadows one silences only its own scope.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs the rule on one file alone; the engine plans it with the other node rules instead.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	return shallow.RunNodes(r, t, report)
}

// Kinds is the node kinds the rule reads.
func (Rule) Kinds() shallow.KindSet { return scope.Kinds }

// Plan asks for the bodies when the tokens may hold a use the rule reports, then visits the Full tree.
func (r Rule) Plan(t shallow.Tree, report port.Report) (func(vx.NodeID), bool) {
	if !r.applies(t.File, t.Generated(), t.PackageName()) || !scope.Possible(t, "os", reads) {
		return nil, true
	}
	if !t.Full {
		return nil, false
	}
	return scope.Visitor(t, "os", reads, func(pos token.Pos, name string) {
		report(pos, "os.%s: read configuration once in the composition root", name)
	}), true
}

// Bodies asks for the bodies that use a name of the os package, when the rule applies to the file.
func (r Rule) Bodies(f port.File) port.Need {
	if !r.applies(f, ast.IsGenerated(f.AST), f.AST.Name.Name) {
		return port.Need{}
	}
	return port.Need{Uses: scope.Wants(f.AST, "os", reads)}
}

func (r Rule) applies(f port.File, generated bool, pkg string) bool {
	if f.Test || generated {
		return false
	}
	rel, ok := module.Rel(f)
	return !ok || !(module.CompositionRoot(pkg, rel, module.Roots(r.roots)) || module.TestKit(rel))
}
