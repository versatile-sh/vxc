package typedapi

// UnqueryvetSQLBuilders are the linters.settings.unqueryvet.sql-builders keys; golangci-lint 2.15.0 reads them and acts
// on none.
type UnqueryvetSQLBuilders struct {
	Squirrel  bool `json:"squirrel"`
	GORM      bool `json:"gorm"`
	SQLx      bool `json:"sqlx"`
	Ent       bool `json:"ent"`
	PGX       bool `json:"pgx"`
	Bun       bool `json:"bun"`
	SQLBoiler bool `json:"sqlboiler"`
	Jet       bool `json:"jet"`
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

// UnqueryvetSettings are the linters.settings.unqueryvet keys that the hosted unqueryvet reads; the check-aliased-wildcard,
// check-string-concat, check-format-strings and check-subqueries keys default to true, the others are read and ignored.
type UnqueryvetSettings struct {
	CheckSQLBuilders     bool                   `json:"check-sql-builders"`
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
}
