package typedapi

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// LooseBool is a bool read as golangci-lint reads one: a number is true unless zero, a string goes through ParseBool.
type LooseBool bool

// UnmarshalJSON accepts a bool, a number or a ParseBool string.
func (b *LooseBool) UnmarshalJSON(raw []byte) error {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	switch x := v.(type) {
	case nil:
		*b = false
	case bool:
		*b = LooseBool(x)
	case float64:
		*b = x != 0
	case string:
		if x == "" {
			*b = false
			return nil
		}
		p, err := strconv.ParseBool(x)
		if err != nil {
			return fmt.Errorf("cannot parse %q as bool: %w", x, err)
		}
		*b = LooseBool(p)
	default:
		return fmt.Errorf("expected type 'bool', got unconvertible type '%T'", v)
	}
	return nil
}
