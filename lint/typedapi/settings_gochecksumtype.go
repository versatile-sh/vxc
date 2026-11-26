package typedapi

// GochecksumtypeSettings are the linters.settings.gochecksumtype keys golangci-lint 2.15.0 reads; a switch's default
// signifies exhaustiveness unless turned off.
type GochecksumtypeSettings struct {
	DefaultSignifiesExhaustive bool
	IncludeSharedInterfaces    bool
}

// DecodeGochecksumtype reads a linters.settings.gochecksumtype entry loosely, as golangci-lint does, refusing unknown keys.
func DecodeGochecksumtype(m map[string]any) (GochecksumtypeSettings, error) {
	d := newLooseDecoder("gochecksumtype", m, "default-signifies-exhaustive", "include-shared-interfaces")
	s := GochecksumtypeSettings{
		DefaultSignifiesExhaustive: d.bool("default-signifies-exhaustive", true),
		IncludeSharedInterfaces:    d.bool("include-shared-interfaces", false),
	}
	return s, d.err
}
