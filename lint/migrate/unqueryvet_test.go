package migrate

import (
	"slices"
	"strings"
	"testing"
)

func TestFastOnlyDropsTheSlowLintersAsGolangciLint(t *testing.T) {
	res, err := golangciIn(t, "version: \"2\"\nlinters:\n  default: none\n  fast-only: true\n  enable: [unqueryvet, errcheck, gochecknoinits]\n  settings:\n    custom:\n      slowplugin:\n        path: x.so\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.Config, "errcheck") || !strings.Contains(res.Config, "unqueryvet") || !strings.Contains(res.Config, "no-init: error") {
		t.Fatalf("fast-only: want unqueryvet and no-init without errcheck:\n%s", res.Config)
	}
	if !slices.ContainsFunc(res.Items, func(it Item) bool { return it.Linter == "linters.fast-only" && strings.Contains(it.Note, "errcheck") }) {
		t.Fatalf("no linters.fast-only note naming errcheck: %+v", res.Items)
	}
}

func TestUnqueryvetStaysOnGolangciLintNextToAModulePluginAlone(t *testing.T) {
	plugin := "  settings:\n    custom:\n      myplugin:\n        type: module\n"
	for _, tc := range []struct {
		name, enable string
		kept         bool
	}{
		{"module plugin alone", "[unqueryvet, myplugin]", true},
		{"module plugin and a syntax linter", "[unqueryvet, myplugin, lll]", true},
		{"module plugin and a typed linter", "[unqueryvet, myplugin, errcheck]", false},
		{"no plugin", "[unqueryvet]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := golangciIn(t, "version: \"2\"\nlinters:\n  default: none\n  enable: "+tc.enable+"\n"+plugin)
			if err != nil {
				t.Fatal(err)
			}
			if got := slices.Contains(res.Delegate, "unqueryvet"); got != tc.kept {
				t.Fatalf("unqueryvet delegated = %t, want %t (delegate %v)", got, tc.kept, res.Delegate)
			}
			if strings.Contains(res.Config, "vxc-types-info") {
				t.Fatalf("the migration writes vxc-types-info:\n%s", res.Config)
			}
		})
	}
}

func TestV1SettingsOfLintersGolangciLint164LacksAreDropped(t *testing.T) {
	res, err := golangciIn(t, "linters:\n  disable-all: true\n  enable: [unqueryvet, funcorder, errcheck]\nlinters-settings:\n  unqueryvet:\n    check-sql-builders: false\n  funcorder:\n    struct-method: false\n  errcheck:\n    check-blank: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.Config, "check-sql-builders") || strings.Contains(res.Config, "struct-method") || !strings.Contains(res.Config, "check-blank: true") {
		t.Fatalf("want the unqueryvet and funcorder settings dropped and the errcheck ones kept:\n%s", res.Config)
	}
	for _, k := range []string{"linters-settings.unqueryvet", "linters-settings.funcorder"} {
		if !slices.ContainsFunc(res.Items, func(it Item) bool { return it.Linter == k }) {
			t.Errorf("no %s note: %+v", k, res.Items)
		}
	}
}
