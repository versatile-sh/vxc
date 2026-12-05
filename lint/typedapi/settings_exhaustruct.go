package typedapi

// ExhaustructSettings are the linters.settings.exhaustruct keys of golangci-lint 2.15.0 (the deprecated v4 linter) that
// the hosted exhaustruct reads.
type ExhaustructSettings struct {
	Include                []string `json:"include"`
	Exclude                []string `json:"exclude"`
	AllowEmpty             bool     `json:"allow-empty"`
	AllowEmptyRx           []string `json:"allow-empty-rx"`
	AllowEmptyReturns      bool     `json:"allow-empty-returns"`
	AllowEmptyDeclarations bool     `json:"allow-empty-declarations"`
}

// ExhaustructV5Settings are the linters.settings.exhaustruct_v5 keys of golangci-lint 2.15.0, each the v5 analyzer
// option of the same meaning.
type ExhaustructV5Settings struct {
	EnforcePatterns            []string `json:"enforce-patterns"`
	IgnorePatterns             []string `json:"ignore-patterns"`
	OptionalPatterns           []string `json:"optional-patterns"`
	AllowEmpty                 bool     `json:"allow-empty"`
	AllowEmptyPatterns         []string `json:"allow-empty-patterns"`
	AllowEmptyReturns          bool     `json:"allow-empty-returns"`
	AllowEmptyDeclarations     bool     `json:"allow-empty-declarations"`
	AllowEmptyBlankAssignments bool     `json:"allow-empty-blank-assignments"`
	ExplicitMode               bool     `json:"explicit-mode"`
}
