package typedapi

import (
	"fmt"
	"strconv"
	"strings"
)

// CanonicalheaderSettings are the linters.settings.canonicalheader keys of golangci-lint that the hosted canonicalheader reads.
type CanonicalheaderSettings struct {
	Exclusions           []string
	UseDefaultExclusions bool
}

const canonicalheaderKey = "linters.settings.canonicalheader."

// DecodeCanonicalheader reads a linters.settings.canonicalheader entry loosely, as golangci-lint does: a scalar is a
// list, a number or ParseBool string is a bool and null keeps the default; an unknown key or a bad type is an error.
func DecodeCanonicalheader(m map[string]any) (CanonicalheaderSettings, error) {
	s := CanonicalheaderSettings{UseDefaultExclusions: true}
	for k := range m {
		if k != "exclusions" && k != "use-default-exclusions" {
			return s, fmt.Errorf("canonicalheader settings: json: unknown field %q", k)
		}
	}
	var err error
	if s.Exclusions, err = looseStrings("exclusions", m["exclusions"]); err != nil {
		return s, err
	}
	if v := m["use-default-exclusions"]; v != nil {
		if s.UseDefaultExclusions, err = canonicalheaderBool(v); err != nil {
			return s, err
		}
	}
	return s, nil
}

// Flags returns the values of the exclusions and useDefaultExclusion flags of the canonicalheader analyzer.
func (s CanonicalheaderSettings) Flags() (exclusions, useDefault string) {
	return strings.Join(s.Exclusions, ","), strconv.FormatBool(s.UseDefaultExclusions)
}

func canonicalheaderBool(v any) (bool, error) {
	const key = canonicalheaderKey + "use-default-exclusions"
	switch x := v.(type) {
	case bool:
		return x, nil
	case int:
		return x != 0, nil
	case int64:
		return x != 0, nil
	case uint64:
		return x != 0, nil
	case float64:
		return x != 0, nil
	case string:
		if x == "" {
			return false, nil
		}
		b, err := strconv.ParseBool(x)
		if err != nil {
			return false, fmt.Errorf("cannot parse '%s' as bool: %w", key, err)
		}
		return b, nil
	}
	return false, fmt.Errorf("'%s' expected type 'bool', got unconvertible type '%T'", key, v)
}
