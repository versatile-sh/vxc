package typedapi

// SpancheckSettings are the linters.settings.spancheck keys golangci-lint 2.15.0 reads; no checks means the default.
type SpancheckSettings struct {
	Checks                   []string
	IgnoreCheckSignatures    []string
	ExtraStartSpanSignatures []string
}

// DecodeSpancheck reads a linters.settings.spancheck entry loosely, as golangci-lint does, refusing unknown keys.
func DecodeSpancheck(m map[string]any) (SpancheckSettings, error) {
	d := newLooseDecoder("spancheck", m, "checks", "ignore-check-signatures", "extra-start-span-signatures")
	s := SpancheckSettings{
		Checks:                   d.strings("checks"),
		IgnoreCheckSignatures:    d.strings("ignore-check-signatures"),
		ExtraStartSpanSignatures: d.strings("extra-start-span-signatures"),
	}
	return s, d.err
}
