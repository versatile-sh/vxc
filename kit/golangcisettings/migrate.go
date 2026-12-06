package golangcisettings

import (
	"maps"
	"slices"
	"strings"
)

func migrateV1(m map[string]any) map[string]any {
	out := maps.Clone(m)
	if checks, rest := staticcheck(m); checks != nil || len(rest) > 0 {
		merged := rest
		if checks != nil {
			merged["checks"] = checks
		}
		out["staticcheck"] = merged
	} else {
		delete(out, "staticcheck")
	}
	if words, ok := entry(m, "misspell")["ignore-words"]; ok {
		misspell := maps.Clone(entry(m, "misspell"))
		delete(misspell, "ignore-words")
		misspell["ignore-rules"] = words
		out["misspell"] = misspell
	}
	if forbid, ok := entry(m, "forbidigo")["forbid"].([]any); ok {
		forbidigo := maps.Clone(entry(m, "forbidigo"))
		forbidigo["forbid"] = forbidPatterns(forbid)
		out["forbidigo"] = forbidigo
	}
	if settings, ok := entry(m, "gocritic")["settings"].(map[string]any); ok {
		gocritic := maps.Clone(entry(m, "gocritic"))
		gocritic["settings"] = ruleguardBasePath(settings)
		out["gocritic"] = gocritic
	}
	if tcase, ok := entry(m, "tagliatelle")["case"].(map[string]any); ok {
		tagliatelle := maps.Clone(entry(m, "tagliatelle"))
		tcase = maps.Clone(tcase)
		delete(tcase, "overrides")
		tagliatelle["case"] = tcase
		out["tagliatelle"] = tagliatelle
	}
	if goconst := entry(m, "goconst"); goconst != nil {
		goconst = maps.Clone(goconst)
		delete(goconst, "ignore-tests")
		out["goconst"] = goconst
	}
	return out
}

// MigratedStaticcheck returns the staticcheck settings golangci-lint 2.15.0 migrate writes from the version 1
// linters-settings m: the checks of staticcheck, stylecheck and gosimple merged, and stylecheck's other settings.
func MigratedStaticcheck(m map[string]any) map[string]any {
	checks, rest := staticcheck(m)
	if checks != nil {
		rest["checks"] = checks
	}
	return rest
}

func entry(m map[string]any, name string) map[string]any {
	e, _ := m[name].(map[string]any)
	return e
}

func staticcheck(m map[string]any) ([]any, map[string]any) {
	var checks []string
	for _, linter := range []string{"staticcheck", "stylecheck", "gosimple"} {
		list, _ := entry(m, linter)["checks"].([]any)
		for _, c := range list {
			s, _ := c.(string)
			if s == "*" {
				s = "all"
			}
			checks = append(checks, s)
		}
	}
	checks = slices.Compact(slices.Sorted(slices.Values(checks)))
	slices.SortFunc(checks, func(a, b string) int {
		switch {
		case a == "all":
			return -1
		case b == "all":
			return 1
		}
		return strings.Compare(a, b)
	})
	rest := map[string]any{}
	for _, k := range []string{"initialisms", "dot-import-whitelist", "http-status-code-whitelist"} {
		if v, ok := entry(m, "stylecheck")[k]; ok {
			rest[k] = v
		}
	}
	if len(checks) == 0 {
		return nil, rest
	}
	out := make([]any, len(checks))
	for i, c := range checks {
		out[i] = c
	}
	return out, rest
}

func forbidPatterns(items []any) []any {
	out := make([]any, len(items))
	for i, item := range items {
		switch x := item.(type) {
		case string:
			if x == "" {
				x = "p: null\n"
			}
			out[i] = map[string]any{"pattern": x}
		case map[string]any:
			p := map[string]any{}
			for from, to := range map[string]string{"p": "pattern", "pkg": "pkg", "msg": "msg"} {
				if v, ok := x[from]; ok {
					p[to] = v
				}
			}
			if len(p) == 0 {
				p["pattern"] = "p: null\n"
			}
			out[i] = p
		default:
			out[i] = item
		}
	}
	return out
}

func ruleguardBasePath(settings map[string]any) map[string]any {
	out := maps.Clone(settings)
	ruleguard, ok := settings["ruleguard"].(map[string]any)
	if !ok {
		return out
	}
	rg := map[string]any{}
	for k, v := range ruleguard {
		if k != "rules" {
			rg[k] = v
			continue
		}
		if rules, ok := v.(string); ok {
			rg[k] = strings.ReplaceAll(rules, "${configDir}", "${base-path}")
		}
	}
	out["ruleguard"] = rg
	return out
}

func unknown(m map[string]any, v1 *Node, c *compiled) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		i, inV1 := fieldFor(v1, k)
		if !inV1 {
			out[k] = v
			continue
		}
		section := Linters
		if Formatter(strings.ToLower(k)) {
			section = Formatters
		}
		var to *Node
		if j, ok := fieldFor(c.nodes[section], k); ok {
			to = c.nodes[section].Fields[j].Type
		}
		if sub := unknownFields(v, v1.Fields[i].Type, to); len(sub) > 0 {
			out[v1.Fields[i].Key] = sub
		}
	}
	return out
}

func unknownFields(v any, from, to *Node) map[string]any {
	for from.Kind == "ptr" {
		from = from.Elem
	}
	for to != nil && to.Kind == "ptr" {
		to = to.Elem
	}
	m, ok := v.(map[string]any)
	if !ok || from.Kind != "struct" || to != nil && to.Kind != "struct" {
		return nil
	}
	out := map[string]any{}
	for k, e := range m {
		i, inV1 := fieldFor(from, k)
		var next *Node
		inV2 := false
		if to != nil {
			var j int
			if j, inV2 = fieldFor(to, k); inV2 {
				next = to.Fields[j].Type
			}
		}
		switch {
		case !inV1 && !inV2:
			out[k] = e
		case inV1 && (inV2 || to == nil):
			if sub := unknownFields(e, from.Fields[i].Type, next); len(sub) > 0 {
				out[from.Fields[i].Key] = sub
			}
		}
	}
	return out
}
