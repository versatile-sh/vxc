package typedapi

// NlreturnSettings are the linters.settings.nlreturn keys of golangci-lint that the hosted nlreturn reads.
type NlreturnSettings struct {
	BlockSize LooseInt `json:"block-size"`
}
