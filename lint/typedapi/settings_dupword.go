package typedapi

// DupwordSettings are the linters.settings.dupword keys of golangci-lint that the hosted dupword reads.
type DupwordSettings struct {
	Keywords       []string
	Ignore         []string
	CommentsOnly   bool
	SkipRawStrings bool
}

// UnmarshalJSON reads the settings as golangci-lint does: a scalar is a list, a number or a ParseBool string is a
// bool, null keeps the default.
func (s *DupwordSettings) UnmarshalJSON(raw []byte) error {
	l, err := readLenient("dupword", raw, "keywords", "ignore", "comments-only", "skip-raw-strings")
	if err != nil {
		return err
	}
	*s = DupwordSettings{}
	if s.Keywords, err = l.strings("keywords"); err != nil {
		return err
	}
	if s.Ignore, err = l.strings("ignore"); err != nil {
		return err
	}
	if s.CommentsOnly, err = l.flag("comments-only", false); err != nil {
		return err
	}
	s.SkipRawStrings, err = l.flag("skip-raw-strings", false)
	return err
}
