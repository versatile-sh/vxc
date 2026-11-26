package typedapi

// MaintidxSettings are the linters.settings.maintidx keys of golangci-lint that the hosted maintidx reads.
type MaintidxSettings struct {
	Under *int `json:"under"`
}
