package typedapi

// NestifSettings are the linters.settings.nestif keys of golangci-lint that the hosted nestif reads.
type NestifSettings struct {
	MinComplexity *int `json:"min-complexity"`
}
