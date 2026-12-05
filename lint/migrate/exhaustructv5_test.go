package migrate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/migrate"
)

const exhaustructV5Prefix = "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, exhaustruct_v5]\n"

func exhaustructV5Config(settings string) string {
	if settings == "" {
		return exhaustructV5Prefix
	}
	return exhaustructV5Prefix + "  settings:\n    exhaustruct_v5:\n" + settings
}

func TestExhaustructV5IsNotDelegated(t *testing.T) {
	for _, tt := range []struct{ name, settings, want string }{
		{"defaults", "", ""},
		{"explicit", "      explicit-mode: true\n", "explicit-mode: true"},
		{"every key", "      explicit-mode: true\n      enforce-patterns: ['.*\\.Config', '.*\\.Fields#Must']\n      ignore-patterns: ['.*Excluded.*']\n" +
			"      optional-patterns: ['.*\\.Options']\n      allow-empty: true\n      allow-empty-patterns: ['.*\\.Empty']\n" +
			"      allow-empty-returns: true\n      allow-empty-declarations: true\n      allow-empty-blank-assignments: true\n", "allow-empty-blank-assignments: true"},
		{"unknown key", "      report-full-type-path: true\n      explicit-mode: true\n", "explicit-mode: true"},
		{"loose values", "      explicit-mode: 1\n      enforce-patterns: '.*\\.Config'\n", "enforce-patterns"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, err := migrateConfigFile(t, exhaustructV5Config(tt.settings))
			if err != nil {
				t.Fatal(err)
			}
			if !hasItem(res, "exhaustruct_v5", migrate.Migrated) || slices.Contains(res.Delegate, "exhaustruct_v5") {
				t.Fatalf("exhaustruct_v5 is delegated to golangci-lint: %+v", res)
			}
			if !strings.Contains(res.Config, tt.want) {
				t.Fatalf("the settings are not carried to the typed options:\n%s", res.Config)
			}
		})
	}
}

func TestExhaustructV5SettingsGolangciLintRefusesStayDelegated(t *testing.T) {
	for _, tt := range []struct{ name, config string }{
		{"invalid regexp", exhaustructV5Config("      enforce-patterns: ['(']\n")},
		{"empty regexp", exhaustructV5Config("      allow-empty-patterns: ['']\n")},
		{"invalid optional regexp", exhaustructV5Config("      explicit-mode: true\n      optional-patterns: ['.*', '[']\n")},
		{"wrong bool", exhaustructV5Config("      explicit-mode: 'yes'\n")},
		{"wrong list", exhaustructV5Config("      ignore-patterns: {a: b}\n")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, err := migrateConfigFile(t, tt.config)
			if err != nil {
				t.Fatal(err)
			}
			if !hasItem(res, "exhaustruct_v5", migrate.Unsupported) || !slices.Contains(res.Delegate, "exhaustruct_v5") ||
				strings.Contains(res.Config, "exhaustruct_v5") {
				t.Fatalf("settings golangci-lint refuses stopped delegating: %+v", res)
			}
		})
	}
}

func TestExhaustructV5RunsNativelyForAV1EnableAll(t *testing.T) {
	res, err := migrateConfigFile(t, "linters:\n  enable-all: true\n  disable: [exhaustruct, wsl]\n")
	if err != nil {
		t.Fatal(err)
	}
	if !hasItem(res, "exhaustruct_v5", migrate.Migrated) || slices.Contains(res.Delegate, "exhaustruct_v5") || !strings.Contains(res.Config, "- exhaustruct_v5\n") {
		t.Fatalf("a v1 enable-all does not run exhaustruct_v5 natively, as golangci-lint migrate's default: all does: %+v", res)
	}
}

func TestExhaustructV5NamedByAV1ConfigStaysDelegated(t *testing.T) {
	for name, cfg := range map[string]string{
		"enable":     "linters:\n  disable-all: true\n  enable: [exhaustruct_v5]\n",
		"enable-all": "linters:\n  enable-all: true\n  enable: [exhaustruct_v5]\n",
		"settings":   "linters:\n  enable-all: true\nlinters-settings:\n  exhaustruct_v5:\n    explicit-mode: true\n",
	} {
		t.Run(name, func(t *testing.T) {
			res, err := migrateConfigFile(t, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if !hasItem(res, "exhaustruct_v5", migrate.Unsupported) || !slices.Contains(res.Delegate, "exhaustruct_v5") {
				t.Fatalf("a v1 config naming exhaustruct_v5 stopped delegating it: %+v", res)
			}
		})
	}
}
