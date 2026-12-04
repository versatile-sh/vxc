package migrate

import (
	"maps"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/nolint"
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
	supported := typedapi.Members()["govet"]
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
		case slices.Contains(typedapi.Groups()["govet"], n):
			on = append(on, n)
		}
	}
	var notes []string
	if bad := slices.DeleteFunc(slices.Clone(enable), func(n string) bool { return slices.Contains(supported, n) }); len(bad) > 0 {
		notes = append(notes, "unknown analyzers "+strings.Join(bad, ", "))
	}
	notes = append(notes, p.govetSettings(d, d.obj(s, "settings"))...)
	st := Migrated
	if len(notes) > 0 {
		st = Partial
	}
	if slices.Equal(on, typedapi.Groups()["govet"]) {
		on = []string{"govet"}
	}
	p.useTyped(source, "govet", on, st, strings.Join(notes, "; "))
	return len(on) > 0
}

func (p *plan) govetSettings(d *doc, settings map[string]any) []string {
	var notes []string
	for _, name := range slices.Sorted(maps.Keys(settings)) {
		opts := d.obj(settings, name)
		if _, err := typedapi.GovetFlags(name, opts); err != nil {
			notes = append(notes, err.Error()+"; the analyzer runs with its defaults")
			continue
		}
		if len(opts) == 0 {
			continue
		}
		if p.typedOpts == nil {
			p.typedOpts = map[string]map[string]any{}
		}
		p.typedOpts[name] = opts
	}
	return notes
}

func staticcheckSettingsIgnored(s map[string]any) bool {
	for _, k := range []string{"checks", "initialisms", "dot-import-whitelist", "http-status-code-whitelist"} {
		if s[k] == nil {
			return false
		}
	}
	return true
}

func staticcheckListed(d *doc, s map[string]any) []string {
	if s["checks"] == nil || staticcheckSettingsIgnored(s) {
		return nil
	}
	if checks := d.strs(s, "checks"); checks != nil {
		return checks
	}
	return []string{}
}

func (p *plan) staticcheckSettings(s map[string]any) {
	p.ignoreStaticcheckConf()
	if staticcheckSettingsIgnored(s) {
		return
	}
	for _, k := range []string{"initialisms", "dot-import-whitelist", "http-status-code-whitelist"} {
		if v, ok := s[k]; ok {
			p.typedOpts["staticcheck"][k] = v
		}
	}
}

func (p *plan) ignoreStaticcheckConf() {
	if p.typedOpts == nil {
		p.typedOpts = map[string]map[string]any{}
	}
	if p.typedOpts["staticcheck"] == nil {
		p.typedOpts["staticcheck"] = map[string]any{}
	}
}

func matchCheck(c, n string) bool {
	prefix, glob := strings.CutSuffix(c, "*")
	switch {
	case c == "all" || c == "*":
		return true
	case !glob:
		return c == n
	case !strings.ContainsAny(prefix, "0123456789"):
		return strings.TrimRight(n, "0123456789") == prefix
	}
	return strings.HasPrefix(n, prefix)
}

func staticcheckChecks(checks []string, family string) []string {
	var all []string
	for _, n := range typedapi.Members()["staticcheck"] {
		if family == "" || strings.TrimRight(n, "0123456789") == family {
			all = append(all, n)
		}
	}
	if checks == nil {
		checks = []string{"all", "-ST1000", "-ST1003", "-ST1016", "-ST1020", "-ST1021", "-ST1022"}
	}
	on := map[string]bool{}
	for _, c := range checks {
		neg := strings.HasPrefix(c, "-")
		c = strings.TrimPrefix(c, "-")
		for _, n := range all {
			if matchCheck(c, n) {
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
	if family == "" && slices.Equal(out, typedapi.Groups()["staticcheck"]) {
		return []string{"staticcheck"}
	}
	return out
}

func (p *plan) nolintlint(d *doc, s map[string]any, use func(string, string, Status, string)) {
	o := nolint.Options{AllowUnused: d.flag(s, "allow-unused"), RequireExplanation: d.flag(s, "require-explanation"), RequireSpecific: d.flag(s, "require-specific")}
	o.AllowNoExplanation = d.weakStrs(s, "allow-no-explanation")
	if o.AllowUnused || o.Style() || len(o.AllowNoExplanation) > 0 {
		p.nolint = &o
	}
	use("nolintlint", "nolint-unused", Migrated, "")
}
