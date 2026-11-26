package typedapi

// InamedparamSettings are the linters.settings.inamedparam keys of golangci-lint that the hosted inamedparam reads.
type InamedparamSettings struct {
	SkipSingleParam bool
}

// UnmarshalJSON reads the settings as golangci-lint does: a number or a ParseBool string is a bool, null keeps the default.
func (s *InamedparamSettings) UnmarshalJSON(raw []byte) error {
	l, err := readLenient("inamedparam", raw, "skip-single-param")
	if err != nil {
		return err
	}
	*s = InamedparamSettings{}
	s.SkipSingleParam, err = l.flag("skip-single-param", false)
	return err
}
