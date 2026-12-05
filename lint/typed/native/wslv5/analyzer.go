// Package wslv5 is vxc's port of the wsl linter (github.com/bombsimon/wsl/v5 v5.9.0, MIT), with golangci-lint
// 2.15.0's wsl_v5 settings: it adds or removes empty lines around statements and blocks.
package wslv5

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const (
	name = "wsl_v5"
	doc  = "add or remove empty lines"
)

// Analyzer is wsl_v5 with golangci-lint's default settings, built on its first run.
var Analyzer = &analysis.Analyzer{Name: name, Doc: doc, Run: runDefault, RunDespiteErrors: true}

var (
	defaultOnce sync.Once
	defaultCfg  *options
)

func runDefault(pass *analysis.Pass) (any, error) {
	defaultOnce.Do(func() { defaultCfg = defaultOptions() })
	return nil, run(pass, defaultCfg)
}

// New returns the wsl_v5 analyzer for the given settings, or the error of a preset or check name wsl does not know.
func New(s typedapi.WslV5Settings) (*analysis.Analyzer, error) {
	cfg, err := settingsOptions(s)
	if err != nil {
		return nil, err
	}
	return newAnalyzer(cfg), nil
}

func newAnalyzer(cfg *options) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             name,
		Doc:              doc,
		Run:              func(pass *analysis.Pass) (any, error) { return nil, run(pass, cfg) },
		RunDespiteErrors: true,
	}
}

// Configure builds the analyzer from the linters.settings.wsl_v5 entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.WslV5Settings]("wsl_v5", m)
	if err != nil {
		return nil, fmt.Errorf("wsl_v5 settings: %w", err)
	}
	return New(s)
}

// ValidChecks reports whether wsl knows the preset and every check name the settings enable or disable.
func ValidChecks(s typedapi.WslV5Settings) bool {
	_, err := newCheckSet(s.Default, s.Enable, s.Disable)
	return err == nil
}

func settingsOptions(s typedapi.WslV5Settings) (*options, error) {
	checks, err := newCheckSet(s.Default, s.Enable, s.Disable)
	if err != nil {
		return nil, fmt.Errorf("failed to create config: %w", err)
	}
	cfg := defaultOptions()
	cfg.Checks = checks
	cfg.AllowFirstInBlock = boolOr(s.AllowFirstInBlock, cfg.AllowFirstInBlock)
	cfg.AllowWholeBlock = boolOr(s.AllowWholeBlock, cfg.AllowWholeBlock)
	cfg.BranchMaxLines = intOr(s.BranchMaxLines, cfg.BranchMaxLines)
	cfg.CaseMaxLines = intOr(s.CaseMaxLines, cfg.CaseMaxLines)
	cfg.CuddleMaxStatements = intOr(s.CuddleMaxStatements, cfg.CuddleMaxStatements)
	return cfg, nil
}

func boolOr(b *typedapi.LooseBool, def bool) bool {
	if b == nil {
		return def
	}
	return bool(*b)
}

func intOr(n *typedapi.LooseInt, def int) int {
	if n == nil {
		return def
	}
	return int(*n)
}

func run(pass *analysis.Pass, cfg *options) error {
	w := newWalker(nil, pass, cfg)
	var positions []token.Pos
	for _, file := range pass.Files {
		if !strings.HasSuffix(filename(pass.Fset, file), ".go") || !strings.HasSuffix(pass.Fset.PositionFor(file.Pos(), false).Filename, ".go") {
			continue
		}
		w.file = file
		clear(w.issues)
		w.Run()
		positions = positions[:0]
		for pos := range w.issues {
			positions = append(positions, pos)
		}
		slices.Sort(positions)
		for _, pos := range positions {
			fix := w.issues[pos]
			textEdits := make([]analysis.TextEdit, 0, len(fix.fixRanges))
			for _, f := range fix.fixRanges {
				textEdits = append(textEdits, analysis.TextEdit{Pos: f.fixRangeStart, End: f.fixRangeEnd, NewText: f.fix})
			}
			pass.Report(analysis.Diagnostic{
				Pos:            pos,
				Category:       "whitespace",
				Message:        fix.message,
				SuggestedFixes: []analysis.SuggestedFix{{TextEdits: textEdits}},
			})
		}
	}
	return nil
}

func filename(fset *token.FileSet, file *ast.File) string {
	name := fset.PositionFor(file.Pos(), true).Filename
	if !strings.HasSuffix(name, ".go") {
		return fset.PositionFor(file.Pos(), false).Filename
	}
	return name
}
