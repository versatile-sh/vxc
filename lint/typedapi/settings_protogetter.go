package typedapi

// ProtogetterSettings are the linters.settings.protogetter keys of golangci-lint. skip-any-generated has no effect:
// protogetter v1.0.1 registers it as a flag, which resets it to false after golangci-lint 2.15.0 sets it.
type ProtogetterSettings struct {
	SkipGeneratedBy         []string `json:"skip-generated-by"`
	SkipFiles               []string `json:"skip-files"`
	SkipAnyGenerated        bool     `json:"skip-any-generated"`
	ReplaceFirstArgInAppend bool     `json:"replace-first-arg-in-append"`
}
