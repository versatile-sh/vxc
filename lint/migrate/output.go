package migrate

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Output is how a golangci-lint config prints findings: path, order, text parts, the linter of each vxlint rule, and the
// severity section, whose rules carry their text and source patterns already folded for a version 1 config.
type Output struct {
	PathPrefix, PathMode                           string
	SortOrder                                      []string
	Sorted, IssuedLines, LinterName, Stats, Colors bool
	Linters                                        map[string]string
	SeverityDefault                                string
	SeverityRules                                  []SeverityRule
	Formats                                        []Format
}

// SeverityRule is one severity.rules entry: the severity it sets on the findings that match every field it sets.
type SeverityRule struct {
	Linters                                  []string
	Path, PathExcept, Text, Source, Severity string
}

// Format is one output.formats entry: the printer name, its path, stdout or a file, and its printer options.
type Format struct {
	Name, Path               string
	HideLinterName, Extended bool
}

func (p *plan) output(d *doc, m map[string]any, source string) Output {
	o := d.obj(m, "output")
	out := Output{PathMode: d.str(o, "path-mode"), Linters: map[string]string{}}
	if out.PathMode != "" && out.PathMode != "abs" {
		d.failf("path-mode", "unsupported output path mode %q", out.PathMode)
	}
	if v := o["path-prefix"]; v != nil {
		out.PathPrefix = fmt.Sprint(v)
	}
	for _, e := range d.list(o, "sort-order") {
		out.SortOrder = append(out.SortOrder, fmt.Sprint(e))
	}
	if d.str(m, "version") != "2" {
		o = v1Output(d, o)
	}
	text := d.obj(d.obj(o, "formats"), "text")
	out.IssuedLines, out.LinterName, out.Colors = flagOr(d, text, "print-issued-lines", true), flagOr(d, text, "print-linter-name", true), flagOr(d, text, "colors", true)
	if v, ok := o["show-stats"].(map[string]any); ok {
		d.failf("show-stats", "'output.show-stats' expected type 'bool', got unconvertible type '%T', value: '%v'", v, v)
	}
	out.Formats = formats(d, o)
	out.Stats, out.Sorted = flagOr(d, o, "show-stats", true), true
	if out.SortOrder == nil {
		out.SortOrder = []string{"linter", "file"}
	}
	if tab := d.obj(d.obj(o, "formats"), "tab"); tab["colors"] != nil && d.flagStrict(tab, "colors") {
		p.add(source, "output.formats.tab.colors", "", Unsupported, "vxlint prints the tab format without colors")
	}
	for _, l := range slices.Sorted(maps.Keys(p.applied)) {
		if _, ok := out.Linters[p.applied[l]]; !ok {
			out.Linters[p.applied[l]] = l
		}
	}
	out.SeverityDefault, out.SeverityRules = severitySection(d, m)
	return out
}

func severitySection(d *doc, m map[string]any) (string, []SeverityRule) {
	sev := d.obj(m, "severity")
	def := d.str(sev, "default")
	if def == "" {
		def = d.str(sev, "default-severity")
	}
	fold := d.str(m, "version") != "2" && !d.flagStrict(sev, "case-sensitive")
	var rules []SeverityRule
	for _, r := range d.list(sev, "rules") {
		rm, ok := r.(map[string]any)
		if !ok {
			continue
		}
		rule := SeverityRule{Linters: d.strs(rm, "linters"), Path: d.str(rm, "path"), PathExcept: d.str(rm, "path-except"), Text: d.str(rm, "text"), Source: d.str(rm, "source"), Severity: d.str(rm, "severity")}
		if fold {
			rule.Text, rule.Source = caseInsensitive(rule.Text), caseInsensitive(rule.Source)
		}
		rules = append(rules, rule)
	}
	return def, rules
}

func v1Output(d *doc, o map[string]any) map[string]any {
	out := map[string]any{}
	for _, k := range []string{"sort-order", "path-prefix"} {
		if v, ok := o[k]; ok {
			out[k] = v
		}
	}
	var listed []map[string]any
	switch v := o["formats"].(type) {
	case string:
		for item := range strings.SplitSeq(v, ",") {
			name, path, _ := strings.Cut(item, ":")
			listed = append(listed, map[string]any{"format": name, "path": path})
		}
	default:
		for _, e := range d.list(o, "formats") {
			if f, ok := e.(map[string]any); ok {
				listed = append(listed, f)
			}
		}
	}
	name := func(f map[string]any) string { s, _ := f["format"].(string); return s }
	drop := map[int]bool{}
	for _, pair := range [][2]string{{"colored-line-number", "line-number"}, {"colored-tab", "tab"}, {"junit-xml-extended", "junit-xml"}} {
		i := slices.IndexFunc(listed, func(f map[string]any) bool { return name(f) == pair[0] })
		j := slices.IndexFunc(listed, func(f map[string]any) bool { return name(f) == pair[1] })
		if i >= 0 && j >= 0 {
			drop[j] = true
		}
	}
	kept := listed[:0]
	for i, f := range listed {
		if !drop[i] {
			kept = append(kept, f)
		}
	}
	listed = kept
	printing := func(keys ...string) map[string]any {
		m := map[string]any{}
		for _, k := range keys {
			if v, ok := o[k]; ok {
				m[k] = v
			}
		}
		return m
	}
	formats := map[string]any{}
	for _, f := range listed {
		path, _ := f["path"].(string)
		if path == "" {
			path = "stdout"
		}
		var key string
		var m map[string]any
		switch name(f) {
		case "colored-line-number", "line-number":
			key, m = "text", printing("print-linter-name", "print-issued-lines")
			if name(f) == "line-number" {
				m["colors"] = false
			}
		case "colored-tab", "tab":
			key, m = "tab", printing("print-linter-name")
			if name(f) == "tab" {
				m["colors"] = false
			}
		case "junit-xml", "junit-xml-extended":
			key, m = "junit-xml", map[string]any{}
			if name(f) == "junit-xml-extended" {
				m["extended"] = true
			}
		case "json", "html", "checkstyle", "code-climate", "teamcity", "sarif":
			key, m = name(f), map[string]any{}
		default:
			continue
		}
		m["path"] = path
		formats[key] = m
	}
	if len(formats) > 0 {
		out["formats"] = formats
	}
	return out
}

func formats(d *doc, o map[string]any) []Format {
	f := d.obj(o, "formats")
	var out []Format
	for _, name := range formatOrder(d.data, f) {
		e := d.obj(f, name)
		out = append(out, Format{Name: name, Path: d.str(e, "path"), HideLinterName: name == "tab" && !flagOr(d, e, "print-linter-name", true), Extended: name == "junit-xml" && flagOr(d, e, "extended", false)})
	}
	return out
}

func formatOrder(data []byte, f map[string]any) []string {
	var root yaml.Node
	var written []string
	if yaml.Unmarshal(data, &root) == nil && len(root.Content) > 0 {
		written = keysOf(child(child(root.Content[0], "output"), "formats"))
	}
	rest := slices.Sorted(func(yield func(string) bool) {
		for k := range f {
			if !slices.Contains(written, k) && !yield(k) {
				return
			}
		}
	})
	return append(slices.DeleteFunc(written, func(n string) bool { _, ok := f[n]; return !ok }), rest...)
}

func child(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func keysOf(n *yaml.Node) []string {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	var out []string
	for i := 0; i < len(n.Content); i += 2 {
		out = append(out, n.Content[i].Value)
	}
	return out
}

func flagOr(d *doc, m map[string]any, key string, def bool) bool {
	if m[key] == nil {
		return def
	}
	return d.flagStrict(m, key)
}
