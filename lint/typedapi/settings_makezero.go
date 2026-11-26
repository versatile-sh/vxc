package typedapi

// MakezeroSettings are the linters.settings.makezero keys of golangci-lint that the hosted makezero reads.
type MakezeroSettings struct {
	Always bool `json:"always"`
}
