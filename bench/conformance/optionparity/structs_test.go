package optionparity

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
)

func TestBuildKeepsPropertiesBesideOneOfAndAddsRuntimeKeys(t *testing.T) {
	schema := []byte(`{"properties": {"linters": {"properties": {"settings": {"properties": {
		"h": {"type": "object", "oneOf": [{"required": ["a"]}, {"required": ["b"]}], "properties": {"a": {"type": "string"}, "b": {"type": "string"}}},
		"p": {"type": "object", "properties": {"off": {"type": "array", "items": {"enum": ["X"]}}}}
	}}}}}}`)
	structs := map[string][]byte{"s.go": []byte(`package config
type LintersSettings struct {
	FormatterSettings ` + "`mapstructure:\"-\"`" + `
	H HSettings ` + "`mapstructure:\"h\"`" + `
	P PSettings ` + "`mapstructure:\"p\"`" + `
}
type FormatterSettings struct{}
type HSettings struct {
	A string ` + "`mapstructure:\"a\"`" + `
	B string ` + "`mapstructure:\"b\"`" + `
	Only []string ` + "`mapstructure:\"only\"`" + `
}
type PSettings struct {
	Off []string ` + "`mapstructure:\"off\"`" + `
}
`)}
	values := []ValueSource{{Linter: "p", Path: "off[]", Var: "Names", Data: []byte("package p\nvar Names []string\nfunc init() { Names = []string{\"X\", \"lintY\"} }\n")}}
	cov := coverage.Inventory{Linters: []coverage.Linter{{Name: "h", Kind: "linter", Status: coverage.Native}, {Name: "p", Kind: "linter", Status: coverage.Native}}}
	inv, err := Build(Sources{Schema: schema, Structs: structs, Values: values}, cov, Ported())
	if err != nil {
		t.Fatal(err)
	}
	ids := func(name string) []string {
		l, _ := inv.Find(name)
		var out []string
		for _, p := range l.Points {
			out = append(out, p.ID)
		}
		return out
	}
	if got, want := ids("h"), []string{"a", "b", "only[]"}; !slices.Equal(got, want) {
		t.Errorf("h points = %q, want %q", got, want)
	}
	if got, want := ids("p"), []string{"off[]=X", "off[]=lintY"}; !slices.Equal(got, want) {
		t.Errorf("p points = %q, want %q", got, want)
	}
}

func TestWithoutRemovesTheKeyEverywhereOnItsPath(t *testing.T) {
	got := Without(map[string]any{"keep": 1, "rules": []any{map[string]any{"id": "x", "action": "y"}}, "m": map[string]any{"k": map[string]any{"case": "camel", "x": 1}}}, "rules[].action")
	if y := settingsYAML(got); y != "keep: 1\nm:\n    k:\n        case: camel\n        x: 1\nrules:\n    - id: x\n" {
		t.Errorf("Without(rules[].action) = %s", y)
	}
	if y := settingsYAML(Without(map[string]any{"m": map[string]any{"k": map[string]any{"case": "camel"}}}, "m.*.case")); y != "m:\n    k: {}\n" {
		t.Errorf("Without(m.*.case) = %s", y)
	}
}
