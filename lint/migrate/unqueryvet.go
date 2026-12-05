package migrate

import (
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/lint/coverage"
)

func customPluginType(m map[string]any, name string) (string, bool) {
	var custom map[string]any
	if l, ok := m["linters"].(map[string]any); ok {
		if s, ok := l["settings"].(map[string]any); ok {
			custom, _ = s["custom"].(map[string]any)
		}
	}
	if custom == nil {
		if s, ok := m["linters-settings"].(map[string]any); ok {
			custom, _ = s["custom"].(map[string]any)
		}
	}
	c, ok := custom[name].(map[string]any)
	if !ok {
		if _, declared := custom[name]; !declared {
			return "", false
		}
		return "goplugin", true
	}
	t, _ := c["type"].(string)
	if t == "" {
		t = "goplugin"
	}
	return t, true
}

func inventoryByName() map[string]coverage.Linter {
	inv, err := loadInventory()
	if err != nil {
		return nil
	}
	out := map[string]coverage.Linter{}
	for _, l := range inv.Linters {
		out[l.Name] = l
	}
	return out
}

func (p *plan) fastOnly(d *doc, linters, m map[string]any, sel *selection, source string) {
	if linters["fast-only"] == nil || !d.flagStrict(linters, "fast-only") {
		return
	}
	inv := inventoryByName()
	var dropped []string
	for _, n := range sel.names() {
		l, known := inv[n]
		t, custom := customPluginType(m, n)
		if known && l.Kind == "linter" && !l.Fast || !known && custom && t == "goplugin" {
			dropped = append(dropped, n)
		}
	}
	if len(dropped) == 0 {
		return
	}
	sel.disable = append(sel.disable, dropped...)
	p.add(source, "linters.fast-only", "", Migrated, "golangci-lint runs only the fast linters, so "+strings.Join(dropped, ", ")+" stay off; so does vxlint")
}

func hostedKept(name string, s, issues, m map[string]any, sel selection) string {
	if why := keptOnGolangci(name, s, issues); why != "" || name != "unqueryvet" {
		return why
	}
	return unqueryvetKept(m, sel)
}

func unqueryvetKept(m map[string]any, sel selection) string {
	inv := inventoryByName()
	var module []string
	for _, n := range sel.names() {
		if n == "unqueryvet" {
			continue
		}
		if l, ok := inv[n]; ok {
			if l.Load != "Syntax" {
				return ""
			}
			continue
		}
		t, custom := customPluginType(m, n)
		if !custom || t == "goplugin" {
			return ""
		}
		module = append(module, n)
	}
	if len(module) == 0 {
		return ""
	}
	slices.Sort(module)
	return "golangci-lint gives unqueryvet type information only when another enabled linter loads it, and the module plugin " + strings.Join(module, ", ") + " declares its load mode in code vxlint cannot read: keep running golangci-lint for unqueryvet"
}
