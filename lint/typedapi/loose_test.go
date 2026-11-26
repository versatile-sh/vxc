package typedapi_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestLooseSettingsAreDecodedAsGolangciLintDecodesThem(t *testing.T) {
	logOn := typedapi.LoggercheckSettings{Kitlog: true, Klog: true, Logr: true, Slog: true, Zap: true}
	for _, c := range []struct {
		name string
		got  func() (any, error)
		want any
		err  string
	}{
		{"loggercheck defaults", func() (any, error) { return typedapi.DecodeLoggercheck(nil) }, logOn, ""},
		{"loggercheck null keeps the default", func() (any, error) { return typedapi.DecodeLoggercheck(map[string]any{"kitlog": nil}) }, logOn, ""},
		{"loggercheck string false", func() (any, error) { return typedapi.DecodeLoggercheck(map[string]any{"zap": "false"}) }, typedapi.LoggercheckSettings{Kitlog: true, Klog: true, Logr: true, Slog: true}, ""},
		{"loggercheck number is true", func() (any, error) { return typedapi.DecodeLoggercheck(map[string]any{"require-string-key": 2}) }, typedapi.LoggercheckSettings{Kitlog: true, Klog: true, Logr: true, Slog: true, Zap: true, RequireStringKey: true}, ""},
		{"loggercheck empty string is false", func() (any, error) { return typedapi.DecodeLoggercheck(map[string]any{"slog": ""}) }, typedapi.LoggercheckSettings{Kitlog: true, Klog: true, Logr: true, Zap: true}, ""},
		{"loggercheck scalar rule is a list", func() (any, error) { return typedapi.DecodeLoggercheck(map[string]any{"rules": "a.B"}) }, typedapi.LoggercheckSettings{Kitlog: true, Klog: true, Logr: true, Slog: true, Zap: true, Rules: []string{"a.B"}}, ""},
		{"loggercheck yes is no bool", func() (any, error) { return typedapi.DecodeLoggercheck(map[string]any{"kitlog": "yes"}) }, nil, `cannot parse 'linters.settings.loggercheck.kitlog' as bool`},
		{"loggercheck list is no bool", func() (any, error) { return typedapi.DecodeLoggercheck(map[string]any{"klog": []any{true}}) }, nil, "'linters.settings.loggercheck.klog' expected type 'bool'"},
		{"loggercheck map rule is no string", func() (any, error) {
			return typedapi.DecodeLoggercheck(map[string]any{"rules": []any{map[string]any{}}})
		}, nil, "'linters.settings.loggercheck.rules[0]' expected type 'string'"},
		{"loggercheck unknown key", func() (any, error) { return typedapi.DecodeLoggercheck(map[string]any{"no-such": true}) }, nil, `unknown field "no-such"`},
		{"spancheck integer check is its text", func() (any, error) { return typedapi.DecodeSpancheck(map[string]any{"checks": 3}) }, typedapi.SpancheckSettings{Checks: []string{"3"}}, ""},
		{"spancheck lists", func() (any, error) {
			return typedapi.DecodeSpancheck(map[string]any{"checks": []any{"end"}, "ignore-check-signatures": "x", "extra-start-span-signatures": []any{"a:opentelemetry"}})
		}, typedapi.SpancheckSettings{Checks: []string{"end"}, IgnoreCheckSignatures: []string{"x"}, ExtraStartSpanSignatures: []string{"a:opentelemetry"}}, ""},
		{"spancheck unknown key", func() (any, error) { return typedapi.DecodeSpancheck(map[string]any{"no-such": true}) }, nil, `unknown field "no-such"`},
		{"promlinter strict string", func() (any, error) {
			return typedapi.DecodePromlinter(map[string]any{"strict": "t", "disabled-linters": "Help"})
		}, typedapi.PromlinterSettings{Strict: true, DisabledLinters: []string{"Help"}}, ""},
		{"promlinter list is no bool", func() (any, error) { return typedapi.DecodePromlinter(map[string]any{"strict": []any{}}) }, nil, "'linters.settings.promlinter.strict' expected type 'bool'"},
		{"promlinter unknown key", func() (any, error) { return typedapi.DecodePromlinter(map[string]any{"no-such": true}) }, nil, `unknown field "no-such"`},
		{"gochecksumtype defaults", func() (any, error) { return typedapi.DecodeGochecksumtype(nil) }, typedapi.GochecksumtypeSettings{DefaultSignifiesExhaustive: true}, ""},
		{"gochecksumtype zero is false", func() (any, error) {
			return typedapi.DecodeGochecksumtype(map[string]any{"default-signifies-exhaustive": 0})
		}, typedapi.GochecksumtypeSettings{}, ""},
		{"gochecksumtype yes is no bool", func() (any, error) {
			return typedapi.DecodeGochecksumtype(map[string]any{"include-shared-interfaces": "yes"})
		}, nil, "cannot parse 'linters.settings.gochecksumtype.include-shared-interfaces' as bool"},
		{"gochecksumtype unknown key", func() (any, error) { return typedapi.DecodeGochecksumtype(map[string]any{"no-such": true}) }, nil, `unknown field "no-such"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.got()
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Fatalf("err = %v, want %q", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}
