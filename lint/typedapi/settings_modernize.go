package typedapi

// ModernizeSettings are the linters.settings.modernize keys of golangci-lint that the hosted modernize reads.
type ModernizeSettings struct {
	Disable []string `json:"disable"`
}
