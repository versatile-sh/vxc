package typedapi

// GocycloSettings are the linters.settings.gocyclo keys of golangci-lint that the hosted gocyclo reads; nil keeps
// golangci-lint's default of 30.
type GocycloSettings struct {
	MinComplexity *int `json:"min-complexity"`
}
