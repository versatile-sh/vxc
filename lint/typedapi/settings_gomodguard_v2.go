package typedapi

// GomodguardV2Settings are the linters.settings.gomodguard_v2 keys of golangci-lint that the hosted gomodguard_v2 reads.
type GomodguardV2Settings struct {
	Allowed                []GomodguardV2Allowed `json:"allowed"`
	Blocked                []GomodguardV2Blocked `json:"blocked"`
	LocalReplaceDirectives bool                  `json:"local-replace-directives"`
}

// GomodguardV2Allowed is one linters.settings.gomodguard_v2.allowed rule.
type GomodguardV2Allowed struct {
	Module    string `json:"module"`
	Version   string `json:"version"`
	MatchType string `json:"match-type"`
}

// GomodguardV2Blocked is one linters.settings.gomodguard_v2.blocked rule.
type GomodguardV2Blocked struct {
	Module          string   `json:"module"`
	Version         string   `json:"version"`
	MatchType       string   `json:"match-type"`
	Recommendations []string `json:"recommendations"`
	Reason          string   `json:"reason"`
}
