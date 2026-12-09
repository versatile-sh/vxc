package typedapi

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// IfaceAnalyzers names the analyzers of iface, sorted.
var IfaceAnalyzers = []string{"identical", "opaque", "unexported", "unused", "unusedmethod"}

var ifaceFlags = sync.OnceValue(func() map[string][]string {
	return map[string][]string{
		"identical":    {"nerd"},
		"opaque":       {"nerd"},
		"unexported":   {"nerd"},
		"unused":       {"exclude", "nerd"},
		"unusedmethod": {"exclude", "nerd"},
	}
})

// IfaceSettings is a linters.settings.iface entry resolved as golangci-lint reads it: the analyzers to run, sorted, and
// the flag each one is set to.
type IfaceSettings struct {
	Enable []string
	Flags  map[string]map[string]string
}

// DecodeIface reads a linters.settings.iface entry loosely, as golangci-lint does: a scalar is a list, no enable means
// identical. A settings key of an analyzer that is off, or a flag it lacks or cannot parse, is an error.
func DecodeIface(m map[string]any) (IfaceSettings, error) {
	s, err := decodeIface(m)
	if err != nil {
		return s, fmt.Errorf("iface settings: %w", err)
	}
	return s, nil
}

func decodeIface(m map[string]any) (IfaceSettings, error) {
	var s IfaceSettings
	for k := range m {
		if k != "enable" && k != "settings" {
			return s, fmt.Errorf("unknown key %q", k)
		}
	}
	names, err := looseNames("iface.enable", m["enable"])
	if err != nil {
		return s, err
	}
	if len(names) == 0 {
		names = []string{"identical"}
	}
	for _, n := range names {
		if slices.Contains(IfaceAnalyzers, n) && !slices.Contains(s.Enable, n) {
			s.Enable = append(s.Enable, n)
		}
	}
	slices.Sort(s.Enable)
	per, err := ifaceSettingsMap(m["settings"])
	if err != nil {
		return s, err
	}
	s.Flags = map[string]map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(per)) {
		kv := per[name]
		if len(kv) == 0 {
			continue
		}
		if !slices.Contains(s.Enable, name) {
			return s, fmt.Errorf("failed to configure analyzers: settings key %q must be valid analyzer name, valid analyzers: %v", name, s.Enable)
		}
		s.Flags[name] = map[string]string{}
		for _, flag := range slices.Sorted(maps.Keys(kv)) {
			if !slices.Contains(ifaceFlags()[name], flag) {
				return s, fmt.Errorf("failed to configure analyzers: failed to configure analyzer %s: analyzer doesn't have setting %q, valid settings: %v", name, flag, ifaceFlags()[name])
			}
			v, err := ifaceFlagValue(kv[flag])
			if err != nil {
				return s, err
			}
			if flag == "nerd" && !validBool(v) {
				return s, fmt.Errorf("failed to configure analyzers: failed to configure analyzer %s: failed to set analyzer setting %q with value %q: parse error", name, flag, v)
			}
			s.Flags[name][flag] = v
		}
	}
	return s, nil
}

func ifaceSettingsMap(v any) (map[string]map[string]any, error) {
	if v == nil {
		return nil, nil
	}
	top, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("'linters.settings.iface.settings' expected a map, got '%T'", v)
	}
	out := make(map[string]map[string]any, len(top))
	for k, e := range top {
		switch x := e.(type) {
		case nil:
		case map[string]any:
			out[k] = x
		default:
			return nil, fmt.Errorf("'linters.settings.iface.settings[%s]' expected a map, got '%T'", k, e)
		}
	}
	return out, nil
}

func ifaceFlagValue(v any) (string, error) {
	switch x := v.(type) {
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = fmt.Sprint(e)
		}
		return strings.Join(parts, ","), nil
	case []string:
		return strings.Join(x, ","), nil
	case nil:
		return "", nil
	}
	return fmt.Sprint(v), nil
}

func validBool(s string) bool {
	_, err := strconv.ParseBool(s)
	return err == nil
}

func looseNames(key string, v any) ([]string, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case []string:
		return slices.Clone(x), nil
	case []any:
		out := make([]string, 0, len(x))
		for i, e := range x {
			switch e.(type) {
			case map[string]any, []any:
				return nil, fmt.Errorf("'linters.settings.%s[%d]' expected type 'string', got unconvertible type '%T'", key, i, e)
			}
			out = append(out, fmt.Sprint(e))
		}
		return out, nil
	case map[string]any:
		return nil, fmt.Errorf("'linters.settings.%s[0]' expected type 'string', got unconvertible type '%T'", key, v)
	}
	return []string{fmt.Sprint(v)}, nil
}
