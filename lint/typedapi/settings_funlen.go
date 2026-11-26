package typedapi

// FunlenSettings are the linters.settings.funlen keys of golangci-lint that the hosted funlen reads; nil keeps the default.
type FunlenSettings struct {
	Lines          *int  `json:"lines"`
	Statements     *int  `json:"statements"`
	IgnoreComments *bool `json:"ignore-comments"`
}
