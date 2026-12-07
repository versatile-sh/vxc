package migrate_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/config"
	"github.com/versatile-sh/vxc/fmt/migrate"
	"github.com/versatile-sh/vxc/kit/golangcisettings"
)

func yamlKey(f reflect.StructField) string {
	name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
	return name
}

func migratedConfig(t *testing.T, golangci string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "go.mod", "module example.com/x\n\ngo 1.23\n")
	write(t, dir, ".golangci.yml", golangci)
	res, err := migrate.Migrate(migrate.Find(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range res.Notes {
		if n.Status == "partial" {
			t.Errorf("%q leaves a partial note: %+v", golangci, n)
		}
	}
	return res.Config
}

func TestMigrateCarriesNoVxfmtKeyGolangciLintDoesNotDeclare(t *testing.T) {
	literals := map[reflect.Kind][]string{reflect.Bool: {"true", "false"}, reflect.String: {"go1.12"}}
	settings := reflect.TypeFor[config.Settings]()
	checked := 0
	for i := range settings.NumField() {
		name := yamlKey(settings.Field(i))
		of := settings.Field(i).Type
		for j := range of.NumField() {
			key, kind := yamlKey(of.Field(j)), of.Field(j).Type
			if kind.Kind() == reflect.Pointer {
				kind = kind.Elem()
			}
			if _, undeclared := golangcisettings.Declared(golangcisettings.Formatters, name, map[string]any{key: nil}); key == "-" || len(undeclared) == 0 {
				continue
			}
			if len(literals[kind.Kind()]) == 0 {
				t.Fatalf("no literal for settings.%s.%s, a vxfmt key golangci-lint 2.15.0 does not declare", name, key)
			}
			layouts := map[string]string{"v2": "version: \"2\"\nformatters:\n  enable: [" + name + "]\n  settings:\n    " + name + ":\n      "}
			if _, unknown := golangcisettings.Declared(golangcisettings.V1, name, map[string]any{}); name != config.Golines && len(unknown) == 0 {
				layouts["v1"] = "linters:\n  enable: [" + name + "]\nlinters-settings:\n  " + name + ":\n    "
			}
			for version, head := range layouts {
				base := migratedConfig(t, strings.TrimRight(head, " "))
				for _, lit := range literals[kind.Kind()] {
					checked++
					if got := migratedConfig(t, head+key+": "+lit+"\n"); got != base {
						t.Errorf("%s: settings.%s.%s: %s is carried to vxfmt, and golangci-lint 2.15.0 does not read that key:\n%s\nwithout it:\n%s", version, name, key, lit, got, base)
					}
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no vxfmt key outside golangci-lint's settings was checked")
	}
	t.Logf("%d values of vxfmt keys golangci-lint 2.15.0 does not declare", checked)
}
