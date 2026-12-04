// Package loggercheck is the loggercheck linter of github.com/timonwong/loggercheck, owned by vxc: key-value pairs and
// printf-like messages of common logger libraries.
package loggercheck

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports what the hosted loggercheck reports with golangci-lint's default settings.
var Analyzer = New(typedapi.LoggercheckSettings{Kitlog: true, Klog: true, Logr: true, Slog: true, Zap: true})

// New returns the analyzer for the given settings.
func New(s typedapi.LoggercheckSettings) *analysis.Analyzer {
	cfg := config{
		disable:          map[string]bool{},
		requireStringKey: s.RequireStringKey,
		noPrintfLike:     s.NoPrintfLike,
	}
	for _, l := range []struct {
		name string
		on   bool
	}{{"kitlog", s.Kitlog}, {"klog", s.Klog}, {"logr", s.Logr}, {"slog", s.Slog}, {"zap", s.Zap}} {
		if !l.on {
			cfg.disable[l.name] = true
		}
	}
	return &analysis.Analyzer{
		Name:     "loggercheck",
		Doc:      "Checks key value pairs for common logger libraries (kitlog,klog,logr,slog,zap).",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, cfg, s.Rules)
		},
	}
}

// Configure builds the analyzer from a linters.settings.loggercheck entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeLoggercheck(m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

type config struct {
	disable          map[string]bool
	requireStringKey bool
	noPrintfLike     bool
}

func run(pass *analysis.Pass, cfg config, custom []string) (any, error) {
	idx, err := newIndex(custom)
	if err != nil {
		return nil, err
	}
	nl := &nilnessIndex{pass: pass}
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(node ast.Node) {
		call := node.(*ast.CallExpr)
		if pass.TypesInfo.Types[call.Fun].Type == nil {
			return
		}
		checkLoggerArguments(pass, cfg, idx, call, nl)
	})
	return nil, nil
}

type index struct {
	rulesets []ruleset
	byImport map[string][]int
}

func newIndex(custom []string) (index, error) {
	rulesets := append([]ruleset{}, staticRulesets...)
	if len(custom) > 0 {
		extra, err := parseRules(custom)
		if err != nil {
			return index{}, fmt.Errorf("failed to parse rules: %w", err)
		}
		rulesets = append(rulesets, extra...)
	}
	byImport := make(map[string][]int, len(rulesets))
	for i, rs := range rulesets {
		byImport[rs.packageImport] = append(byImport[rs.packageImport], i)
	}
	return index{rulesets: rulesets, byImport: byImport}, nil
}

func (idx index) lookup(cfg config, fn *types.Func) (ruleset, bool) {
	pkg := fn.Pkg()
	if pkg == nil {
		return ruleset{}, false
	}
	for _, i := range idx.byImport[vendorLessPath(pkg.Path())] {
		rs := idx.rulesets[i]
		if cfg.disable[rs.name] || !rs.match(fn) {
			continue
		}
		return rs, true
	}
	return ruleset{}, false
}

func checkLoggerArguments(pass *analysis.Pass, cfg config, idx index, call *ast.CallExpr, nl *nilnessIndex) {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if fn == nil {
		return
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || !sig.Variadic() {
		return
	}
	if call.Ellipsis.IsValid() {
		return
	}
	rs, ok := idx.lookup(cfg, fn)
	if !ok {
		return
	}
	executeChecker(pass, callContext{expr: call, signature: sig, nilness: nl}, checkConfig{
		filter:           rs.filter(),
		requireStringKey: cfg.requireStringKey,
		noPrintfLike:     cfg.noPrintfLike,
		nilStringer:      rs.name == "klog" || rs.name == "logr",
	})
}

func vendorLessPath(path string) string {
	if i := strings.LastIndex(path, "/vendor/"); i >= 0 {
		return path[i+len("/vendor/"):]
	}
	return path
}
