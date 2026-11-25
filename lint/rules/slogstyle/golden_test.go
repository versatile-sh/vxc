package slogstyle_test

import (
	"cmp"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/versatile-sh/vxc/lint/rules/slogstyle"
	"github.com/versatile-sh/vxc/lint/rules/slogstyle/spectest"
)

func caseSettings(t *testing.T, caseDir string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(caseDir, ".golangci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Linters struct {
			Settings map[string]any `yaml:"settings"`
		} `yaml:"linters"`
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	m, _ := cfg.Linters.Settings["sloglint"].(map[string]any)
	return m
}

func runCase(t *testing.T, caseDir string) (stdout string, exit int, stderr string) {
	t.Helper()
	a, err := slogstyle.Configure(caseSettings(t, caseDir))
	if err != nil {
		return "", 3, err.Error()
	}
	tree := spectest.Materialise(t, caseDir)
	cfg := &packages.Config{Mode: packages.LoadSyntax, Dir: tree, Tests: true, Context: t.Context()}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return "", 3, err.Error()
	}
	var errs strings.Builder
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			errs.WriteString(e.Error() + "\n")
		}
	})
	if errs.Len() > 0 {
		return "", 1, errs.String()
	}
	g, err := checker.Analyze([]*analysis.Analyzer{a}, pkgs, &checker.Options{})
	if err != nil {
		return "", 3, err.Error()
	}
	type diag struct {
		pos token.Position
		msg string
	}
	var found []diag
	owner := map[string]*checker.Action{}
	for _, act := range g.Roots {
		for _, d := range act.Diagnostics {
			pos := act.Package.Fset.Position(d.Pos)
			if o, ok := owner[pos.Filename]; ok && o != act {
				continue
			}
			owner[pos.Filename] = act
			found = append(found, diag{pos, d.Message})
		}
	}
	slices.SortStableFunc(found, func(x, y diag) int {
		return cmp.Or(strings.Compare(x.pos.Filename, y.pos.Filename), x.pos.Line-y.pos.Line, x.pos.Column-y.pos.Column)
	})
	var b strings.Builder
	for _, f := range found {
		rel, _ := filepath.Rel(tree, f.pos.Filename)
		fmt.Fprintf(&b, "%s:%d:%d: %s (sloglint)\n", filepath.ToSlash(rel), f.pos.Line, f.pos.Column, f.msg)
	}
	if b.Len() > 0 {
		exit = 1
	}
	return b.String(), exit, ""
}

var analyzerPipeline = map[string]string{
	"115-custom-funcs-x-exp-slog-missing": "an unresolved import is a load error of the whole run (typecheck), not an analyzer outcome",
	"124-generated-lax":                   "exclusions.generated is applied by the runner",
	"125-generated-strict":                "exclusions.generated is applied by the runner",
	"126-nolint":                          "//nolint is applied by the runner",
	"128-tests-false":                     "run.tests is applied by the loader",
	"130-syntax-error":                    "a syntax error is a typecheck report of the runner",
	"131-type-error":                      "a type error is a typecheck report of the runner",
	"132-unresolved-slog":                 "an unresolved import is a typecheck report of the runner",
	"133-not-enabled":                     "linter selection is the runner's",
	"136-ordering":                        "golangci-lint's unstable sort reorders equal positions in one file; this harness keeps emission order",
	"138-line-directive":                  "a //line position without a column is rendered by the runner",
	"139-max-issues":                      "max-same-issues and uniq-by-line are applied by the runner",
	"140-duplicate-same-position":         "max-same-issues and uniq-by-line are applied by the runner",
	"178-type-error-other-package":        "a type error is a typecheck report of the runner",
}

func TestGoldens(t *testing.T) {
	spectest.ScoreParallel(t, specRoot, runCase, analyzerPipeline)
}
