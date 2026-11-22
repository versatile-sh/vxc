// Package denyimport is the depguard linter with the lists of the Versatile shared config, as a per-file syntax rule.
// depguard is GPL-3.0: written from its documented behaviour, no shared code (see NOTICE).
package denyimport

import (
	"go/ast"
	"strconv"
	"strings"

	"github.com/versatile-sh/go-versatile/core/internal/module"
	"github.com/versatile-sh/go-versatile/port"
)

// Name is the rule name used in findings and in rule selection.
const Name = "deny-import"

type denied struct{ pkg, desc string }

type list struct {
	name  string
	files func(f port.File) bool
	deny  []denied
}

const fake = "write a hand fake"

const slog = "use log/slog"

var lists = []list{
	{
		name:  "no-mocks",
		files: func(f port.File) bool { return f.Test },
		deny:  []denied{{"github.com/golang/mock", fake}, {"go.uber.org/mock", fake}, {"github.com/stretchr/testify/mock", fake}},
	},
	{
		name:  "one-logger",
		files: func(f port.File) bool { return !module.HasDir(f, "cmd") },
		deny:  []denied{{"log$", slog}, {"go.uber.org/zap", slog}, {"github.com/sirupsen/logrus", slog}, {"github.com/rs/zerolog", slog}},
	},
}

// Rule reports imports that a list of the shared depguard config denies for the file.
type Rule struct{}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file; generated files are skipped. A deny entry is a string prefix of the import path,
// exact when it ends in "$"; the file globs are tested on the module-relative path, not the absolute one.
func (Rule) Check(f port.File, report port.Report) {
	if ast.IsGenerated(f.AST) {
		return
	}
	for _, l := range lists {
		if !l.files(f) {
			continue
		}
		for _, is := range f.AST.Imports {
			p, err := strconv.Unquote(is.Path.Value)
			if err != nil {
				continue
			}
			for _, d := range l.deny {
				if matches(d.pkg, p) {
					report(is.Pos(), "import '%s' is not allowed from list '%s': %s", p, l.name, d.desc)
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
