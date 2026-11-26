package typedapi

// IreturnSettings are the linters.settings.ireturn keys of golangci-lint that the hosted ireturn reads; setting both
// allow and reject is an error.
type IreturnSettings struct {
	Allow  []string `json:"allow"`
	Reject []string `json:"reject"`
}
