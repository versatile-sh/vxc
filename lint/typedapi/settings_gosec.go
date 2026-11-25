package typedapi

// GosecSettings are the linters.settings.gosec keys of golangci-lint that the hosted gosec reads: rules, severity,
// confidence, concurrency and gosec's own config.
type GosecSettings struct {
	Includes    []string       `json:"includes"`
	Excludes    []string       `json:"excludes"`
	Severity    string         `json:"severity"`
	Confidence  string         `json:"confidence"`
	Concurrency int            `json:"concurrency"`
	Config      map[string]any `json:"config"`
}
