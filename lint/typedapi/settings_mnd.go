package typedapi

// MndSettings are the linters.settings.mnd keys of golangci-lint that the hosted mnd reads; an empty checks keeps all
// six checks.
type MndSettings struct {
	Checks           []string `json:"checks"`
	IgnoredNumbers   []string `json:"ignored-numbers"`
	IgnoredFiles     []string `json:"ignored-files"`
	IgnoredFunctions []string `json:"ignored-functions"`
}
