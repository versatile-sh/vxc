package optionparity

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Table says how to probe the points of one linter: where its fixtures are and which values to try where the schema
// does not settle one (strings, map keys, list items that need sibling keys).
type Table struct {
	// Upstream is the folder of golangci-lint's pkg/golinters holding the linter's testdata; Match keeps the files whose
	// name contains it.
	Upstream, Match string
	// Repo lists folders of this repository whose packages are fixtures too, relative to the repository root.
	Repo []string
	// Keys are the map keys to try for a "*" segment, by the path up to and including it.
	Keys map[string][]string
	// Required are the keys an item or map value always carries, by the path of the item ("x[]") or value ("x.*").
	// The value "$pkg" stands for each fixture package in turn, as a path relative to the module.
	Required map[string]map[string]any
	// With adds keys next to a leaf, in its base and its variant, by the leaf's path.
	With map[string]map[string]any
	// Context is merged into the settings of every probe of the points under a top-level key.
	Context map[string]map[string]any
	// Values are the values to try for a leaf the schema gives no enum for, by its path.
	Values map[string][]any
	// Cases are recordings of settings no point of the schema reaches, by name: a value of another YAML type, a null
	// item, a value the default hides, an import only the peer's own tables tell apart.
	Cases map[string]Case
}

// Case is one recording outside the inventory: the settings and the package of testdata/cases/<linter>.txtar they run on.
// A Native case replays with -delegate=false, so it passes only when vxlint matches golangci-lint without running it.
type Case struct {
	Unit     string
	Settings map[string]any
	Native   bool
}

// Probes are the probe tables of the linters the recorder covers; every other native linter is allowlisted.
var Probes = map[string]Table{
	"wrapcheck": {
		Upstream: "wrapcheck",
		Values: map[string][]any{
			"extra-ignore-sigs[]":        {".Marshal(", ".Open("},
			"ignore-sigs[]":              {".Marshal(", ".Open("},
			"ignore-sig-regexps[]":       {`\.Marshal\(`, `\.Open\(`},
			"ignore-package-globs[]":     {"encoding/*", "os"},
			"ignore-interface-regexps[]": {"^I$", ".*"},
		},
	},
	"tagliatelle": {
		Upstream: "tagliatelle",
		Keys: map[string][]string{
			"case.rules.*":          tagNames,
			"case.extended-rules.*": tagNames,
			"case.extended-rules.*.initialism-overrides.*":             {"LHS", "RHS", "AWS", "ID", "URL"},
			"case.overrides[].rules.*":                                 tagNames,
			"case.overrides[].extended-rules.*":                        tagNames,
			"case.overrides[].extended-rules.*.initialism-overrides.*": {"LHS", "RHS", "AWS", "ID", "URL"},
		},
		Required: map[string]map[string]any{
			"case.extended-rules.*":             {"case": "camel"},
			"case.overrides[]":                  {"pkg": "$pkg"},
			"case.overrides[].extended-rules.*": {"case": "camel"},
		},
		With: map[string]map[string]any{
			"case.extended-rules.*.initialism-overrides.*":             {"extra-initialisms": true},
			"case.overrides[].extended-rules.*.initialism-overrides.*": {"extra-initialisms": true},
			"case.overrides[].pkg":                                     {"ignore": true},
		},
		Values: map[string][]any{
			"case.ignored-fields[]":             {"CommonServiceFooItem", "Name", "ID"},
			"case.overrides[].ignored-fields[]": {"CommonServiceFooItem", "Name", "ID"},
			"case.overrides[].pkg":              {"$pkg"},
		},
	},
	"wsl_v5": {
		Upstream: "wsl",
		Match:    "v5",
		Repo:     []string{"lint/typed/native/wslv5/testdata/src"},
		Context: map[string]map[string]any{
			"enable":  {"default": "none"},
			"disable": {"default": "all"},
		},
		Values: map[string][]any{
			"branch-max-lines":      {1, 3, 5, 10},
			"case-max-lines":        {1, 2, 3, 5},
			"cuddle-max-statements": {0, 2, 3, 5},
		},
	},
	"exhaustruct_v5": {
		Upstream: "exhaustruct",
		Match:    "v5",
		Values: map[string][]any{
			"enforce-patterns[]":     {`.*\.ExhaustructCustom`, `.*\.ExhaustructCustom[\d]{1,2}`, ".*"},
			"ignore-patterns[]":      {`.*\.ExhaustructCustom`, `.*\.ExhaustructCustom[\d]{1,2}`, ".*"},
			"optional-patterns[]":    {`.*\.ExhaustructCustom`, `.*\.ExhaustructCustom[\d]{1,2}`, ".*"},
			"allow-empty-patterns[]": {`.*\.ExhaustructCustom`, `.*\.ExhaustructCustom[\d]{1,2}`, ".*"},
		},
	},
	"musttag": {
		Upstream: "musttag",
		Required: map[string]map[string]any{
			"functions[]": {"name": "example.com/m/x-enc.Encode", "tag": "enc", "arg-pos": 1},
		},
		Values: map[string][]any{
			"functions[].name":    {"example.com/m/x-enc.Encode"},
			"functions[].tag":     {"json", "xml"},
			"functions[].arg-pos": {0},
		},
	},
	"gofumpt": {
		Upstream: "gofumpt",
		Values: map[string][]any{
			"module-path": {"example.com/m", "github.com/golangci/golangci-lint"},
		},
	},
	"gci": {
		Upstream: "gci",
		With: map[string]map[string]any{
			"custom-order": {"sections": []any{"standard", "prefix(example.com/m/x-orders/b)", "default"}},
			"no-lex-order": {"sections": []any{"standard", "prefix(example.com/m/x-orders/b)", "prefix(example.com/m/x-orders/a)"}},
		},
		Values: map[string][]any{
			"sections[]": {"prefix(example.com/m)", "prefix(github.com)", "prefix(golang.org)"},
		},
		Cases: map[string]Case{
			"sections-one-standard":   {Unit: "tail", Settings: map[string]any{"sections": []any{"standard"}}, Native: true},
			"sections-one-prefix":     {Unit: "tail", Settings: map[string]any{"sections": []any{"prefix(example.com)"}}, Native: true},
			"sections-null-item":      {Unit: "sorted", Settings: map[string]any{"sections": []any{"default", nil}}},
			"sections-null-first":     {Unit: "sorted", Settings: map[string]any{"sections": []any{nil, "default"}}},
			"sections-scalar":         {Unit: "sorted", Settings: map[string]any{"sections": "default"}},
			"sections-scalar-list":    {Unit: "tail", Settings: map[string]any{"sections": "prefix(example.com),default"}},
			"sections-bool":           {Unit: "sorted", Settings: map[string]any{"sections": []any{true}}, Native: true},
			"standard-table":          {Unit: "simd", Settings: map[string]any{"sections": []any{"standard"}}},
			"standard-table-defaults": {Unit: "simd"},
		},
	},
	"gofmt": {
		Upstream: "gofmt",
		Required: map[string]map[string]any{
			"rewrite-rules[]": {"pattern": "interface{}", "replacement": "any"},
		},
		Values: map[string][]any{
			"rewrite-rules[].pattern":     {"interface{}", "a[b:len(a)]"},
			"rewrite-rules[].replacement": {"any"},
		},
	},
	"goimports": {
		Upstream: "goimports",
		Values: map[string][]any{
			"local-prefixes[]": {"example.com/m", "github.com/golangci/golangci-lint", "golang.org"},
		},
	},
}

