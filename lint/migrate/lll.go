package migrate

import (
	"fmt"
	"math"
	"strconv"
)

func (p *plan) lll(d *doc, s map[string]any, use func(string, string, Status, string)) {
	var l lineLimits
	for _, k := range []struct {
		key string
		to  **int64
	}{{"line-length", &l.length}, {"tab-width", &l.tab}} {
		v, set, err := lllInt(s[k.key])
		if err != nil {
			d.failf(k.key, "cannot parse 'linters.settings.lll.%s' as int: %v", k.key, err)
			return
		}
		if set {
			*k.to = &v
		}
	}
	if l.tab != nil && *l.tab < 0 {
		d.failf("tab-width", "linters.settings.lll.tab-width is %d: golangci-lint's lll stops the run on a negative tab-width", *l.tab)
		return
	}
	p.longLines = &l
	use("lll", "max-line-length", Migrated, "")
}

func lllInt(v any) (n int64, set bool, err error) {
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
		if x > math.MaxInt64 {
			return math.MinInt64, true, nil
		}
		return int64(x), true, nil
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
