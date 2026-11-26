package migrate

import (
	"fmt"
	"strconv"

	"github.com/versatile-sh/vxc/lint/rules/namedresult"
)

func (p *plan) nonamedreturns(d *doc, s map[string]any, use func(string, string, Status, string)) {
	var o namedresult.Options
	for _, k := range []struct {
		key string
		dst *bool
	}{{"report-error-in-defer", &o.ReportErrorInDefer}, {"allow-unused-named-returns", &o.AllowUnusedNamedReturns}} {
		v, err := looseBool(s[k.key])
		if err != nil {
			d.failf(k.key, "cannot parse 'linters.settings.nonamedreturns.%s' as bool: %v", k.key, err)
			return
		}
		*k.dst = v
	}
	p.namedResult = &o
	use("nonamedreturns", "named-result", Migrated, "")
}

func looseBool(v any) (bool, error) {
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
		return strconv.ParseBool(x)
	case map[string]any:
		if len(x) == 0 {
			return false, nil
		}
	}
	return false, fmt.Errorf("expected type 'bool', got unconvertible type '%T'", v)
}

func weakString(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "", true
	case string:
		return x, true
	case bool:
		if x {
			return "1", true
		}
		return "0", true
	case int:
		return strconv.Itoa(x), true
	case int64:
		return strconv.FormatInt(x, 10), true
	case uint64:
		return strconv.FormatUint(x, 10), true
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), true
	}
	return "", false
}
