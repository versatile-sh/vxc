// Package options decodes linters.settings.sloglint as golangci-lint 2.15.0 does, with no analysis dependency.
package options

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Func is one custom-funcs entry: the full function name and the message and arguments parameter positions.
type Func struct {
	Name    string
	MsgPos  int
	ArgsPos int
}

// Options are the decoded sloglint settings; Default holds golangci-lint's defaults.
type Options struct {
	NoMixedArgs    bool
	KVOnly         bool
	AttrOnly       bool
	StaticMsg      bool
	NoRawKeys      bool
	ArgsOnSepLines bool
	NoGlobal       string
	Context        string
	MsgStyle       string
	KeyNamingCase  string
	ForbiddenKeys  []string
	AllowedKeys    []string
	CustomFuncs    []Func
}

// Default is sloglint with no settings: only no-mixed-args (and the always-on discard-handler check).
var Default = Options{NoMixedArgs: true}

const prefix = "linters.settings.sloglint."

// Decode reads a linters.settings.sloglint map with golangci-lint's weak typing and its option validation.
func Decode(m map[string]any) (Options, error) {
	s := Default
	var err error
	for _, b := range []struct {
		key string
		dst *bool
	}{
		{"no-mixed-args", &s.NoMixedArgs}, {"kv-only", &s.KVOnly}, {"attr-only", &s.AttrOnly}, {"static-msg", &s.StaticMsg},
		{"no-raw-keys", &s.NoRawKeys}, {"args-on-sep-lines", &s.ArgsOnSepLines},
	} {
		if v, ok := m[b.key]; ok && v != nil && err == nil {
			*b.dst, err = weakBool(prefix+b.key, v)
		}
	}
	for _, e := range []struct {
		key string
		dst *string
	}{{"no-global", &s.NoGlobal}, {"context", &s.Context}, {"msg-style", &s.MsgStyle}, {"key-naming-case", &s.KeyNamingCase}} {
		if v, ok := m[e.key]; ok && v != nil && err == nil {
			*e.dst, err = weakString(prefix+e.key, v)
		}
	}
	for _, l := range []struct {
		key string
		dst *[]string
	}{{"forbidden-keys", &s.ForbiddenKeys}, {"allowed-keys", &s.AllowedKeys}} {
		if v, ok := m[l.key]; ok && err == nil {
			*l.dst, err = weakStrings(prefix+l.key, v)
		}
	}
	if v, ok := m["custom-funcs"]; ok && err == nil {
		s.CustomFuncs, err = customFuncs(prefix+"custom-funcs", v)
	}
	if err != nil {
		return s, err
	}
	return s, s.validate()
}

func (s Options) validate() error {
	if s.KVOnly && s.AttrOnly {
		return errors.New("sloglint: Options.KeyValuePairsOnly and Options.AttributesOnly are incompatible")
	}
	for _, e := range []struct {
		option, value string
		values        []string
	}{
		{"NoGlobalLogger", s.NoGlobal, []string{"all", "default"}},
		{"ContextOnly", s.Context, []string{"all", "scope"}},
		{"MessageStyle", s.MsgStyle, []string{"lowercased", "capitalized"}},
		{"KeyNamingCase", s.KeyNamingCase, []string{"snake", "kebab", "camel", "pascal"}},
	} {
		if e.value != "" && !slices.Contains(e.values, e.value) {
			return fmt.Errorf("sloglint: Options.%s has an invalid value %q", e.option, e.value)
		}
	}
	return nil
}

func unconvertible(path, want string, v any) error {
	return fmt.Errorf("'%s' expected type '%s', got unconvertible type '%T', value: '%v'", path, want, v, v)
}

func weakBool(path string, v any) (bool, error) {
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
			return false, fmt.Errorf("cannot parse '%s' as bool: %w", path, err)
		}
		return b, nil
	}
	return false, unconvertible(path, "bool", v)
}

func weakString(path string, v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		return x, nil
	case bool:
		if x {
			return "1", nil
		}
		return "0", nil
	case int:
		return strconv.Itoa(x), nil
	case int64:
		return strconv.FormatInt(x, 10), nil
	case uint64:
		return strconv.FormatUint(x, 10), nil
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	}
	return "", unconvertible(path, "string", v)
}

func weakInt(path string, v any) (int, error) {
	switch x := v.(type) {
	case nil:
		return 0, nil
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case int:
		return x, nil
	case int64:
		return int(x), nil
	case float64:
		return int(x), nil
	case string:
		if x == "" {
			return 0, nil
		}
		n, err := strconv.ParseInt(x, 0, 0)
		if err != nil {
			return 0, fmt.Errorf("cannot parse '%s' as int: %w", path, err)
		}
		return int(n), nil
	}
	return 0, unconvertible(path, "int", v)
}

func weakStrings(path string, v any) ([]string, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case string:
		if x == "" {
			return nil, nil
		}
		return strings.Split(x, ","), nil
	case []any:
		out := make([]string, 0, len(x))
		for i, e := range x {
			s, err := weakString(fmt.Sprintf("%s[%d]", path, i), e)
			if err != nil {
				return nil, err
			}
			out = append(out, s)
		}
		return out, nil
	case map[string]any:
		return nil, unconvertible(path+"[0]", "string", v)
	}
	s, err := weakString(path, v)
	return []string{s}, err
}

func customFuncs(path string, v any) ([]Func, error) {
	var list []any
	switch x := v.(type) {
	case nil:
		return nil, nil
	case []any:
		list = x
	case map[string]any:
		list = []any{x}
	default:
		return nil, fmt.Errorf("'%s': source data must be an array or slice, got %T", path, v)
	}
	out := make([]Func, 0, len(list))
	for i, e := range list {
		at := fmt.Sprintf("%s[%d]", path, i)
		m, ok := e.(map[string]any)
		if !ok {
			if e == nil {
				out = append(out, Func{})
				continue
			}
			return nil, fmt.Errorf("'%s' expected a map, got '%T'", at, e)
		}
		var f Func
		var err error
		if f.Name, err = weakString(at+".name", m["name"]); err != nil {
			return nil, err
		}
		if f.MsgPos, err = weakInt(at+".msg-pos", m["msg-pos"]); err != nil {
			return nil, err
		}
		if f.ArgsPos, err = weakInt(at+".args-pos", m["args-pos"]); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}
