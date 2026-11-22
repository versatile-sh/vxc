package config_test

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/config"
)

type node struct {
	Description string          `json:"description"`
	Properties  map[string]node `json:"properties"`
}

func keys(t reflect.Type) []string {
	var out []string
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("yaml"), ",")
		if name != "-" && t.Field(i).IsExported() {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func compare(t *testing.T, at string, n node, typ reflect.Type) {
	t.Helper()
	if got, want := slices.Sorted(maps.Keys(n.Properties)), keys(typ); !slices.Equal(got, want) {
		t.Errorf("%s: docs/vxc.schema.json lists %v, the type has %v", at, got, want)
	}
	for i := range typ.NumField() {
		f := typ.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		child, ok := n.Properties[name]
		if !ok {
			continue
		}
		if child.Properties == nil && !strings.Contains(child.Description, "Configurable") {
			t.Errorf("%s.%s: the description must say it is configurable", at, name)
		}
		if f.Type.Kind() == reflect.Struct && child.Properties != nil {
			compare(t, at+"."+name, child, f.Type)
		}
	}
}

func TestSchemaFmtSectionMatchesTheConfig(t *testing.T) {
	raw, err := os.ReadFile("../../docs/vxc.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema node
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	compare(t, "fmt", schema.Properties["fmt"], reflect.TypeFor[config.Config]())
}
