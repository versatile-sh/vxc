package typedapi

// GinkgolinterSettings are the linters.settings.ginkgolinter keys of golangci-lint that the hosted ginkgolinter reads.
type GinkgolinterSettings struct {
	SuppressLen               bool
	SuppressNil               bool
	SuppressErr               bool
	SuppressCompare           bool
	SuppressAsync             bool
	SuppressTypeCompare       bool
	ForbidFocus               bool
	AllowHaveLenZero          bool
	ForceExpectTo             bool
	ValidateAsyncIntervals    bool
	ForbidSpecPollution       bool
	ForceSucceed              bool
	ForceAssertionDescription bool
	ForceToNot                bool
}

// UnmarshalJSON reads the settings as golangci-lint does: a number or a ParseBool string is a bool, null keeps the default.
func (s *GinkgolinterSettings) UnmarshalJSON(raw []byte) error {
	l, err := readLenient("ginkgolinter", raw, "suppress-len-assertion", "suppress-nil-assertion", "suppress-err-assertion",
		"suppress-compare-assertion", "suppress-async-assertion", "suppress-type-compare-assertion", "forbid-focus-container",
		"allow-havelen-zero", "force-expect-to", "validate-async-intervals", "forbid-spec-pollution", "force-succeed",
		"force-assertion-description", "force-tonot")
	if err != nil {
		return err
	}
	*s = GinkgolinterSettings{}
	return l.flags(false, map[string]*bool{
		"suppress-len-assertion":          &s.SuppressLen,
		"suppress-nil-assertion":          &s.SuppressNil,
		"suppress-err-assertion":          &s.SuppressErr,
		"suppress-compare-assertion":      &s.SuppressCompare,
		"suppress-async-assertion":        &s.SuppressAsync,
		"suppress-type-compare-assertion": &s.SuppressTypeCompare,
		"forbid-focus-container":          &s.ForbidFocus,
		"allow-havelen-zero":              &s.AllowHaveLenZero,
		"force-expect-to":                 &s.ForceExpectTo,
		"validate-async-intervals":        &s.ValidateAsyncIntervals,
		"forbid-spec-pollution":           &s.ForbidSpecPollution,
		"force-succeed":                   &s.ForceSucceed,
		"force-assertion-description":     &s.ForceAssertionDescription,
		"force-tonot":                     &s.ForceToNot,
	})
}
