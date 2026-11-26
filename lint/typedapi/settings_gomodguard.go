package typedapi

// GomodguardSettings are the linters.settings.gomodguard keys of golangci-lint that the hosted gomodguard reads.
type GomodguardSettings struct {
	Allowed GomodguardAllowed `json:"allowed"`
	Blocked GomodguardBlocked `json:"blocked"`
}

// GomodguardAllowed is linters.settings.gomodguard.allowed.
type GomodguardAllowed struct {
	Modules []string `json:"modules"`
	Domains []string `json:"domains"`
}

// GomodguardBlocked is linters.settings.gomodguard.blocked; each list entry maps one module name to its rule.
type GomodguardBlocked struct {
	Modules                []map[string]GomodguardModule  `json:"modules"`
	Versions               []map[string]GomodguardVersion `json:"versions"`
	LocalReplaceDirectives bool                           `json:"local-replace-directives"`
}

// GomodguardModule is one linters.settings.gomodguard.blocked.modules rule.
type GomodguardModule struct {
	Recommendations []string `json:"recommendations"`
	Reason          string   `json:"reason"`
}

// GomodguardVersion is one linters.settings.gomodguard.blocked.versions rule.
type GomodguardVersion struct {
	Version string `json:"version"`
	Reason  string `json:"reason"`
}
