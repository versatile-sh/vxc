package typedapi_test

import (
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestDecorderOrderPadsTheDefaultOrderFromTheNextPosition(t *testing.T) {
	for _, c := range []struct {
		name string
		in   any
		want string
	}{
		{"absent", nil, "type,const,var,func"},
		{"empty list", []any{}, "type,const,var,func"},
		{"empty string", "", "type,const,var,func"},
		{"short list", []any{"const", "type"}, "const,type,var,func"},
		{"comma string", "func,var", "func,var,var,func"},
		{"null entry", []any{"var", nil, "const"}, "var,const,const,func"},
		{"long list", []any{"a", "b", "c", "d", "e"}, "a,b,c,d,e"},
		{"bool entry", []any{true, false}, "1,0,var,func"},
		{"number entry", []any{16, 1.5}, "16,1.5,var,func"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := map[string]any{}
			if c.in != nil {
				m["dec-order"] = c.in
			}
			s, err := typedapi.DecodeSettings[typedapi.DecorderSettings]("decorder", m)
			if err != nil {
				t.Fatal(err)
			}
			if got := s.Order(); got != c.want {
				t.Fatalf("order = %q, want %q", got, c.want)
			}
		})
	}
}

func TestDecorderChecksAreOffUnlessEnabled(t *testing.T) {
	def, err := typedapi.DecodeSettings[typedapi.DecorderSettings]("decorder", nil)
	if err != nil || def.CheckDecOrder || def.CheckInitFuncFirst || def.CheckDecNum {
		t.Fatalf("defaults = %+v, %v; golangci-lint runs none of the three checks", def, err)
	}
	on, err := typedapi.DecodeSettings[typedapi.DecorderSettings]("decorder", map[string]any{"disable-dec-num-check": "F", "disable-dec-order-check": 0, "disable-init-func-first-check": ""})
	if err != nil || !on.CheckDecNum || !on.CheckDecOrder || !on.CheckInitFuncFirst {
		t.Fatalf("settings = %+v, %v; F, 0 and the empty string all read as false", on, err)
	}
}

func TestLenientSettingsRefuseWhatGolangciLintRefuses(t *testing.T) {
	for _, c := range []struct {
		name, linter string
		in           map[string]any
		want         string
	}{
		{"bool string", "inamedparam", map[string]any{"skip-single-param": "yes"}, "cannot parse 'linters.settings.inamedparam.skip-single-param' as bool"},
		{"bool list", "inamedparam", map[string]any{"skip-single-param": []any{}}, "'linters.settings.inamedparam.skip-single-param' expected type 'bool', got unconvertible type '[]interface {}'"},
		{"list of maps", "dupword", map[string]any{"ignore": map[string]any{"a": "b"}}, "'linters.settings.dupword.ignore[0]' expected type 'string', got unconvertible type 'map[string]interface {}'"},
		{"unknown key", "ginkgolinter", map[string]any{"no-such-key": true}, "unknown field"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var err error
			switch c.linter {
			case "inamedparam":
				_, err = typedapi.DecodeSettings[typedapi.InamedparamSettings](c.linter, c.in)
			case "dupword":
				_, err = typedapi.DecodeSettings[typedapi.DupwordSettings](c.linter, c.in)
			default:
				_, err = typedapi.DecodeSettings[typedapi.GinkgolinterSettings](c.linter, c.in)
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want it to contain %q", err, c.want)
			}
		})
	}
}

func TestDupwordSettingsReadScalarsAsLists(t *testing.T) {
	s, err := typedapi.DecodeSettings[typedapi.DupwordSettings]("dupword", map[string]any{"keywords": "a,b", "ignore": 5})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(s.Keywords, "|") != "a|b" || strings.Join(s.Ignore, "|") != "5" {
		t.Fatalf("keywords %q, ignore %q", s.Keywords, s.Ignore)
	}
}
