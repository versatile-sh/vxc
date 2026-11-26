package typedapi

// AsasalintSettings are the linters.settings.asasalint keys of golangci-lint that the hosted asasalint reads; nil
// use-builtin-exclusions keeps golangci-lint's default, true.
type AsasalintSettings struct {
	Exclude              []string `json:"exclude"`
	UseBuiltinExclusions *bool    `json:"use-builtin-exclusions"`
}
