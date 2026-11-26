package typedapi

// GoconstSettings are the linters.settings.goconst keys of golangci-lint that the hosted goconst reads; nil keeps
// golangci-lint's default: 3 for min-len, min-occurrences, min and max, true for match-constant and ignore-calls.
type GoconstSettings struct {
	MinLen               *int     `json:"min-len"`
	MinOccurrences       *int     `json:"min-occurrences"`
	MatchConstant        *bool    `json:"match-constant"`
	Numbers              bool     `json:"numbers"`
	Min                  *int     `json:"min"`
	Max                  *int     `json:"max"`
	IgnoreCalls          *bool    `json:"ignore-calls"`
	ExcludeTypes         []string `json:"exclude-types"`
	IgnoreStringValues   []string `json:"ignore-string-values"`
	IgnoreStrings        string   `json:"ignore-strings"`
	FindDuplicates       bool     `json:"find-duplicates"`
	EvalConstExpressions bool     `json:"eval-const-expressions"`
	IgnoreTests          bool     `json:"ignore-tests"`
	IgnoreFunctions      []string `json:"ignore-functions"`
	IgnoreMapKeys        bool     `json:"ignore-map-keys"`
}
