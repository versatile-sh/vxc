package typedapi

// PromlinterSettings are the linters.settings.promlinter keys golangci-lint 2.15.0 reads.
type PromlinterSettings struct {
	Strict          bool
	DisabledLinters []string
}

// DecodePromlinter reads a linters.settings.promlinter entry loosely, as golangci-lint does, refusing unknown keys.
func DecodePromlinter(m map[string]any) (PromlinterSettings, error) {
	d := newLooseDecoder("promlinter", m, "strict", "disabled-linters")
	s := PromlinterSettings{Strict: d.bool("strict", false), DisabledLinters: d.strings("disabled-linters")}
	return s, d.err
}
