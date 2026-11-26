package typedapi

// GocognitSettings are the linters.settings.gocognit keys of golangci-lint that the hosted gocognit reads; nil keeps the default.
type GocognitSettings struct {
	MinComplexity *int `json:"min-complexity"`
}
