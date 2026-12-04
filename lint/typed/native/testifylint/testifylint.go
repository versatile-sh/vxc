// Package testifylint ports github.com/Antonboom/testifylint checker by checker.
// Configure answers with the hosted analyzer while an enabled checker is unported.
package testifylint

import (
	"go/ast"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

const linterName = "testifylint"

type checkerMeta struct {
	name             string
	enabledByDefault bool
}

var registry = []checkerMeta{
	{"float-compare", true},
	{"bool-compare", true},
	{"empty", true},
	{"negative-positive", true},
	{"compares", true},
	{"contains", true},
	{"error-nil", true},
	{"nil-compare", true},
	{"error-is-as", true},
	{"encoded-compare", true},
	{"expected-actual", true},
	{"len", true},
	{"equal-values", true},
	{"regexp", true},
	{"suite-extra-assert-call", true},
	{"suite-dont-use-pkg", true},
	{"useless-assert", true},
	{"formatter", true},
	{"blank-import", true},
	{"go-require", true},
	{"require-error", true},
	{"suite-broken-parallel", true},
	{"suite-method-signature", true},
	{"suite-subtest-run", true},
	{"suite-thelper", false},
}

var ported = map[string]func(s typedapi.TestifylintSettings) Checker{
	"bool-compare": func(s typedapi.TestifylintSettings) Checker {
		return boolCompare{ignoreCustomTypes: s.BoolCompare.IgnoreCustomTypes}
	},
}

// Analyzer is the default testifylint analyzer.
var Analyzer = mustConfigure()

func mustConfigure() *analysis.Analyzer {
	a, err := Configure(nil)
	if err != nil {
		panic(err)
	}
	return a
}

// Configure builds the analyzer for the linter settings m.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := decode(m)
	if err != nil {
		return hosted(m)
	}
	enabled := enabledCheckers(s)
	for _, name := range enabled {
		if _, ok := ported[name]; !ok {
			return hosted(m)
		}
	}
	return build(s, enabled), nil
}

func hosted(m map[string]any) (*analysis.Analyzer, error) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == linterName })
	if len(m) == 0 {
		a := *host.Linters[i].Analyzer
		return &a, nil
	}
	return host.Linters[i].Configure(m)
}

func enabledCheckers(s typedapi.TestifylintSettings) []string {
	set := map[string]bool{}
	switch {
	case s.EnableAll:
		for _, c := range registry {
			set[c.name] = true
		}
	case !s.DisableAll:
		for _, c := range registry {
			set[c.name] = c.enabledByDefault
		}
	}
	for _, e := range s.Enable {
		for _, n := range strings.Split(e, ",") {
			if n = strings.TrimSpace(n); n != "" {
				set[n] = true
			}
		}
	}
	for _, d := range s.Disable {
		for _, n := range strings.Split(d, ",") {
			delete(set, strings.TrimSpace(n))
		}
	}
	out := make([]string, 0, len(set))
	for _, c := range registry {
		if set[c.name] {
			out = append(out, c.name)
		}
		delete(set, c.name)
	}
	for n, on := range set {
		if on {
			out = append(out, n)
		}
	}
	return out
}

func build(s typedapi.TestifylintSettings, enabled []string) *analysis.Analyzer {
	var regular []RegularChecker
	for _, name := range enabled {
		if c, ok := ported[name](s).(RegularChecker); ok {
			regular = append(regular, c)
		}
	}
	return &analysis.Analyzer{
		Name:     linterName,
		Doc:      "Checks usage of github.com/stretchr/testify.",
		URL:      "https://github.com/antonboom/testifylint",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
			if !ok {
				return nil, nil
			}
			insp.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(node ast.Node) {
				call := newCallMeta(pass, node.(*ast.CallExpr))
				if call == nil {
					return
				}
				for _, c := range regular {
					if d := c.Check(pass, call); d != nil {
						pass.Report(*d)
						return
					}
				}
			})
			return nil, nil
		},
	}
}

func decode(m map[string]any) (typedapi.TestifylintSettings, error) {
	return typedapi.DecodeSettings[typedapi.TestifylintSettings](linterName, m)
}
