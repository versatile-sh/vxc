// Package clockseam is the clockseam rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: no wall-clock reads
// outside the composition root, tests, test kits and clock packages.
package clockseam

import (
	"go/ast"
	"go/token"
	"path"
	"strings"

	"github.com/versatile-sh/go-versatile/core/internal/module"
	"github.com/versatile-sh/go-versatile/core/internal/scope"
	"github.com/versatile-sh/go-versatile/port"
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

// Check runs the rule on one file; the time import is resolved by name, and a local that shadows it silences only the scope it is declared in.
func (r Rule) Check(f port.File, report port.Report) {
	if !r.applies(f) {
		return
	}
	scope.Uses(f.AST, "time", funcs, func(pos token.Pos, name string) {
		report(pos, "time.%s: %s", name, message)
	})
}

// Bodies asks for the bodies that use a name of the time package, when the rule applies to the file.
func (r Rule) Bodies(f port.File) port.Need {
	if !r.applies(f) {
		return port.Need{}
	}
	return port.Need{Uses: scope.Wants(f.AST, "time", funcs)}
}

func (r Rule) applies(f port.File) bool {
	if f.Test || ast.IsGenerated(f.AST) {
		return false
	}
	rel, ok := module.Rel(f)
	return !ok || !(module.CompositionRoot(f, rel, module.Roots(r.roots)) || module.TestKit(rel) || clockName(path.Base(rel)) || clockName(f.AST.Name.Name))
}

func clockName(name string) bool {
	return strings.HasPrefix(name, "clock") || strings.HasSuffix(name, "clock")
}
