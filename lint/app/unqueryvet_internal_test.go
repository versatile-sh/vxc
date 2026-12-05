package app

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestUnqueryvetGetsTypesOnlyWhenAnotherLinterOfTheRunLoadsThem(t *testing.T) {
	rule := func(name string) []port.SyntaxRule {
		return slices.DeleteFunc(rules.Default(), func(r port.SyntaxRule) bool { return r.Name() != name })
	}
	for _, tc := range []struct {
		name      string
		typed     []string
		chosen    []port.SyntaxRule
		delegated []string
		opts      map[string]any
		want      bool
	}{
		{"alone", []string{"unqueryvet"}, nil, nil, nil, false},
		{"with errcheck", []string{"unqueryvet", "errcheck"}, nil, nil, nil, true},
		{"with a syntax linter", []string{"unqueryvet", "asciicheck", "whitespace"}, nil, nil, nil, false},
		{"with govet", []string{"unqueryvet", "printf"}, nil, nil, nil, true},
		{"with a vxc-only analyzer", []string{"unqueryvet", "errstring"}, nil, nil, nil, false},
		{"with a delegated formatter", []string{"unqueryvet"}, nil, []string{"gofmt"}, nil, false},
		{"with a delegated plugin", []string{"unqueryvet"}, nil, []string{"myplugin"}, nil, true},
		{"with named-result, nonamedreturns in golangci-lint", []string{"unqueryvet"}, rule("named-result"), nil, nil, true},
		{"with no-init, gochecknoinits in golangci-lint", []string{"unqueryvet"}, rule("no-init"), nil, nil, false},
		{"with forbid-call, a vxc rule", []string{"unqueryvet"}, rule("forbid-call"), nil, nil, false},
		{"a written false next to errcheck", []string{"unqueryvet", "errcheck"}, nil, nil, map[string]any{typedapi.UnqueryvetTypesInfo: false}, true},
		{"a written true alone", []string{"unqueryvet"}, nil, nil, map[string]any{typedapi.UnqueryvetTypesInfo: true, "check-n1": true}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			as, err := typedapi.Select(tc.typed)
			if err != nil {
				t.Fatal(err)
			}
			var opts map[string]map[string]any
			if tc.opts != nil {
				opts = map[string]map[string]any{"unqueryvet": tc.opts}
			}
			got := typedSettings(opts, as, tc.chosen, tc.delegated)
			if v := got["unqueryvet"][typedapi.UnqueryvetTypesInfo]; v != tc.want {
				t.Fatalf("%s = %v, want %t", typedapi.UnqueryvetTypesInfo, v, tc.want)
			}
			if tc.opts != nil && tc.opts[typedapi.UnqueryvetTypesInfo] == got["unqueryvet"][typedapi.UnqueryvetTypesInfo] {
				t.Fatal("the config's own map was changed")
			}
		})
	}
}

func TestTypedSettingsLeaveRunsWithoutUnqueryvetAlone(t *testing.T) {
	as, err := typedapi.Select([]string{"errcheck"})
	if err != nil {
		t.Fatal(err)
	}
	opts := map[string]map[string]any{"errcheck": {"check-blank": true}}
	if got := typedSettings(opts, as, nil, nil); len(got) != 1 || got["unqueryvet"] != nil {
		t.Fatalf("typedSettings = %v, want the config's options alone", got)
	}
}