var tagNames = []string{"json", "yaml", "xml", "toml", "bson", "avro", "mapstructure", "header", "envconfig", "env", "db"}

// Probe is one way to change a point: the settings without it and with it; the point is live when golangci-lint's
// output differs between the two.
type Probe struct {
	Base, Variant map[string]any
}

// Probes lists the probes of p in the order the recorder tries them; pkgs are the fixture packages "$pkg" expands to.
func (t Table) Probes(p Point, pkgs []string) []Probe {
	values := t.leafValues(p)
	segs := strings.Split(p.Path, ".")
	var out []Probe
	for _, v := range values {
		for _, keys := range t.keyChoices(segs) {
			for _, pkg := range orOne(pkgs) {
				base, variant := t.build(segs, keys, v, pkg)
				ctx := t.Context[strings.TrimSuffix(segs[0], "[]")]
				if equal(base, variant) {
					base = map[string]any{}
				}
				out = append(out, Probe{Base: merge(ctx, base), Variant: merge(ctx, variant)})
				if !t.usesPkg(segs) {
					break
				}
			}
		}
	}
	return out
}

func orOne(s []string) []string {
	if len(s) == 0 {
		return []string{""}
	}
	return s
}

func (t Table) usesPkg(segs []string) bool {
	for i := range segs {
		prefix := strings.Join(segs[:i+1], ".")
		for _, v := range t.Required[prefix] {
			if v == "$pkg" {
				return true
			}
		}
	}
	for _, v := range t.Values[strings.Join(segs, ".")] {
		if v == "$pkg" {
			return true
		}
	}
	return false
}

func (t Table) leafValues(p Point) []any {
	switch {
	case p.Value != nil:
		return []any{*p.Value}
	case p.Type == "boolean":
		var def bool
		_ = json.Unmarshal(p.Default, &def)
		return []any{!def}
	}
	return t.Values[strings.TrimSuffix(p.Path, "[]")+suffix(p.Path)]
}

