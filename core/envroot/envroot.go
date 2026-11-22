// Package envroot is the envroot rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: environment reads
// only in the composition root, tests and test kits.
package envroot

import (
	"go/ast"
	"go/token"

	"github.com/versatile-sh/go-versatile/core/internal/module"
	"github.com/versatile-sh/go-versatile/core/internal/scope"
	"github.com/versatile-sh/go-versatile/port"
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
func (r Rule) Check(f port.File, report port.Report) {
	if f.Test || ast.IsGenerated(f.AST) {
		return
	}
	if rel, ok := module.Rel(f); ok && (module.CompositionRoot(f, rel, module.Roots(r.roots)) || module.TestKit(rel)) {
		return
	}
	scope.Uses(f.AST, "os", reads, func(pos token.Pos, name string) {
		report(pos, "os.%s: read configuration once in the composition root", name)
	})
}
