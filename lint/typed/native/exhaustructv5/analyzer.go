// Package exhaustructv5 is the exhaustruct analyzer of dev.gaijin.team/go/exhaustruct/v5 v5.2.0, owned by vxc, with
// the exhaustruct_v5 settings of golangci-lint: struct literals that leave required fields unset.
package exhaustructv5

import (
	"fmt"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/astutil"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/directive"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/pattern"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/structure"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer is exhaustruct_v5 with golangci-lint's default settings.
var Analyzer = mustNew(typedapi.ExhaustructV5Settings{})

// New returns the analyzer for s, or the error of the first pattern that does not compile.
func New(s typedapi.ExhaustructV5Settings) (*analysis.Analyzer, error) {
	lists := [][]string{s.EnforcePatterns, s.IgnorePatterns, s.OptionalPatterns, s.AllowEmptyPatterns}
	for i, flag := range []string{"enforce", "ignore", "optional", "allow-empty"} {
		if _, err := pattern.NewList(lists[i]...); err != nil {
			return nil, fmt.Errorf("compile %s patterns (flag=%s-rx): %w", flag, flag, err)
		}
	}
	processor := sync.OnceValue(func() *structure.Processor { return newProcessor(s) })
	return &analysis.Analyzer{
		Name:     "exhaustruct_v5",
		Doc:      "Checks if all structure fields are initialized",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			run(pass, &s, processor())
			return nil, nil
		},
	}, nil
}

// Configure builds the analyzer from the linters.settings.exhaustruct_v5 entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.ExhaustructV5Settings]("exhaustruct_v5", m)
	if err != nil {
		return nil, err
	}
	a, err := New(s)
	if err != nil {
		return nil, fmt.Errorf("exhaustruct_v5 settings: %w", err)
	}
	return a, nil
}

func mustNew(s typedapi.ExhaustructV5Settings) *analysis.Analyzer {
	a, err := New(s)
	if err != nil {
		panic(err)
	}
	return a
}

func newProcessor(s typedapi.ExhaustructV5Settings) *structure.Processor {
	compiled := func(patterns []string) pattern.List {
		l, _ := pattern.NewList(patterns...)
		return l
	}
	return structure.NewProcessor(
		directive.NewScanner(astutil.NewFileParser()),
		structure.WithEnforce(compiled(s.EnforcePatterns)),
		structure.WithIgnore(compiled(s.IgnorePatterns)),
		structure.WithOptional(compiled(s.OptionalPatterns)),
		structure.WithAllowEmpty(compiled(s.AllowEmptyPatterns)),
	)
}

func run(pass *analysis.Pass, s *typedapi.ExhaustructV5Settings, processor *structure.Processor) {
	for _, diag := range processor.Directives().ProcessFiles(pass.Fset, pass.Files...) {
		pass.Report(diag)
	}
	newMissingFieldsVisitor(pass, s, processor).run()
	newTagMigrationVisitor(pass, processor).run()
}
