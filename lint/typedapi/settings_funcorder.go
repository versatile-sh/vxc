package typedapi

// FuncorderSettings are the linters.settings.funcorder keys of golangci-lint 2.15.0 that the hosted funcorder reads;
// constructor and struct-method default to true.
type FuncorderSettings struct {
	Constructor  *bool `json:"constructor"`
	StructMethod *bool `json:"struct-method"`
	Alphabetical bool  `json:"alphabetical"`
	Function     bool  `json:"function"`
}
