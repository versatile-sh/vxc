package typedapi

// ErrorlintAllowed is one allowed-errors or allowed-errors-wildcard entry of linters.settings.errorlint.
type ErrorlintAllowed struct {
	Err string `json:"err"`
	Fun string `json:"fun"`
}

// ErrorlintSettings are the linters.settings.errorlint keys of golangci-lint that the hosted errorlint reads; nil keeps
// the default, true.
type ErrorlintSettings struct {
	Errorf                *bool              `json:"errorf"`
	ErrorfMulti           *bool              `json:"errorf-multi"`
	Asserts               *bool              `json:"asserts"`
	Comparison            *bool              `json:"comparison"`
	AllowedErrors         []ErrorlintAllowed `json:"allowed-errors"`
	AllowedErrorsWildcard []ErrorlintAllowed `json:"allowed-errors-wildcard"`
}
