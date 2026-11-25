package typedapi

// NakedretSettings are the linters.settings.nakedret keys of golangci-lint that the hosted nakedret reads; nil keeps
// golangci-lint's default of 30.
type NakedretSettings struct {
	MaxFuncLines *uint `json:"max-func-lines"`
}
