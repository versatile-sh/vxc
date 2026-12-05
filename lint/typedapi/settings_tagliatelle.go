package typedapi

// TagliatelleSettings are the linters.settings.tagliatelle keys of golangci-lint 2.15.0.
type TagliatelleSettings struct {
	Case TagliatelleCase `json:"case"`
}

// TagliatelleCase is the case block of linters.settings.tagliatelle: the base rules and the per-package overrides.
type TagliatelleCase struct {
	Rules         map[string]string                  `json:"rules"`
	ExtendedRules map[string]TagliatelleExtendedRule `json:"extended-rules"`
	UseFieldName  bool                               `json:"use-field-name"`
	IgnoredFields []string                           `json:"ignored-fields"`
	Overrides     []TagliatelleOverride              `json:"overrides"`
}

// TagliatelleOverride is one entry of linters.settings.tagliatelle.case.overrides, applied to the package pkg.
type TagliatelleOverride struct {
	Rules         map[string]string                  `json:"rules"`
	ExtendedRules map[string]TagliatelleExtendedRule `json:"extended-rules"`
	UseFieldName  bool                               `json:"use-field-name"`
	IgnoredFields []string                           `json:"ignored-fields"`
	Package       string                             `json:"pkg"`
	Ignore        bool                               `json:"ignore"`
}

// TagliatelleExtendedRule is one extended-rules entry: a case with its initialisms.
type TagliatelleExtendedRule struct {
	Case                string          `json:"case"`
	ExtraInitialisms    bool            `json:"extra-initialisms"`
	InitialismOverrides map[string]bool `json:"initialism-overrides"`
}
