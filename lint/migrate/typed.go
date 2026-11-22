package migrate

import (
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/lint/typed"
)

var goVetDefaults = []string{"copylocks", "errorsas", "lostcancel", "printf", "unusedresult"}

func (p *plan) useTyped(source, linter string, names []string, st Status, note string) {
	if len(names) == 0 {
		return
	}
	p.add(source, linter, "typed: "+strings.Join(names, ", "), st, note)
	for _, n := range names {
		if !slices.Contains(p.typed, n) {
			p.typed = append(p.typed, n)
		}
	}
	slices.Sort(p.typed)
}

func (p *plan) govet(d *doc, s map[string]any, source string) bool {
	supported := typed.Groups["govet"]
	var on []string
	switch {
	case d.flag(s, "enable-all"):
		on = slices.Clone(supported)
	case d.flag(s, "disable-all"):
	default:
		on = slices.Clone(goVetDefaults)
	}
	for _, n := range d.strs(s, "enable") {
		if slices.Contains(supported, n) && !slices.Contains(on, n) {
			on = append(on, n)
		}
	}
	on = slices.DeleteFunc(on, func(n string) bool { return slices.Contains(d.strs(s, "disable"), n) })
	slices.Sort(on)
	unsupported := slices.ContainsFunc(d.strs(s, "enable"), func(n string) bool { return !slices.Contains(supported, n) })
	full := d.flag(s, "disable-all") && !unsupported
	st, note := Migrated, ""
	if !full {
		st, note = Partial, "the analyzers vxlint runs are migrated to typed; keep golangci-lint for the other go vet analyzers"
	}
	p.useTyped(source, "govet", on, st, note)
	return len(on) > 0
}

func saChecks(checks []string) []string {
	if len(checks) == 0 {
		checks = []string{"all"}
	}
	all := typed.Groups["staticcheck"]
	on := map[string]bool{}
	for _, c := range checks {
		neg := strings.HasPrefix(c, "-")
		c = strings.TrimPrefix(c, "-")
		for _, n := range all {
			if c == "all" || c == "*" || c == n || strings.HasSuffix(c, "*") && strings.HasPrefix(n, strings.TrimSuffix(c, "*")) {
				on[n] = !neg
			}
		}
	}
	var out []string
	for _, n := range all {
		if on[n] {
			out = append(out, n)
		}
	}
	if len(out) == len(all) {
		return []string{"staticcheck"}
	}
	return out
}
