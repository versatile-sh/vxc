package typedapi

// UnqueryvetSQLBuilders are the linters.settings.unqueryvet.sql-builders keys; each builder checker is on unless set to
// false, as in golangci-lint 2.15.0.
type UnqueryvetSQLBuilders struct {
	Squirrel  *bool `json:"squirrel"`
	GORM      *bool `json:"gorm"`
	SQLx      *bool `json:"sqlx"`
	Ent       *bool `json:"ent"`
	PGX       *bool `json:"pgx"`
	Bun       *bool `json:"bun"`
	SQLBoiler *bool `json:"sqlboiler"`
	Jet       *bool `json:"jet"`
}

// UnqueryvetCustomRule is one linters.settings.unqueryvet.custom-rules entry.
type UnqueryvetCustomRule struct {
	ID       string   `json:"id"`
	Pattern  string   `json:"pattern"`
	Patterns []string `json:"patterns"`
	When     string   `json:"when"`
	Message  string   `json:"message"`
	Action   string   `json:"action"`
}

// UnqueryvetTypesInfo is the key the migration writes when golangci-lint would run unqueryvet without type information:
// golangci-lint loads unqueryvet in syntax mode and gives it types only when another enabled linter loads them.
const UnqueryvetTypesInfo = "vxc-types-info"

// UnqueryvetSettings are the linters.settings.unqueryvet keys; the check-* keys that golangci-lint turns on default to
// true, and TypesInfo, absent or true, gives the analyzer the type information its SQL builder checks need.
type UnqueryvetSettings struct {
	CheckSQLBuilders     *bool                  `json:"check-sql-builders"`
	AllowedPatterns      []string               `json:"allowed-patterns"`
	IgnoredFunctions     []string               `json:"ignored-functions"`
	CheckAliasedWildcard *bool                  `json:"check-aliased-wildcard"`
	CheckStringConcat    *bool                  `json:"check-string-concat"`
	CheckFormatStrings   *bool                  `json:"check-format-strings"`
	CheckStringBuilder   bool                   `json:"check-string-builder"`
	CheckSubqueries      *bool                  `json:"check-subqueries"`
	CheckN1              bool                   `json:"check-n1"`
	CheckSQLInjection    bool                   `json:"check-sql-injection"`
	CheckTxLeaks         bool                   `json:"check-tx-leaks"`
	SQLBuilders          UnqueryvetSQLBuilders  `json:"sql-builders"`
	Allow                []string               `json:"allow"`
	CustomRules          []UnqueryvetCustomRule `json:"custom-rules"`
	TypesInfo            *bool                  `json:"vxc-types-info"`
}