func suffix(path string) string {
	if strings.HasSuffix(path, "[]") {
		return "[]"
	}
	return ""
}

func (t Table) keyChoices(segs []string) [][]string {
	out := [][]string{nil}
	for i, s := range segs {
		if s != "*" {
			continue
		}
		cands := t.Keys[strings.Join(segs[:i+1], ".")]
		if len(cands) == 0 {
			cands = []string{"x"}
		}
		var next [][]string
		for _, prev := range out {
			for _, c := range cands {
				next = append(next, append(append([]string(nil), prev...), c))
			}
		}
		out = next
	}
	return out
}

func (t Table) build(segs, keys []string, leaf any, pkg string) (base, variant map[string]any) {
	path := strings.Join(segs, ".")
	var baseLeaf any
	hasBaseLeaf := false
	if len(segs) > 1 {
		parent := containerPath(segs)
		if r, ok := t.Required[parent][strings.TrimSuffix(segs[len(segs)-1], "[]")]; ok {
			baseLeaf, hasBaseLeaf = r, true
		}
	}
	variant = t.nest(segs, keys, leaf, true, pkg, path)
	base = t.nest(segs, keys, baseLeaf, hasBaseLeaf, pkg, path)
	prune(base)
	return base, variant
}

func prune(m map[string]any) bool {
	for k, v := range m {
		switch v := v.(type) {
		case map[string]any:
			if prune(v) {
				delete(m, k)
			}
		case []any:
			if len(v) == 1 {
				if e, ok := v[0].(map[string]any); ok && prune(e) {
					delete(m, k)
				}
			}
		}
	}
	return len(m) == 0
}

func containerPath(segs []string) string {
	return strings.Join(segs[:len(segs)-1], ".")
}

func (t Table) nest(segs, keys []string, leaf any, withLeaf bool, pkg, leafPath string) map[string]any {
	root := map[string]any{}
	cur := root
	star := 0
	for i, s := range segs {
		prefix := strings.Join(segs[:i+1], ".")
		last := i == len(segs)-1
		if last {
			for k, v := range t.With[leafPath] {
				if _, set := cur[k]; !set {
					cur[k] = v
				}
			}
			if !withLeaf {
				return root
			}
			name := strings.TrimSuffix(s, "[]")
			if s == "*" {
				name = keys[star]
			}
			if strings.HasSuffix(s, "[]") {
				cur[name] = []any{expand(leaf, pkg)}
			} else {
				cur[name] = expand(leaf, pkg)
			}
			return root
		}
		next := map[string]any{}
		for k, v := range t.Required[prefix] {
			next[k] = expand(v, pkg)
		}
		switch {
		case s == "*":
			cur[keys[star]] = next
			star++
		case strings.HasSuffix(s, "[]"):
			cur[strings.TrimSuffix(s, "[]")] = []any{next}
		default:
			cur[s] = next
		}
		cur = next
	}
	return root
}

func expand(v any, pkg string) any {
	if v == "$pkg" {
		return pkg
	}
	return v
}

func merge(ctx, m map[string]any) map[string]any {
	out := maps.Clone(m)
	if out == nil {
		out = map[string]any{}
	}
	for k, v := range ctx {
		if _, set := out[k]; !set {
			out[k] = v
		}
	}
	return out
}

func equal(a, b map[string]any) bool {
	return settingsYAML(a) == settingsYAML(b)
}

func settingsYAML(m map[string]any) string {
	if len(m) == 0 {
		return ""
	}
	b, err := yaml.Marshal(m)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// Config is the .golangci.yml that enables only the linter, with the settings and no cap on the issues printed.
func Config(l Linter, settings map[string]any) string {
	var b strings.Builder
	b.WriteString("version: \"2\"\nlinters:\n  default: none\n")
	if l.Section == "linters" {
		fmt.Fprintf(&b, "  enable: [%s]\n", l.Name)
		writeSettings(&b, l.Name, settings)
	} else {
		fmt.Fprintf(&b, "formatters:\n  enable: [%s]\n", l.Name)
		writeSettings(&b, l.Name, settings)
	}
	b.WriteString("issues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n")
	return b.String()
}

func writeSettings(b *strings.Builder, name string, settings map[string]any) {
	y := settingsYAML(settings)
	if y == "" {
		return
	}
	fmt.Fprintf(b, "  settings:\n    %s:\n", name)
	for line := range strings.SplitSeq(strings.TrimRight(y, "\n"), "\n") {
		b.WriteString("      " + line + "\n")
	}
}
