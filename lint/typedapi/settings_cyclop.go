package typedapi

// CyclopSettings are the linters.settings.cyclop keys of golangci-lint that the hosted cyclop reads; nil keeps the default.
type CyclopSettings struct {
	MaxComplexity  *int     `json:"max-complexity"`
	PackageAverage *float64 `json:"package-average"`
}
