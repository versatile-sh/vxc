package typedapi

// PreallocSettings are the linters.settings.prealloc keys of golangci-lint that the hosted prealloc reads; nil keeps
// golangci-lint's default, true for simple and range-loops.
type PreallocSettings struct {
	Simple     *bool `json:"simple"`
	RangeLoops *bool `json:"range-loops"`
	ForLoops   bool  `json:"for-loops"`
}
