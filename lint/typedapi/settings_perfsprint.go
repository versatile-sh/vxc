package typedapi

// PerfsprintSettings are the linters.settings.perfsprint keys of golangci-lint that the hosted perfsprint reads; nil
// keeps golangci-lint's default, true for every key but err-error and loop-other-ops.
type PerfsprintSettings struct {
	IntegerFormat *bool `json:"integer-format"`
	IntConversion *bool `json:"int-conversion"`
	ErrorFormat   *bool `json:"error-format"`
	ErrError      bool  `json:"err-error"`
	Errorf        *bool `json:"errorf"`
	StringFormat  *bool `json:"string-format"`
	Sprintf1      *bool `json:"sprintf1"`
	Strconcat     *bool `json:"strconcat"`
	BoolFormat    *bool `json:"bool-format"`
	HexFormat     *bool `json:"hex-format"`
	ConcatLoop    *bool `json:"concat-loop"`
	LoopOtherOps  bool  `json:"loop-other-ops"`
}
