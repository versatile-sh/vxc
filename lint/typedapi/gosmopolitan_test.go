package typedapi_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestGosmopolitanSettingsAreDecodedLoosely(t *testing.T) {
	for _, c := range []struct {
		name string
		in   map[string]any
		want typedapi.GosmopolitanSettings
		err  string
	}{
		{"defaults", nil, typedapi.GosmopolitanSettings{WatchForScripts: []string{"Han"}}, ""},
		{"empty list is Han", map[string]any{"watch-for-scripts": []any{}}, typedapi.GosmopolitanSettings{WatchForScripts: []string{"Han"}}, ""},
		{"scalar is a list", map[string]any{"watch-for-scripts": "Cyrillic", "escape-hatches": "p.T"}, typedapi.GosmopolitanSettings{WatchForScripts: []string{"Cyrillic"}, EscapeHatches: []string{"p.T"}}, ""},
		{"integer hatch is its text", map[string]any{"escape-hatches": 1}, typedapi.GosmopolitanSettings{WatchForScripts: []string{"Han"}, EscapeHatches: []string{"1"}}, ""},
		{"unknown keys are ignored", map[string]any{"ignore-tests": true, "watch-scripts": []any{"x"}}, typedapi.GosmopolitanSettings{WatchForScripts: []string{"Han"}}, ""},
		{"string true", map[string]any{"allow-time-local": "T"}, typedapi.GosmopolitanSettings{AllowTimeLocal: true, WatchForScripts: []string{"Han"}}, ""},
		{"negative number is true", map[string]any{"allow-time-local": -1}, typedapi.GosmopolitanSettings{AllowTimeLocal: true, WatchForScripts: []string{"Han"}}, ""},
		{"fraction is true", map[string]any{"allow-time-local": 0.5}, typedapi.GosmopolitanSettings{AllowTimeLocal: true, WatchForScripts: []string{"Han"}}, ""},
		{"zero and empty are false", map[string]any{"allow-time-local": ""}, typedapi.GosmopolitanSettings{WatchForScripts: []string{"Han"}}, ""},
		{"yes is not a bool", map[string]any{"allow-time-local": "yes"}, typedapi.GosmopolitanSettings{}, `cannot parse 'linters.settings.gosmopolitan.allow-time-local' as bool: strconv.ParseBool: parsing "yes": invalid syntax`},
		{"list is not a bool", map[string]any{"allow-time-local": []any{true}}, typedapi.GosmopolitanSettings{}, "expected type 'bool', got unconvertible type '[]interface {}'"},
		{"map is not a script", map[string]any{"watch-for-scripts": []any{map[string]any{}}}, typedapi.GosmopolitanSettings{}, "'linters.settings.gosmopolitan.watch-for-scripts[0]' expected type 'string'"},
		{"scripts are case sensitive", map[string]any{"watch-for-scripts": []any{"han"}}, typedapi.GosmopolitanSettings{}, "gosmopolitan: invalid Unicode script name: han"},
		{"integer script", map[string]any{"watch-for-scripts": []any{1}}, typedapi.GosmopolitanSettings{}, "gosmopolitan: invalid Unicode script name: 1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := typedapi.DecodeGosmopolitan(c.in)
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Fatalf("err = %v, want %q", err, c.err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %+v, %v; want %+v", got, err, c.want)
			}
		})
	}
}

func TestGosmopolitanMapKeepsOnlyWhatDiffersFromTheDefaults(t *testing.T) {
	s, _ := typedapi.DecodeGosmopolitan(map[string]any{"allow-time-local": 1, "watch-for-scripts": []any{"Han"}, "escape-hatches": "a.B"})
	if got := s.Map(); !reflect.DeepEqual(got, map[string]any{"allow-time-local": true, "escape-hatches": []string{"a.B"}}) {
		t.Fatalf("map = %v", got)
	}
}
