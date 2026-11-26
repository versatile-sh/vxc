package typedapi

// RecvcheckSettings are the linters.settings.recvcheck keys of golangci-lint that the hosted recvcheck reads.
type RecvcheckSettings struct {
	DisableBuiltin bool     `json:"disable-builtin"`
	Exclusions     []string `json:"exclusions"`
}
