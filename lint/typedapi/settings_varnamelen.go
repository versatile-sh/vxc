package typedapi

// VarnamelenSettings are the linters.settings.varnamelen keys of golangci-lint that the hosted varnamelen reads; a
// max-distance or min-name-length that is not above zero keeps the default of 5 and 3.
type VarnamelenSettings struct {
	MaxDistance        int      `json:"max-distance"`
	MinNameLength      int      `json:"min-name-length"`
	CheckReceiver      bool     `json:"check-receiver"`
	CheckReturn        bool     `json:"check-return"`
	CheckTypeParam     bool     `json:"check-type-param"`
	IgnoreNames        []string `json:"ignore-names"`
	IgnoreTypeAssertOk bool     `json:"ignore-type-assert-ok"`
	IgnoreMapIndexOk   bool     `json:"ignore-map-index-ok"`
	IgnoreChanRecvOk   bool     `json:"ignore-chan-recv-ok"`
	IgnoreDecls        []string `json:"ignore-decls"`
}
