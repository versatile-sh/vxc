package typedapi

// UsestdlibvarsSettings are the linters.settings.usestdlibvars keys of golangci-lint that the hosted usestdlibvars
// reads; nil keeps the default, true for http-method and http-status-code and false for the others.
type UsestdlibvarsSettings struct {
	HTTPMethod         *bool `json:"http-method"`
	HTTPStatusCode     *bool `json:"http-status-code"`
	TimeDateMonth      bool  `json:"time-date-month"`
	TimeWeekday        bool  `json:"time-weekday"`
	TimeMonth          bool  `json:"time-month"`
	TimeLayout         bool  `json:"time-layout"`
	CryptoHash         bool  `json:"crypto-hash"`
	DefaultRPCPath     bool  `json:"default-rpc-path"`
	SQLIsolationLevel  bool  `json:"sql-isolation-level"`
	TLSSignatureScheme bool  `json:"tls-signature-scheme"`
	ConstantKind       bool  `json:"constant-kind"`
}
