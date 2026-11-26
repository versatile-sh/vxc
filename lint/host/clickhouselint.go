package host

import (
	"github.com/ClickHouse/clickhouse-go-linter/passes/chbatchclose"
	"github.com/ClickHouse/clickhouse-go-linter/passes/chrowserr"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
)

func clickhouselintLinter() Linter {
	subs := []*analysis.Analyzer{chbatchclose.NewAnalyzer(), chrowserr.NewAnalyzer()}
	return named("clickhouselint", &analysis.Analyzer{
		Name:     "clickhouselint",
		Doc:      "reports ClickHouse driver batches not closed and rows whose Err is not checked, with golangci-lint's clickhouselint wording",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			return nil, runSubs(pass, subs)
		},
	})
}
