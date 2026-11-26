package typedapi

// TestpackageSettings are the linters.settings.testpackage keys of golangci-lint that the hosted testpackage reads.
type TestpackageSettings struct {
	SkipRegexp    *string  `json:"skip-regexp"`
	AllowPackages []string `json:"allow-packages"`
}
