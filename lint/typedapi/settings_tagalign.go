package typedapi

// TagalignSettings are the linters.settings.tagalign keys of golangci-lint that the hosted tagalign reads; align and
// sort default to true.
type TagalignSettings struct {
	Align  *LooseBool   `json:"align"`
	Sort   *LooseBool   `json:"sort"`
	Order  LooseStrings `json:"order"`
	Strict LooseBool    `json:"strict"`
}
