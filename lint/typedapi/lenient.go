package typedapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type lenientSettings struct {
	linter string
	values map[string]any
}

func readLenient(linter string, raw []byte, known ...string) (lenientSettings, error) {
	l := lenientSettings{linter: linter}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&l.values); err != nil {
		return l, err
	}
	for k := range l.values {
		if !slices.Contains(known, k) {
			return l, fmt.Errorf("json: unknown field %q", k)
		}
	}
	return l, nil
}

func (l lenientSettings) path(key string) string {
	return "linters.settings." + l.linter + "." + key
}

func (l lenientSettings) unconvertible(path, want string, v any) error {
	return fmt.Errorf("'%s' expected type '%s', got unconvertible type '%T', value: '%v'", path, want, v, v)
}

func (l lenientSettings) flag(key string, def bool) (bool, error) {
	switch v := l.values[key].(type) {
	case nil:
		return def, nil
	case bool:
		return v, nil
	case json.Number:
		f, err := v.Float64()
		return f != 0, err
	case string:
		if v == "" {
			return false, nil
		}
		b, err := strconv.ParseBool(v)
		if err != nil {
			return false, fmt.Errorf("cannot parse '%s' as bool: %w", l.path(key), err)
		}
		return b, nil
	default:
		return false, l.unconvertible(l.path(key), "bool", v)
	}
}

func (l lenientSettings) text(path string, v any) (string, error) {
	switch v := v.(type) {
	case nil:
		return "", nil
	case string:
		return v, nil
	case bool:
		if v {
			return "1", nil
		}
		return "0", nil
	case json.Number:
		if !strings.ContainsAny(string(v), "eE") {
			return string(v), nil
		}
		f, err := v.Float64()
		return strconv.FormatFloat(f, 'f', -1, 64), err
	default:
		return "", l.unconvertible(path, "string", v)
	}
}

func (l lenientSettings) items(key string) ([]*string, error) {
	var elems []any
	switch v := l.values[key].(type) {
	case nil:
		return nil, nil
	case []any:
		elems = v
	case string:
		if v == "" {
			return nil, nil
		}
		for _, p := range strings.Split(v, ",") {
			elems = append(elems, p)
		}
	default:
		elems = []any{v}
	}
	out := make([]*string, len(elems))
	for i, e := range elems {
		if e == nil {
			continue
		}
		s, err := l.text(fmt.Sprintf("%s[%d]", l.path(key), i), e)
		if err != nil {
			return nil, err
		}
		out[i] = &s
	}
	return out, nil
}

func (l lenientSettings) strings(key string) ([]string, error) {
	items, err := l.items(key)
	out := make([]string, len(items))
	for i, s := range items {
		if s != nil {
			out[i] = *s
		}
	}
	return out, err
}

func (l lenientSettings) flags(def bool, dst map[string]*bool) error {
	for _, key := range slices.Sorted(maps.Keys(dst)) {
		v, err := l.flag(key, def)
		if err != nil {
			return err
		}
		*dst[key] = v
	}
	return nil
}
