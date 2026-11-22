// Package layout is the layout rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: the allowed folder names
// and the direction of imports between layers.
package layout

import (
	"go/ast"
	"strconv"
	"strings"

	"github.com/versatile-sh/go-versatile/core/internal/module"
	"github.com/versatile-sh/go-versatile/port"
)

// Name is the rule name used in findings and in rule selection.
const Name = "layout"

var forbidden = set("domain", "ports", "application", "adapters", "adapter", "bootstrap", "infrastructure", "infra",
	"usecase", "usecases", "pkg", "util", "utils", "common", "helpers", "shared", "lib")

var layers = set("app", "core", "port", "service")

var allowed = map[string]map[string]bool{
	"core":   set("core", "port", "schema"),
	"port":   set("port", "schema", "api"),
	"schema": set("schema"),
	"api":    set("api", "schema"),
}

// Rule reports folders outside the port/core/service/app layout and imports that point against the layers.
// The folder finding is package-scoped: the engine keeps it once per package.
type Rule struct{}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// CheckPackage reports the folder finding, generated files included; the engine keeps one per package.
func (Rule) CheckPackage(f port.File, report port.Report) {
	if rel, ok := module.Rel(f); ok {
		folder(f, rel, report)
	}
}

// Check runs the import-direction checks on one file; it needs f.Module and f.PkgPath and stays silent without them.
func (Rule) Check(f port.File, report port.Report) {
	rel, ok := module.Rel(f)
	if !ok || ast.IsGenerated(f.AST) {
		return
	}
	from := module.Top(rel)
	main := f.AST.Name.Name == "main"
	for _, spec := range f.AST.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		target, inside := module.Within(f.Module, path)
		if !inside {
			continue
		}
		if why := denied(rel, from, module.Top(target), f.Test, main); why != "" {
			report(spec.Pos(), "%s imports %s: %s", display(rel), display(target), why)
		}
	}
}

func set(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

func folder(f port.File, rel string, report port.Report) {
	parts := strings.Split(rel, "/")
	bad := ""
	switch {
	case forbidden[parts[0]]:
		bad = parts[0]
	case parts[0] == "internal" && len(parts) > 1 && (forbidden[parts[1]] || layers[parts[1]]):
		bad = parts[0] + "/" + parts[1]
	}
	if bad == "" {
		return
	}
	report(f.AST.Name.Pos(), "folder %s/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, api/ or a flat adapter folder at the module root", bad)
}

func denied(rel, from, to string, test, main bool) string {
	switch {
	case to == "cmd" && from != "cmd":
		return "nothing imports cmd/"
	case to == "app" && from != "app" && from != "cmd" && rel != "" && !main:
		return "only cmd/ and main packages import the composition root app/"
	case test:
		return ""
	case allowed[from] != nil && !allowed[from][to]:
		return from + "/ may import only " + strings.Join(sorted(allowed[from]), ", ")
	}
	return ""
}

func sorted(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for _, n := range []string{"api", "core", "port", "schema"} {
		if m[n] {
			out = append(out, n+"/")
		}
	}
	return out
}

func display(rel string) string {
	if rel == "" {
		return "module root"
	}
	return rel
}
