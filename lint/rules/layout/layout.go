// Package layout is the layout rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: the allowed folder names
// and the direction of imports between layers.
package layout

import (
	"go/token"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/module"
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

// Options configures the rule; ForbiddenFolders, when not nil, replaces the shared list of folder names that are
// outside the layout. The import directions between layers are fixed.
type Options struct {
	ForbiddenFolders []string `yaml:"forbidden-folders"`
}

// Rule reports folders outside the port/core/service/app layout and imports that point against the layers.
// The folder finding is package-scoped: the engine keeps it once per package.
type Rule struct {
	port.NoBodies
	forbidden map[string]bool
}

// Configure returns a copy of the rule with the options applied.
func (r Rule) Configure(o Options) Rule {
	if o.ForbiddenFolders != nil {
		r.forbidden = set(o.ForbiddenFolders...)
	}
	return r
}

func (r Rule) folders() map[string]bool {
	if r.forbidden != nil {
		return r.forbidden
	}
	return forbidden
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// CheckPackage reports the folder finding, generated files included; the engine keeps one per package.
func (r Rule) CheckPackage(f port.File, report port.Report) {
	r.CheckPackageStore(shallow.FromAST(f), report)
}

// CheckPackageStore runs CheckPackage on the node store.
func (r Rule) CheckPackageStore(t shallow.Tree, report port.Report) {
	if rel, ok := module.Rel(t.File); ok {
		_, pos := t.Ident(t.Store.Root(1).Name())
		folder(pos, rel, r.folders(), report)
	}
}

// Check runs the import-direction checks on one file; it needs f.Module and f.PkgPath and stays silent without them.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs Check on the node store.
func (Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	rel, ok := module.Rel(t.File)
	if !ok || t.Generated() {
		return true
	}
	from := module.Top(rel)
	name, _ := t.Ident(t.Store.Root(1).Name())
	main := string(name) == "main"
	for _, spec := range t.Imports() {
		if !spec.OK {
			continue
		}
		target, inside := module.Within(t.Module, spec.Path)
		if !inside {
			continue
		}
		if why := denied(rel, from, module.Top(target), t.Test, main); why != "" {
			report(spec.Pos, "%s imports %s: %s", display(rel), display(target), why)
		}
	}
	return true
}

func set(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

func folder(pos token.Pos, rel string, names map[string]bool, report port.Report) {
	parts := strings.Split(rel, "/")
	bad := ""
	switch {
	case names[parts[0]]:
		bad = parts[0]
	case parts[0] == "internal" && len(parts) > 1 && (names[parts[1]] || layers[parts[1]]):
		bad = parts[0] + "/" + parts[1]
	}
	if bad == "" {
		return
	}
	report(pos, "folder %s/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, api/ or a flat adapter folder at the module root", bad)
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
