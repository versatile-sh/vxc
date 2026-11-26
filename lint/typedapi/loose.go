package typedapi

import (
	"fmt"
	"math"
	"slices"
	"strconv"
)

type looseDecoder struct {
	linter string
	m      map[string]any
	err    error
}

func newLooseDecoder(linter string, m map[string]any, keys ...string) *looseDecoder {
	d := &looseDecoder{linter: linter, m: m}
	for k := range m {
		if !slices.Contains(keys, k) {
			d.err = fmt.Errorf("%s settings: json: unknown field %q", linter, k)
			break
		}
	}
	return d
}

func (d *looseDecoder) path(key string) string { return "linters.settings." + d.linter + "." + key }

func (d *looseDecoder) fail(err error) {
	if d.err == nil {
		d.err = err
	}
}

func (d *looseDecoder) bool(key string, def bool) bool {
	v, ok := d.m[key]
	if !ok || v == nil {
		return def
	}
	switch x := v.(type) {
	case bool:
		return x
	case int:
		return x != 0
	case int64:
		return x != 0
	case uint64:
		return x != 0
	case float64:
		return x != 0
	case string:
		if x == "" {
			return false
		}
		b, err := strconv.ParseBool(x)
		if err != nil {
			d.fail(fmt.Errorf("cannot parse '%s' as bool: %w", d.path(key), err))
		}
		return b
	}
	d.fail(fmt.Errorf("'%s' expected type 'bool', got unconvertible type '%T'", d.path(key), v))
	return def
}

func (d *looseDecoder) strings(key string) []string {
	switch x := d.m[key].(type) {
	case nil:
		return nil
	case []any:
		out := make([]string, 0, len(x))
		for i, e := range x {
			out = append(out, d.str(fmt.Sprintf("%s[%d]", key, i), e))
		}
		return out
	case []string:
		return slices.Clone(x)
	default:
		return []string{d.str(key, x)}
	}
}

func (d *looseDecoder) str(key string, v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'g', -1, 64)
	}
	d.fail(fmt.Errorf("'%s' expected type 'string', got unconvertible type '%T'", d.path(key), v))
	return ""
}
