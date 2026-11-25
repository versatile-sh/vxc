package typedapi

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"unicode"
)

// GosmopolitanSettings are the linters.settings.gosmopolitan keys golangci-lint 2.15.0 reads; after
// DecodeGosmopolitan WatchForScripts is never empty, as an empty list means Han.
type GosmopolitanSettings struct {
	AllowTimeLocal  bool
	EscapeHatches   []string
	WatchForScripts []string
}

const gosmopolitanKey = "linters.settings.gosmopolitan."

// DecodeGosmopolitan reads a linters.settings.gosmopolitan entry loosely, as golangci-lint does: a scalar is a list,
// a number or ParseBool string is a bool, unknown keys are ignored; a bad type or script name is an error.
func DecodeGosmopolitan(m map[string]any) (GosmopolitanSettings, error) {
	var s GosmopolitanSettings
	var err error
	if s.AllowTimeLocal, err = looseBool("allow-time-local", m["allow-time-local"]); err != nil {
		return s, err
	}
	if s.EscapeHatches, err = looseStrings("escape-hatches", m["escape-hatches"]); err != nil {
		return s, err
	}
	if s.WatchForScripts, err = looseStrings("watch-for-scripts", m["watch-for-scripts"]); err != nil {
		return s, err
	}
	if len(s.WatchForScripts) == 0 {
		s.WatchForScripts = []string{"Han"}
	}
	for _, n := range s.WatchForScripts {
		if _, ok := unicode.Scripts[n]; !ok {
			return s, fmt.Errorf("gosmopolitan: invalid Unicode script name: %s", n)
		}
	}
	return s, nil
}

// Map returns the settings as the keys that differ from the defaults, ready for typed-options.
func (s GosmopolitanSettings) Map() map[string]any {
	out := map[string]any{}
	if s.AllowTimeLocal {
		out["allow-time-local"] = true
	}
	if len(s.EscapeHatches) > 0 {
		out["escape-hatches"] = slices.Clone(s.EscapeHatches)
	}
	if !slices.Equal(s.WatchForScripts, []string{"Han"}) {
		out["watch-for-scripts"] = slices.Clone(s.WatchForScripts)
	}
	return out
}

func looseBool(key string, v any) (bool, error) {
	switch x := v.(type) {
	case nil:
		return false, nil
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
			return false, fmt.Errorf("cannot parse '%s%s' as bool: %w", gosmopolitanKey, key, err)
		}
		return b, nil
	}
	return false, fmt.Errorf("'%s%s' expected type 'bool', got unconvertible type '%T'", gosmopolitanKey, key, v)
}

func looseStrings(key string, v any) ([]string, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case []any:
		out := make([]string, 0, len(x))
		for i, e := range x {
			s, err := looseString(fmt.Sprintf("%s[%d]", key, i), e)
			if err != nil {
				return nil, err
			}
			out = append(out, s)
		}
		return out, nil
	case []string:
		return slices.Clone(x), nil
	}
	s, err := looseString(key, v)
	if err != nil {
		return nil, err
	}
	return []string{s}, nil
}

func looseString(key string, v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		return x, nil
	case bool:
		return strconv.FormatBool(x), nil
	case int:
		return strconv.Itoa(x), nil
	case int64:
		return strconv.FormatInt(x, 10), nil
	case uint64:
		return strconv.FormatUint(x, 10), nil
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10), nil
		}
		return strconv.FormatFloat(x, 'g', -1, 64), nil
	}
	return "", fmt.Errorf("'%s%s' expected type 'string', got unconvertible type '%T'", gosmopolitanKey, key, v)
}
