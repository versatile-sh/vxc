package migrate

import (
	"fmt"
	"maps"
	"slices"
)

// Output is how a golangci-lint config prints findings: path, order, text parts, and the linter of each vxlint rule and its severity.
type Output struct {
	PathPrefix, PathMode                           string
	SortOrder                                      []string
	Sorted, IssuedLines, LinterName, Stats, Colors bool
	Linters, Severity                              map[string]string
}

func (p *plan) output(d *doc, m map[string]any, source string) Output {
	o := d.obj(m, "output")
	out := Output{PathMode: d.str(o, "path-mode"), Linters: map[string]string{}, Severity: map[string]string{}}
	if out.PathMode != "" && out.PathMode != "abs" {
		d.failf("path-mode", "unsupported output path mode %q", out.PathMode)
	}
	if v := o["path-prefix"]; v != nil {
		out.PathPrefix = fmt.Sprint(v)
	}
	for _, e := range d.list(o, "sort-order") {
		out.SortOrder = append(out.SortOrder, fmt.Sprint(e))
	}
	if d.str(m, "version") == "2" {
		text := d.obj(d.obj(o, "formats"), "text")
		out.IssuedLines, out.LinterName, out.Colors = flagOr(d, text, "print-issued-lines", true), flagOr(d, text, "print-linter-name", true), flagOr(d, text, "colors", true)
		if v, ok := o["show-stats"].(map[string]any); ok {
			d.failf("show-stats", "'output.show-stats' expected type 'bool', got unconvertible type '%T', value: '%v'", v, v)
		}
		out.Stats, out.Sorted = flagOr(d, o, "show-stats", true), true
		if out.SortOrder == nil {
			out.SortOrder = []string{"linter", "file"}
		}
		tab := d.obj(d.obj(o, "formats"), "tab")
		for _, k := range []string{"print-linter-name", "colors"} {
			if tab[k] != nil {
				d.flagStrict(tab, k)
				p.add(source, "output.formats.tab."+k, "", Migrated, "vxlint has no tab format")
			}
		}
	} else {
		out.IssuedLines, out.LinterName = flagOr(d, o, "print-issued-lines", true), flagOr(d, o, "print-linter-name", true)
		out.Stats, out.Sorted = flagOr(d, o, "show-stats", false), flagOr(d, o, "sort-results", false)
		if out.SortOrder != nil && !out.Sorted {
			d.failf("sort-order", "sort-results should be 'true' to use sort-order")
		}
		if out.SortOrder == nil {
			out.SortOrder = []string{"file"}
		}
	}
	for _, l := range slices.Sorted(maps.Keys(p.applied)) {
		if _, ok := out.Linters[p.applied[l]]; !ok {
			out.Linters[p.applied[l]] = l
		}
	}
	sev := d.obj(m, "severity")
	out.Severity[""] = d.str(sev, "default")
	if out.Severity[""] == "" {
		out.Severity[""] = d.str(sev, "default-severity")
	}
	for _, r := range d.list(sev, "rules") {
		if rm, ok := r.(map[string]any); ok && rm["path"] == nil && rm["path-except"] == nil && rm["text"] == nil && rm["source"] == nil {
			for _, l := range d.strs(rm, "linters") {
				if _, ok := out.Severity[l]; !ok {
					out.Severity[l] = d.str(rm, "severity")
				}
			}
		}
	}
	return out
}

func flagOr(d *doc, m map[string]any, key string, def bool) bool {
	if m[key] == nil {
		return def
	}
	return d.flagStrict(m, key)
}
