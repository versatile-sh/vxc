package typedapi

import (
	"fmt"
	"maps"
	"reflect"
	"strconv"
	"strings"
)

// DecodeLoose reads the settings of linter into S as golangci-lint's config decoding does: a ParseBool string or a
// number is a bool, a number or bool is a string, a scalar is a one-item list; a key S does not declare is refused.
func DecodeLoose[S any](linter string, m map[string]any) (S, error) {
	v, err := loosen(reflect.TypeFor[S](), m, "linters.settings."+linter)
	if err != nil {
		var zero S
		return zero, fmt.Errorf("%s settings: %w", linter, err)
	}
	loose, _ := v.(map[string]any)
	return DecodeSettings[S](linter, loose)
}

func loosen(t reflect.Type, v any, key string) (any, error) {
	if v == nil {
		return nil, nil
	}
	switch t.Kind() {
	case reflect.Bool:
		return weakBool(v, key)
	case reflect.String:
		return weakString(v, key)
	case reflect.Slice:
		items, ok := v.([]any)
		if !ok {
			items = []any{v}
		}
		out := make([]any, len(items))
		for i, e := range items {
			var err error
			if out[i], err = loosen(t.Elem(), e, fmt.Sprintf("%s[%d]", key, i)); err != nil {
				return nil, err
			}
		}
		return out, nil
	case reflect.Map, reflect.Struct:
		m, ok := v.(map[string]any)
		if !ok {
			return nil, unconvertible(key, "map", v)
		}
		out := maps.Clone(m)
		for k, e := range m {
			var ft reflect.Type
			ok := true
			if t.Kind() == reflect.Map {
				ft = t.Elem()
			} else {
				ft, ok = jsonField(t, k)
			}
			if !ok {
				continue
			}
			var err error
			if out[k], err = loosen(ft, e, key+"."+k); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	return v, nil
}

func jsonField(t reflect.Type, name string) (reflect.Type, bool) {
	for i := range t.NumField() {
		f := t.Field(i)
		if tag, _, _ := strings.Cut(f.Tag.Get("json"), ","); tag == name {
			return f.Type, true
		}
	}
	return nil, false
}

func weakBool(v any, key string) (bool, error) {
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
	return false, unconvertible(key, "bool", v)
}

func weakString(v any, key string) (string, error) {
	switch x := v.(type) {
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
	return "", unconvertible(key, "string", v)
}

func unconvertible(key, want string, v any) error {
	return fmt.Errorf("'%s' expected type '%s', got unconvertible type '%T', value: '%v'", key, want, v, v)
}
