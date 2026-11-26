package typedapi

// PredeclaredSettings are the linters.settings.predeclared keys of golangci-lint that the hosted predeclared reads.
type PredeclaredSettings struct {
	Ignore        []string `json:"ignore"`
	QualifiedName bool     `json:"qualified-name"`
	Mode          []string `json:"mode"`
}
