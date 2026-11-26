package typedapi

// FatcontextSettings are the linters.settings.fatcontext keys of golangci-lint that the hosted fatcontext reads; nil
// keeps golangci-lint's default, true for check-loops and check-function-literals.
type FatcontextSettings struct {
	CheckStructPointers   bool  `json:"check-struct-pointers"`
	CheckLoops            *bool `json:"check-loops"`
	CheckFunctionLiterals *bool `json:"check-function-literals"`
}
