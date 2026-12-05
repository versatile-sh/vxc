package unqueryvet

import (
	"regexp"

	"github.com/versatile-sh/vxc/lint/typed/native/unqueryvet/internal/sqlbuilders"
)

type ruleSeverity map[string]string

type unqueryvetSettings struct {
	allowedPatterns              []string
	compiledAllowed              []*regexp.Regexp
	ignoredFunctions             []string
	ignoredFiles                 []string
	rules                        ruleSeverity
	checkAliasedWildcard         bool
	checkStringConcat            bool
	checkFormatStrings           bool
	checkSubqueries              bool
	n1DetectionEnabled           bool
	sqlInjectionDetectionEnabled bool
	txLeakDetectionEnabled       bool
	builders                     *sqlbuilders.Registry
	typesInfo                    bool
}

func defaultSettings() unqueryvetSettings {
	return unqueryvetSettings{
		checkAliasedWildcard:         true,
		checkStringConcat:            true,
		checkFormatStrings:           true,
		checkSubqueries:              true,
		n1DetectionEnabled:           true,
		sqlInjectionDetectionEnabled: true,
		txLeakDetectionEnabled:       true,
		allowedPatterns: []string{
			`(?i)COUNT\(\s*\*\s*\)`,
			`(?i)MAX\(\s*\*\s*\)`,
			`(?i)MIN\(\s*\*\s*\)`,
			`(?i)SELECT \* FROM information_schema\..*`,
			`(?i)SELECT \* FROM pg_catalog\..*`,
			`(?i)SELECT \* FROM sys\..*`,
		},
		ignoredFunctions: []string{},
		ignoredFiles:     []string{},
		rules: ruleSeverity{
			"select-star":   "warning",
			"n1-queries":    "warning",
			"sql-injection": "error",
			"tx-leak":       "warning",
		},
	}
}
