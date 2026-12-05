package host

import (
	"github.com/MirrexOne/unqueryvet"
	"github.com/MirrexOne/unqueryvet/pkg/config"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func unqueryvetLinter(s typedapi.UnqueryvetSettings) *analysis.Analyzer {
	c := config.DefaultSettings()
	c.CheckAliasedWildcard = boolOr(s.CheckAliasedWildcard, true)
	c.CheckStringConcat = boolOr(s.CheckStringConcat, true)
	c.CheckFormatStrings = boolOr(s.CheckFormatStrings, true)
	c.CheckSubqueries = boolOr(s.CheckSubqueries, true)
	c.N1DetectionEnabled = s.CheckN1
	c.SQLInjectionDetectionEnabled = s.CheckSQLInjection
	c.TxLeakDetectionEnabled = s.CheckTxLeaks
	if len(s.AllowedPatterns) > 0 {
		c.AllowedPatterns = s.AllowedPatterns
	}
	c.IgnoredFunctions = s.IgnoredFunctions
	c.CheckSQLBuilders = boolOr(s.CheckSQLBuilders, true)
	b := s.SQLBuilders
	c.SQLBuilders = config.SQLBuildersConfig{
		Squirrel:  boolOr(b.Squirrel, true),
		GORM:      boolOr(b.GORM, true),
		SQLx:      boolOr(b.SQLx, true),
		Ent:       boolOr(b.Ent, true),
		PGX:       boolOr(b.PGX, true),
		Bun:       boolOr(b.Bun, true),
		SQLBoiler: boolOr(b.SQLBoiler, true),
		Jet:       boolOr(b.Jet, true),
	}
	a := unqueryvet.NewWithConfig(&c)
	if !boolOr(s.TypesInfo, true) {
		run := a.Run
		a.Run = func(pass *analysis.Pass) (any, error) {
			syntax := *pass
			syntax.TypesInfo = nil
			return run(&syntax)
		}
	}
	return a
}

func boolOr(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}
