package typedapi

// ParalleltestSettings are the linters.settings.paralleltest keys of golangci-lint that the hosted paralleltest reads;
// the loop variable check follows the module's Go version.
type ParalleltestSettings struct {
	IgnoreMissing         bool `json:"ignore-missing"`
	IgnoreMissingSubtests bool `json:"ignore-missing-subtests"`
	CheckCleanup          bool `json:"check-cleanup"`
}
