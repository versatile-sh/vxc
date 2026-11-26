package typedapi

import (
	"fmt"
	"slices"
)

// GodoclintSettings are the linters.settings.godoclint keys of golangci-lint that the hosted godoclint reads.
type GodoclintSettings struct {
	Default string           `json:"default"`
	Enable  []string         `json:"enable"`
	Disable []string         `json:"disable"`
	Options GodoclintOptions `json:"options"`
}

// GodoclintOptions are the linters.settings.godoclint.options entries; nil keeps the rule default.
type GodoclintOptions struct {
	MaxLen struct {
		Length *uint `json:"length"`
	} `json:"max-len"`
	RequireDoc struct {
		IgnoreExported   *bool `json:"ignore-exported"`
		IgnoreUnexported *bool `json:"ignore-unexported"`
	} `json:"require-doc"`
	StartWithName struct {
		IncludeUnexported *bool `json:"include-unexported"`
	} `json:"start-with-name"`
}

// GodoclintRules are the rule names godoclint accepts in enable and disable.
var GodoclintRules = []string{"pkg-doc", "single-pkg-doc", "require-pkg-doc", "start-with-name", "require-doc", "deprecated", "max-len", "no-unused-link", "require-stdlib-doclink"}

// Check rejects a default set or a rule name outside the documented enums.
func (s GodoclintSettings) Check() error {
	if s.Default != "" && !slices.Contains([]string{"all", "basic", "none"}, s.Default) {
		return fmt.Errorf("godoclint settings: default %q must be all, basic or none", s.Default)
	}
	for _, r := range slices.Concat(s.Enable, s.Disable) {
		if !slices.Contains(GodoclintRules, r) {
			return fmt.Errorf("godoclint settings: unknown rule %q", r)
		}
	}
	return nil
}
