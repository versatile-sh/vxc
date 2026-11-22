// Package denyimport is the depguard linter with the lists of the Versatile shared config, as a per-file syntax rule.
// depguard is GPL-3.0: written from its documented behaviour, no shared code (see NOTICE).
package denyimport

import (
	"fmt"
	"go/ast"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/go-versatile/core/internal/module"
	"github.com/versatile-sh/go-versatile/port"
)

// Name is the rule name used in findings and in rule selection.
const Name = "deny-import"

const fake = "write a hand fake"

const slog = "use log/slog"

// Denied is an import path prefix, exact when it ends in "$", and the message that explains the ban.
type Denied struct {
	Pkg     string `yaml:"pkg"`
	Message string `yaml:"message"`
}

// List is one named ban list. Files is "tests", "sources" or "all" (the default); SkipDirs names folders it does not apply to.
type List struct {
	Name     string   `yaml:"name"`
	Files    string   `yaml:"files"`
	SkipDirs []string `yaml:"skip-dirs"`
	Deny     []Denied `yaml:"deny"`
}

// Options configures the rule; Lists, when not nil, replaces the shared default lists.
type Options struct {
	Lists []List `yaml:"lists"`
}

var defaultLists = []List{
	{
		Name:  "no-mocks",
		Files: "tests",
		Deny:  []Denied{{"github.com/golang/mock", fake}, {"go.uber.org/mock", fake}, {"github.com/stretchr/testify/mock", fake}},
	},
	{
		Name:     "one-logger",
		SkipDirs: []string{"cmd"},
		Deny:     []Denied{{"log$", slog}, {"go.uber.org/zap", slog}, {"github.com/sirupsen/logrus", slog}, {"github.com/rs/zerolog", slog}},
	},
}

// Rule reports imports that a list of the shared depguard config denies for the file; the zero value uses those lists.
type Rule struct {
	port.NoBodies
	lists []List
}

// Configure returns a copy of the rule with the options applied, or an error naming a list with an unknown Files value.
func (r Rule) Configure(o Options) (Rule, error) {
	for _, l := range o.Lists {
		if !slices.Contains([]string{"", "tests", "sources", "all"}, l.Files) {
			return r, fmt.Errorf("list %q: files must be tests, sources or all, got %q", l.Name, l.Files)
		}
	}
	r.lists = o.Lists
	return r, nil
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

func (l List) applies(f port.File) bool {
	switch {
	case l.Files == "tests" && !f.Test, l.Files == "sources" && f.Test:
		return false
	}
	return !module.HasDir(f, l.SkipDirs...)
}

// Check runs the rule on one file; generated files are skipped. A deny entry is a string prefix of the import path,
// exact when it ends in "$"; SkipDirs match folders of the module-relative path, not the absolute one.
func (r Rule) Check(f port.File, report port.Report) {
	if ast.IsGenerated(f.AST) {
		return
	}
	lists := r.lists
	if lists == nil {
		lists = defaultLists
	}
	for _, l := range lists {
		if !l.applies(f) {
			continue
		}
		for _, is := range f.AST.Imports {
			p, err := strconv.Unquote(is.Path.Value)
			if err != nil {
				continue
			}
			for _, d := range l.Deny {
				if matches(d.Pkg, p) {
					report(is.Pos(), "import '%s' is not allowed from list '%s': %s", p, l.Name, d.Message)
					break
				}
			}
		}
	}
}

func matches(pattern, importPath string) bool {
	if exact, ok := strings.CutSuffix(pattern, "$"); ok {
		return importPath == exact
	}
	return strings.HasPrefix(importPath, pattern)
}
