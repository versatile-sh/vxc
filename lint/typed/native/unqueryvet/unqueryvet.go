// Package unqueryvet is the unqueryvet analyzer of github.com/MirrexOne/unqueryvet v1.5.4, owned by vxc: it reports SELECT *,
// concatenated and formatted SQL, SELECT * through the SQL builders, N+1 queries, SQL injection and transactions that leak, with golangci-lint's unqueryvet settings.
package unqueryvet

import (
	"regexp"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/versatile-sh/vxc/lint/typed/native/unqueryvet/internal/sqlbuilders"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports what the hosted unqueryvet reports with empty settings.
var Analyzer = New(typedapi.UnqueryvetSettings{})

// New returns the analyzer with golangci-lint's unqueryvet settings applied over the defaults.
func New(s typedapi.UnqueryvetSettings) *analysis.Analyzer {
	config := sync.OnceValue(func() *unqueryvetSettings {
		c := defaultSettings()
		c.checkAliasedWildcard = boolOr(s.CheckAliasedWildcard, true)
		c.checkStringConcat = boolOr(s.CheckStringConcat, true)
		c.checkFormatStrings = boolOr(s.CheckFormatStrings, true)
		c.checkSubqueries = boolOr(s.CheckSubqueries, true)
		c.n1DetectionEnabled = s.CheckN1
		c.sqlInjectionDetectionEnabled = s.CheckSQLInjection
		c.txLeakDetectionEnabled = s.CheckTxLeaks
		if len(s.AllowedPatterns) > 0 {
			c.allowedPatterns = s.AllowedPatterns
		}
		c.ignoredFunctions = s.IgnoredFunctions
		c.compiledAllowed = compileAllowed(c.allowedPatterns)
		c.typesInfo = boolOr(s.TypesInfo, true)
		if boolOr(s.CheckSQLBuilders, true) {
			b := s.SQLBuilders
			c.builders = sqlbuilders.NewRegistry(&sqlbuilders.Config{
				Squirrel:  boolOr(b.Squirrel, true),
				GORM:      boolOr(b.GORM, true),
				SQLx:      boolOr(b.SQLx, true),
				Ent:       boolOr(b.Ent, true),
				PGX:       boolOr(b.PGX, true),
				Bun:       boolOr(b.Bun, true),
				SQLBoiler: boolOr(b.SQLBoiler, true),
				Jet:       boolOr(b.Jet, true),
			})
		}
		return &c
	})
	return &analysis.Analyzer{
		Name: "unqueryvet",
		Doc:  "detects SELECT * in SQL queries and SQL builders, preventing performance issues and encouraging explicit column selection",
		Run: func(pass *analysis.Pass) (any, error) {
			c := config()
			if !c.typesInfo {
				syntax := *pass
				syntax.TypesInfo = nil
				pass = &syntax
			}
			return runWithConfig(pass, c)
		},
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

// Configure builds the analyzer from the linters.settings.unqueryvet entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.UnqueryvetSettings]("unqueryvet", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

func compileAllowed(patterns []string) []*regexp.Regexp {
	var out []*regexp.Regexp
	for _, p := range patterns {
		if re, err := regexp.Compile(p); err == nil {
			out = append(out, re)
		}
	}
	return out
}

func boolOr(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}
