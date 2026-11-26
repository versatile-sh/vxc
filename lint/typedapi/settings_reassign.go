package typedapi

// ReassignSettings are the linters.settings.reassign keys of golangci-lint that the hosted reassign reads; nil keeps
// golangci-lint's default, EOF and Err.*.
type ReassignSettings struct {
	Patterns []string `json:"patterns"`
}
