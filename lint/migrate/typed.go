package migrate

import (
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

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
	supported := typedapi.Members["govet"]
	enable, disable := d.strs(s, "enable"), d.strs(s, "disable")
	var on []string
	for _, n := range supported {
		switch {
		case d.flag(s, "enable-all"):
			if !slices.Contains(disable, n) {
				on = append(on, n)
			}
		case slices.Contains(enable, n):
			on = append(on, n)
		case slices.Contains(disable, n), d.flag(s, "disable-all"):
		case slices.Contains(typedapi.Groups["govet"], n):
			on = append(on, n)
		}
	}
	var notes []string
	if bad := slices.DeleteFunc(slices.Clone(enable), func(n string) bool { return slices.Contains(supported, n) }); len(bad) > 0 {
		notes = append(notes, "unknown analyzers "+strings.Join(bad, ", "))
	}
	if len(d.obj(s, "settings")) > 0 {
		notes = append(notes, "the per-analyzer settings are not read; the analyzers run with their defaults")
	}
	st := Migrated
	if len(notes) > 0 {
		st = Partial
	}
	if slices.Equal(on, typedapi.Groups["govet"]) {
		on = []string{"govet"}
	}
	p.useTyped(source, "govet", on, st, strings.Join(notes, "; "))
	return len(on) > 0
}

func staticcheckChecks(checks []string, family string) []string {
	var all []string
	for _, n := range typedapi.Members["staticcheck"] {
		if family == "" || strings.TrimRight(n, "0123456789") == family {
			all = append(all, n)
		}
	}
	if len(checks) == 0 {
		checks = []string{"all", "-ST1000", "-ST1003", "-ST1016", "-ST1020", "-ST1021", "-ST1022"}
	}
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
	if family == "" && slices.Equal(out, typedapi.Groups["staticcheck"]) {
		return []string{"staticcheck"}
	}
	return out
}
