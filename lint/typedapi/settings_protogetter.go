package typedapi

// ProtogetterSettings are the linters.settings.protogetter keys of golangci-lint that the hosted protogetter reads.
type ProtogetterSettings struct {
	SkipGeneratedBy         []string `json:"skip-generated-by"`
	SkipFiles               []string `json:"skip-files"`
	SkipAnyGenerated        bool     `json:"skip-any-generated"`
	ReplaceFirstArgInAppend bool     `json:"replace-first-arg-in-append"`
}
