package govetflag_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/passes/shadow"
	"golang.org/x/tools/go/analysis/passes/unusedresult"

	"github.com/versatile-sh/vxc/lint/typed/govetflag"
)

func TestEachCallStartsFromTheDefaults(t *testing.T) {
	a := unusedresult.Analyzer
	configure := govetflag.For(a)
	funcs, methods := a.Flags.Lookup("funcs").Value.String(), a.Flags.Lookup("stringmethods").Value.String()
	t.Cleanup(func() {
		if _, err := configure(nil); err != nil {
			t.Error(err)
		}
	})
	if _, err := configure(map[string]any{"funcs": []any{"example.com/p.F"}, "stringmethods": []any{"Foo"}}); err != nil {
		t.Fatal(err)
	}
	if got := a.Flags.Lookup("funcs").Value.String(); got != "example.com/p.F" {
		t.Errorf("funcs = %s", got)
	}
	if _, err := configure(map[string]any{"stringmethods": []any{"Bar"}}); err != nil {
		t.Fatal(err)
	}
	if got := a.Flags.Lookup("funcs").Value.String(); got != funcs {
		t.Errorf("funcs = %s, want the default %s", got, funcs)
	}
	if got := a.Flags.Lookup("stringmethods").Value.String(); got != "Bar" {
		t.Errorf("stringmethods = %s", got)
	}
	if _, err := configure(nil); err != nil {
		t.Fatal(err)
	}
	if got := a.Flags.Lookup("stringmethods").Value.String(); got != methods {
		t.Errorf("stringmethods = %s, want the default %s", got, methods)
	}
}

func TestAnUnknownSettingIsAnError(t *testing.T) {
	if _, err := govetflag.For(shadow.Analyzer)(map[string]any{"nosuch": true}); err == nil {
		t.Fatal("no error")
	}
}
