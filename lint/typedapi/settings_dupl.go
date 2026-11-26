package typedapi

// DuplSettings are the linters.settings.dupl keys of golangci-lint that the hosted dupl reads; nil keeps
// golangci-lint's default of 150 tokens.
type DuplSettings struct {
	Threshold *int `json:"threshold"`
}
