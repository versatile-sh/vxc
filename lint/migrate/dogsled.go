package migrate

import (
	"fmt"
	"math"
	"strconv"
)

func (p *plan) dogsled(d *doc, s map[string]any, use func(string, string, Status, string)) {
	v, set, err := dogsledInt(s["max-blank-identifiers"])
	if err != nil {
		d.failf("max-blank-identifiers", "cannot parse 'linters.settings.dogsled.max-blank-identifiers' as int: %v", err)
		return
	}
	if set {
		p.blankMax = &v
	}
	use("dogsled", "blank-assign", Migrated, "")
}

func dogsledInt(v any) (n int64, set bool, err error) {
	switch x := v.(type) {
	case nil:
		return 0, false, nil
	case bool:
		if x {
			return 1, true, nil
		}
		return 0, true, nil
	case int:
		return int64(x), true, nil
	case int64:
		return x, true, nil
	case uint64:
		return int64(x>>1)*2 + int64(x&1), true, nil
	case float64:
		if x >= math.MaxInt64 || x < math.MinInt64 || math.IsNaN(x) {
			return math.MinInt64, true, nil
		}
		return int64(x), true, nil
	case string:
		if x == "" {
			return 0, true, nil
		}
		n, err := strconv.ParseInt(x, 0, 64)
		if err != nil {
			return 0, false, err
		}
		return n, true, nil
	}
	return 0, false, fmt.Errorf("expected type 'int', got unconvertible type '%T'", v)
}
