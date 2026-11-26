package typedapi_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestDecodeIfaceReadsSettingsAsGolangciLintDoes(t *testing.T) {
	cases := []struct {
		name string
		in   map[string]any
		want typedapi.IfaceSettings
	}{
		{"empty", nil, typedapi.IfaceSettings{Enable: []string{"identical"}, Flags: map[string]map[string]string{}}},
		{"empty list", map[string]any{"enable": []any{}}, typedapi.IfaceSettings{Enable: []string{"identical"}, Flags: map[string]map[string]string{}}},
		{"scalar is a list", map[string]any{"enable": "unused"}, typedapi.IfaceSettings{Enable: []string{"unused"}, Flags: map[string]map[string]string{}}},
		{"unknown name enables nothing", map[string]any{"enable": []any{"nope", "Unused"}}, typedapi.IfaceSettings{Flags: map[string]map[string]string{}}},
		{"sorted and deduplicated", map[string]any{"enable": []any{"unusedmethod", "opaque", "unusedmethod"}}, typedapi.IfaceSettings{Enable: []string{"opaque", "unusedmethod"}, Flags: map[string]map[string]string{}}},
		{"exclude list is joined", map[string]any{
			"enable":   []any{"unused"},
			"settings": map[string]any{"unused": map[string]any{"exclude": []any{"a", "b"}}},
		}, typedapi.IfaceSettings{Enable: []string{"unused"}, Flags: map[string]map[string]string{"unused": {"exclude": "a,b"}}}},
		{"empty settings entries are ignored", map[string]any{
			"enable":   []any{"unused"},
			"settings": map[string]any{"foo": map[string]any{}, "unusedmethod": nil},
		}, typedapi.IfaceSettings{Enable: []string{"unused"}, Flags: map[string]map[string]string{}}},
		{"nerd as a number", map[string]any{
			"enable":   []any{"identical"},
			"settings": map[string]any{"identical": map[string]any{"nerd": 1}},
		}, typedapi.IfaceSettings{Enable: []string{"identical"}, Flags: map[string]map[string]string{"identical": {"nerd": "1"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := typedapi.DecodeIface(c.in)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %#v, want %#v", got, c.want)
			}
		})
	}
}

func TestDecodeIfaceRefusesWhatGolangciLintRefuses(t *testing.T) {
	cases := []struct {
		name string
		in   map[string]any
		want string
	}{
		{"unknown key", map[string]any{"no-such-key": true}, "unknown key"},
		{"settings of an analyzer that is off", map[string]any{
			"enable":   []any{"unused"},
			"settings": map[string]any{"identical": map[string]any{"exclude": []any{"a"}}},
		}, `settings key "identical" must be valid analyzer name, valid analyzers: [unused]`},
		{"unknown analyzer", map[string]any{"settings": map[string]any{"foo": map[string]any{"a": 1}}}, `settings key "foo" must be valid analyzer name, valid analyzers: [identical]`},
		{"flag the analyzer lacks", map[string]any{
			"enable":   []any{"unused"},
			"settings": map[string]any{"unused": map[string]any{"bogus": 1}},
		}, `analyzer doesn't have setting "bogus", valid settings: [exclude nerd]`},
		{"exclude on identical", map[string]any{
			"settings": map[string]any{"identical": map[string]any{"exclude": []any{"a"}}},
		}, `analyzer doesn't have setting "exclude", valid settings: [nerd]`},
		{"nerd not a bool", map[string]any{
			"enable":   []any{"unused"},
			"settings": map[string]any{"unused": map[string]any{"nerd": "maybe"}},
		}, `failed to set analyzer setting "nerd" with value "maybe": parse error`},
		{"settings entry not a map", map[string]any{"settings": map[string]any{"unused": 5}}, "expected a map"},
		{"enable entry is a map", map[string]any{"enable": map[string]any{"a": 1}}, "expected type 'string'"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := typedapi.DecodeIface(c.in)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want one containing %q", err, c.want)
			}
		})
	}
}
