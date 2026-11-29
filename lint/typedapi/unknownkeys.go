package typedapi

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

var (
	invalidKeys  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`'([^']*)' has invalid keys: ([^\n;]+)`) })
	unknownField = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`(?:'linters\.settings\.[^.']+\.?([^']*)': )?json: unknown field "([^"]+)"`)
	})
)

// WithoutUnknownKeys is CheckSettings after dropping each key the analyzer does not declare, as golangci-lint ignores them; it
// returns the settings left (a copy when a key is dropped), the dropped paths (forbid[0].message) and the first other problem.
func WithoutUnknownKeys(name string, m map[string]any) (map[string]any, []string, error) {
	var dropped []string
	cur := m
	for {
		err := CheckSettings(name, cur)
		if err == nil {
			return cur, dropped, nil
		}
		paths := unknownPaths(err)
		if len(paths) == 0 {
			return cur, dropped, err
		}
		if len(dropped) == 0 {
			cur = deepCopy(m).(map[string]any)
		}
		removed := false
		for _, p := range paths {
			if removeKey(cur, p) {
				removed = true
				if !slices.Contains(dropped, p) {
					dropped = append(dropped, p)
				}
			}
		}
		if !removed {
			return cur, dropped, err
		}
	}
}

func unknownPaths(err error) []string {
	if uk, ok := errors.AsType[*UnknownKeyError](err); ok && uk.Path != "" {
		return []string{uk.Path}
	}
	msg := err.Error()
	var out []string
	for _, g := range invalidKeys().FindAllStringSubmatch(msg, -1) {
		for _, k := range strings.Split(g[2], ", ") {
			out = append(out, keyPath(g[1], strings.TrimSpace(k)))
		}
	}
	for _, g := range unknownField().FindAllStringSubmatch(msg, -1) {
		out = append(out, keyPath(g[1], g[2]))
	}
	return out
}

func keyPath(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}

func removeKey(m map[string]any, path string) bool { return removeAt(m, path) }

func removeAt(v any, path string) bool {
	switch x := v.(type) {
	case map[string]any:
		keys := slices.SortedFunc(maps.Keys(x), func(a, b string) int { return len(b) - len(a) })
		for _, k := range keys {
			if len(path) < len(k) || !strings.EqualFold(path[:len(k)], k) {
				continue
			}
			switch rest := path[len(k):]; {
			case rest == "":
				delete(x, k)
				return true
			case rest[0] == '.' && removeAt(x[k], rest[1:]), rest[0] == '[' && removeAt(x[k], rest):
				return true
			}
		}
	case []any:
		end := strings.IndexByte(path, ']')
		if !strings.HasPrefix(path, "[") || end < 0 {
			return false
		}
		n, err := strconv.Atoi(path[1:end])
		if err != nil || n < 0 || n >= len(x) {
			return false
		}
		rest := strings.TrimPrefix(path[end+1:], ".")
		return rest != "" && removeAt(x[n], rest)
	}
	return false
}

func deepCopy(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = deepCopy(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = deepCopy(e)
		}
		return out
	}
	return v
}
