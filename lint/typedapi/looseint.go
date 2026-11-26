package typedapi

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// LooseInt is an int read as golangci-lint reads one: a bool is 0 or 1, a float is truncated, a string goes through
// ParseInt with base prefixes and an empty string is 0.
type LooseInt int

// UnmarshalJSON accepts an int, a float, a bool or a ParseInt string.
func (n *LooseInt) UnmarshalJSON(raw []byte) error {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	switch x := v.(type) {
	case nil:
		*n = 0
	case bool:
		*n = 0
		if x {
			*n = 1
		}
	case float64:
		*n = LooseInt(x)
	case string:
		if x == "" {
			*n = 0
			return nil
		}
		p, err := strconv.ParseInt(x, 0, 64)
		if err != nil {
			return fmt.Errorf("cannot parse %q as int: %w", x, err)
		}
		*n = LooseInt(p)
	default:
		return fmt.Errorf("expected type 'int', got unconvertible type '%T'", v)
	}
	return nil
}

// Or returns the setting, or def when it is absent.
func (n *LooseInt) Or(def int) int {
	if n == nil {
		return def
	}
	return int(*n)
}

// Or returns the setting, or def when it is absent.
func (b *LooseBool) Or(def bool) bool {
	if b == nil {
		return def
	}
	return bool(*b)
}

// LooseStrings is a string list read as golangci-lint reads one: a bare string is a one-item list, an empty string is
// an empty list, and a number or a bool item is its text.
type LooseStrings []string

// UnmarshalJSON accepts a list of scalars or one scalar.
func (l *LooseStrings) UnmarshalJSON(raw []byte) error {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	var items []any
	switch x := v.(type) {
	case nil:
		*l = nil
		return nil
	case []any:
		items = x
	case string:
		if x == "" {
			*l = nil
			return nil
		}
		items = []any{x}
	default:
		return fmt.Errorf("expected type '[]string', got unconvertible type '%T'", v)
	}
	out := make([]string, 0, len(items))
	for i, it := range items {
		switch s := it.(type) {
		case string:
			out = append(out, s)
		case float64, bool:
			out = append(out, strings.TrimSpace(fmt.Sprint(s)))
		default:
			return fmt.Errorf("[%d] expected type 'string', got unconvertible type '%T'", i, it)
		}
	}
	*l = out
	return nil
}
