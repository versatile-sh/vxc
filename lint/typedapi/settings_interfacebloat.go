package typedapi

// InterfacebloatSettings are the linters.settings.interfacebloat keys of golangci-lint that the hosted interfacebloat reads.
type InterfacebloatSettings struct {
	Max *int `json:"max"`
}
