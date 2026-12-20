package typedapi

// ExhaustiveSettings are the linters.settings.exhaustive keys that the hosted exhaustive reads, with the four old names
// golangci-lint 2.16.0 still reads (explicit-exhaustive-switch/-map, ignore-enum-members/-types).
type ExhaustiveSettings struct {
	Check                      []string `json:"check"`
	DefaultSignifiesExhaustive bool     `json:"default-signifies-exhaustive"`
	DefaultCaseRequired        bool     `json:"default-case-required"`
	CaseNilRequired            bool     `json:"case-nil-required"`
	OnlyIotaConstants          bool     `json:"only-iota-constants"`
	DisregardConstantsBitwise  bool     `json:"disregard-constants-bitwise"`
	PackageScopeOnly           bool     `json:"package-scope-only"`
	ExplicitExhaustive         bool     `json:"explicit-exhaustive"`
	IgnoreConstants            []string `json:"ignore-constants"`
	IgnoreTypes                []string `json:"ignore-types"`
	OnlyTypes                  []string `json:"only-types"`
	ExplicitExhaustiveSwitch   bool     `json:"explicit-exhaustive-switch"`
	ExplicitExhaustiveMap      bool     `json:"explicit-exhaustive-map"`
	IgnoreEnumMembers          string   `json:"ignore-enum-members"`
	IgnoreEnumTypes            string   `json:"ignore-enum-types"`
}
