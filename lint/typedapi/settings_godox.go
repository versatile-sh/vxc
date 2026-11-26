package typedapi

// GodoxSettings are the linters.settings.godox keys of golangci-lint that the hosted godox reads.
type GodoxSettings struct {
	Keywords LooseStrings `json:"keywords"`
}
