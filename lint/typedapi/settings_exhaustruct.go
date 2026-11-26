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
