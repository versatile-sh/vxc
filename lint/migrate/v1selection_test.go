package migrate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/migrate"
)

func linterSeen(res *migrate.Result, name string) bool {
	if slices.Contains(res.Delegate, name) {
		return true
	}
	for _, it := range res.Items {
		if it.Linter == name {
			return true
		}
	}
	return false
}

func TestV1PresetsAndFastSelectTheLintersGolangciMigrateWrites(t *testing.T) {
	probes := []string{"exhaustruct_v5", "wsl_v5", "godot", "gosec", "wrapcheck", "gochecknoinits"}
	cases := []struct {
		name, cfg string
		want      []string
	}{
		{"presets bugs", "presets: [bugs]", []string{"gosec"}},
		{"presets comment", "presets: [comment]", []string{"godot"}},
		{"presets complexity", "presets: [complexity]", nil},
		{"presets error", "presets: [error]", []string{"wrapcheck"}},
		{"presets format", "presets: [format]", nil},
		{"presets import", "presets: [import]", nil},
		{"presets metalinter", "presets: [metalinter]", nil},
		{"presets module", "presets: [module]", nil},
		{"presets performance", "presets: [performance]", nil},
		{"presets sql", "presets: [sql]", nil},
		{"presets style", "presets: [style]", []string{"godot", "wrapcheck", "gochecknoinits"}},
		{"presets test", "presets: [test]", nil},
		{"presets unused", "presets: [unused]", nil},
		{"presets two", "presets: [bugs, comment]", []string{"gosec", "godot"}},
		{"presets with disable-all", "disable-all: true\npresets: [style]", []string{"godot", "wrapcheck", "gochecknoinits"}},
		{"presets with a disable", "presets: [style]\ndisable: [godot]", []string{"wrapcheck", "gochecknoinits"}},
		{"presets with an enable", "presets: [comment]\nenable: [gosec]", []string{"godot", "gosec"}},
		{"fast", "fast: true", nil},
		{"fast false", "fast: false", nil},
		{"fast with enable", "fast: true\nenable: [gosec, godot]", []string{"godot", "gosec"}},
		{"fast with presets", "presets: [style]\nfast: true", []string{"godot", "gochecknoinits"}},
		{"fast with presets bugs", "presets: [bugs]\nfast: true\nenable: [godot, gosec]", []string{"godot", "gosec"}},
		{"fast with disable-all", "disable-all: true\nfast: true", nil},
		{"fast with disable-all and enable", "disable-all: true\nfast: true\nenable: [gosec, godot]", []string{"godot", "gosec"}},
		{"fast with disable-all and presets", "disable-all: true\npresets: [style]\nfast: true", []string{"godot", "gochecknoinits"}},
		{"enable-all", "enable-all: true", probes},
		{"enable-all fast false", "enable-all: true\nfast: false", probes},
		{"enable-all with presets", "enable-all: true\npresets: [style]", probes},
		{"enable-all with fast", "enable-all: true\nfast: true", []string{"exhaustruct_v5", "wsl_v5", "godot", "gochecknoinits"}},
		{"enable-all with fast and presets", "enable-all: true\npresets: [style]\nfast: true", []string{"exhaustruct_v5", "wsl_v5", "godot", "gochecknoinits"}},
		{"enable-all with fast and an enable", "enable-all: true\nfast: true\nenable: [gosec]", []string{"exhaustruct_v5", "wsl_v5", "godot", "gosec", "gochecknoinits"}},
		{"enable-all with fast and a disable", "enable-all: true\nfast: true\ndisable: [godot]", []string{"exhaustruct_v5", "wsl_v5", "gochecknoinits"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := migrateConfigFile(t, "linters:\n  "+strings.ReplaceAll(c.cfg, "\n", "\n  ")+"\n")
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range probes {
				if got, want := linterSeen(res, p), slices.Contains(c.want, p); got != want {
					t.Errorf("%s: handled %v, golangci-lint migrate enables it: %v\n%+v", p, got, want, res.Items)
				}
			}
		})
	}
}
