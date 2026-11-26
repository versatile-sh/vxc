package host

import (
	"sync"

	"github.com/timonwong/loggercheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var loggercheckMu sync.Mutex

func loggercheckLinter() Linter {
	build := func(s typedapi.LoggercheckSettings) (*analysis.Analyzer, error) {
		var off []string
		for _, l := range []struct {
			name string
			on   bool
		}{{"kitlog", s.Kitlog}, {"klog", s.Klog}, {"logr", s.Logr}, {"slog", s.Slog}, {"zap", s.Zap}} {
			if !l.on {
				off = append(off, l.name)
			}
		}
		opts := []loggercheck.Option{
			loggercheck.WithDisable(off), loggercheck.WithRules(s.Rules),
			loggercheck.WithRequireStringKey(s.RequireStringKey), loggercheck.WithNoPrintfLike(s.NoPrintfLike),
		}
		return &analysis.Analyzer{
			Name:     "loggercheck",
			Doc:      loggercheck.Doc,
			Requires: []*analysis.Analyzer{inspect.Analyzer},
			Run: func(pass *analysis.Pass) (any, error) {
				loggercheckMu.Lock()
				defer loggercheckMu.Unlock()
				return loggercheck.NewAnalyzer(opts...).Run(pass)
			},
		}, nil
	}
	return looseLinter("loggercheck", defaultOf("loggercheck", typedapi.DecodeLoggercheck, build), typedapi.DecodeLoggercheck, build)
}
