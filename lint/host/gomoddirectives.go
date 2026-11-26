package host

import (
	"fmt"
	"go/token"
	"regexp"

	"github.com/ldez/gomoddirectives"
	"github.com/versatile-sh/vxc/lint/typedapi"
	"golang.org/x/tools/go/analysis"
)

func gomoddirectivesLinter(s typedapi.GomoddirectivesSettings) (*analysis.Analyzer, error) {
	opts := gomoddirectives.Options{
		ReplaceAllowAll: s.ReplaceAllowAll, ReplaceAllowList: s.ReplaceAllowList, ReplaceAllowLocal: s.ReplaceLocal,
		ExcludeForbidden: s.ExcludeForbidden, IgnoreForbidden: s.IgnoreForbidden, RetractAllowNoExplanation: s.RetractAllowNoExplanation,
		ToolchainForbidden: s.ToolchainForbidden, ToolForbidden: s.ToolForbidden, GoDebugForbidden: s.GoDebugForbidden,
		CheckModulePath: s.CheckModulePath,
	}
	var err error
	if opts.ToolchainPattern, err = pattern(s.ToolchainPattern, "toolchain"); err != nil {
		return nil, err
	}
	if opts.GoVersionPattern, err = pattern(s.GoVersionPattern, "Go version"); err != nil {
		return nil, err
	}
	return modAnalyzer("gomoddirectives", "reports go.mod directives golangci-lint's gomoddirectives forbids", func(pass *analysis.Pass) error {
		name, src, f, err := goMod(pass)
		if f == nil || err != nil {
			return err
		}
		results := gomoddirectives.AnalyzeFile(f, opts)
		if len(results) == 0 {
			return nil
		}
		last := 0
		for _, r := range results {
			last = max(last, r.Start.Line)
		}
		tf := modTokenFile(pass.Fset, name, src, last)
		for _, r := range results {
			pass.Report(analysis.Diagnostic{Pos: tf.LineStart(r.Start.Line) + token.Pos(r.Start.Column-1), Message: r.Reason})
		}
		return nil
	}), nil
}

func pattern(expr, what string) (*regexp.Regexp, error) {
	if expr == "" {
		return nil, nil
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return nil, fmt.Errorf("invalid %s pattern: %w", what, err)
	}
	return re, nil
}
