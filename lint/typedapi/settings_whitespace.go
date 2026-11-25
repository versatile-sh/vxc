package typedapi

// WhitespaceSettings are the linters.settings.whitespace keys of golangci-lint that the hosted whitespace reads.
type WhitespaceSettings struct {
	MultiIf   bool `json:"multi-if"`
	MultiFunc bool `json:"multi-func"`
}
