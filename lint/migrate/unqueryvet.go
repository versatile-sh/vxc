package migrate

import (
	"maps"
	"slices"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func (p *plan) unqueryvetTypes(d *doc, sel selection) {
	if !slices.Contains(p.typed, "unqueryvet") || unqueryvetHasTypes(d, sel) {
		return
	}
	if p.typedOpts == nil {
		p.typedOpts = map[string]map[string]any{}
	}
	opts := maps.Clone(p.typedOpts["unqueryvet"])
	if opts == nil {
		opts = map[string]any{}
	}
	opts[typedapi.UnqueryvetTypesInfo] = false
	p.typedOpts["unqueryvet"] = opts
}

func unqueryvetHasTypes(d *doc, sel selection) bool {
	names := sel.names()
	if sel.all {
		names = append(names, d.allLinters()...)
	}
	inv, err := loadInventory()
	if err != nil {
		return true
	}
	load := map[string]string{}
	for _, l := range inv.Linters {
		load[l.Name] = l.Load
	}
	for _, n := range names {
		if n == "unqueryvet" || slices.Contains(sel.disable, n) {
			continue
		}
		if l, ok := load[n]; !ok || l == "TypesInfo" {
			return true
		}
	}
	return false
}
