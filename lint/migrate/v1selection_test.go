package migrate_test

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/lint/migrate"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

type v1Recorded struct {
	V1 struct {
		EnableAll  bool     `json:"enable-all"`
		DisableAll bool     `json:"disable-all"`
		Fast       bool     `json:"fast"`
		Enable     []string `json:"enable"`
		Disable    []string `json:"disable"`
		Presets    []string `json:"presets"`
	} `json:"v1"`
	Default    string   `json:"default"`
	Enable     []string `json:"enable"`
	Disable    []string `json:"disable"`
	Formatters []string `json:"formatters"`
}

func (r v1Recorded) config() string {
	var b strings.Builder
	b.WriteString("linters:\n")
	for _, f := range []struct {
		key string
		on  bool
	}{{"enable-all", r.V1.EnableAll}, {"disable-all", r.V1.DisableAll}, {"fast", r.V1.Fast}} {
		if f.on {
			b.WriteString("  " + f.key + ": true\n")
		}
	}
	for _, l := range []struct {
		key   string
		names []string
	}{{"presets", r.V1.Presets}, {"enable", r.V1.Enable}, {"disable", r.V1.Disable}} {
		if len(l.names) > 0 {
			b.WriteString("  " + l.key + ": [" + strings.Join(l.names, ", ") + "]\n")
		}
	}
	return b.String()
}

func (r v1Recorded) on(name string) bool {
	if slices.Contains(r.Formatters, name) {
		return true
	}
	if slices.Contains(r.Disable, name) || slices.Contains(migrate.Formatters, name) {
		return false
	}
	return r.Default == "all" || slices.Contains(r.Enable, name) || r.Default == "" && slices.Contains([]string{"errcheck", "govet", "ineffassign", "staticcheck", "unused"}, name)
}

func readV1Recorded(t *testing.T) []v1Recorded {
	t.Helper()
	f, err := os.Open("../../kit/config/testdata/v1linters.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var out []v1Recorded
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var r v1Recorded
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := sc.Err(); err != nil || len(out) == 0 {
		t.Fatalf("no recorded v1 sections: %v", err)
	}
	return out
}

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

func TestV1SelectionIsTheOneGolangciLintMigrateWrites(t *testing.T) {
	recorded := readV1Recorded(t)
	planned := slices.Concat(typedapi.Hosted(), migrate.Formatters, []string{"gochecknoinits", "lll", "dogsled", "nonamedreturns", "grouper", "goheader", "govet", "staticcheck", "nolintlint"})
	names := slices.Clone(planned)
	for _, r := range recorded {
		names = append(names, slices.Concat(r.Enable, r.Disable, r.V1.Enable, r.V1.Disable)...)
	}
	slices.Sort(names)
	names = slices.DeleteFunc(slices.Compact(names), func(n string) bool { return n == "gosimple" || n == "stylecheck" })
	for _, r := range recorded {
		res, err := migrateConfigFile(t, r.config())
		if err != nil {
			t.Fatalf("%s%v", r.config(), err)
		}
		for _, n := range names {
			want := r.on(n)
			if want && r.Default == "all" && !slices.Contains(planned, n) {
				continue
			}
			if got := linterSeen(res, n); got != want {
				t.Errorf("%s%s: planned or delegated %v, golangci-lint migrate 2.15.0 turns it on: %v", r.config(), n, got, want)
			}
		}
	}
}

func TestV1FastTurnsOffTheSlowDefaultLinters(t *testing.T) {
	for _, cfg := range []string{"linters: {fast: true}\n", "linters: {fast: true, presets: [style]}\n"} {
		res, err := migrateConfigFile(t, cfg)
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]bool{"errcheck": false, "govet": false, "staticcheck": false, "gosimple": false, "stylecheck": false, "unused": false, "ineffassign": true} {
			if got := linterSeen(res, name); got != want {
				t.Errorf("%s%s: planned or delegated %v, want %v: golangci-lint migrate 2.15.0 writes disable: [errcheck, govet, staticcheck, unused]\n%+v", cfg, name, got, want, res.Items)
			}
		}
	}
}

func TestV1StaticcheckRunsWhenGolangciLintMigrateLeavesItOn(t *testing.T) {
	cases := []struct {
		name, linters string
		on            bool
	}{
		{"default", "{}", true},
		{"fast", "{fast: true}", false},
		{"fast with staticcheck named", "{fast: true, enable: [staticcheck]}", true},
		{"fast with megacheck named", "{fast: true, enable: [megacheck]}", true},
		{"staticcheck disabled", "{disable: [staticcheck]}", false},
		{"gosimple disabled", "{disable: [gosimple]}", true},
		{"megacheck disabled", "{disable: [megacheck]}", false},
		{"only gosimple", "{disable-all: true, enable: [gosimple]}", true},
		{"only stylecheck", "{disable-all: true, enable: [stylecheck]}", true},
		{"stylecheck on, staticcheck off", "{enable: [stylecheck], disable: [staticcheck]}", false},
		{"preset metalinter alone", "{disable-all: true, presets: [metalinter]}", true},
		{"preset style alone", "{disable-all: true, presets: [style]}", true},
		{"preset style alone, fast", "{disable-all: true, presets: [style], fast: true}", false},
		{"enable-all", "{enable-all: true}", true},
		{"enable-all, fast", "{enable-all: true, fast: true}", false},
		{"enable-all, fast, gosimple named", "{enable-all: true, fast: true, enable: [gosimple]}", false},
		{"enable-all, fast, the three named", "{enable-all: true, fast: true, enable: [staticcheck, gosimple, stylecheck]}", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := migrateConfigFile(t, "linters: "+c.linters+"\n")
			if err != nil {
				t.Fatal(err)
			}
			var cfg struct {
				Typed []string `yaml:"typed"`
			}
			if err := yaml.Unmarshal([]byte(res.Config), &cfg); err != nil {
				t.Fatal(err)
			}
			group := slices.Contains(cfg.Typed, "staticcheck")
			for _, check := range []string{"SA4018", "S1002", "ST1005"} {
				if got := group || slices.Contains(cfg.Typed, check); got != c.on {
					t.Errorf("%s: enabled %v, golangci-lint 2.15.0 runs the migrated file with it %v\n%s", check, got, c.on, res.Config)
				}
			}
		})
	}
}

func TestV1ChecksRunAsGolangciLintMigrateWritesThem(t *testing.T) {
	cases := []struct {
		name, config string
		on           map[string]bool
	}{
		{"staticcheck and gosimple lists merged", "linters: {disable-all: true, enable: [staticcheck]}\nlinters-settings: {staticcheck: {checks: [SA1000]}, gosimple: {checks: [\"*\"]}}\n", map[string]bool{"S1002": true, "SA4018": true, "ST1005": true}},
		{"a stylecheck list alone", "linters: {disable-all: true, enable: [staticcheck]}\nlinters-settings: {stylecheck: {checks: [ST1005]}}\n", map[string]bool{"S1002": false, "SA4018": false, "ST1005": true}},
		{"a negation migrate sorts before its glob", "linters: {disable-all: true, enable: [staticcheck, gosimple]}\nlinters-settings: {staticcheck: {checks: [\"SA*\", \"-SA1000\"]}}\n", map[string]bool{"S1002": false, "SA4018": true, "SA1000": true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := migrateConfigFile(t, c.config)
			if err != nil {
				t.Fatal(err)
			}
			var cfg struct {
				Typed []string `yaml:"typed"`
			}
			if err := yaml.Unmarshal([]byte(res.Config), &cfg); err != nil {
				t.Fatal(err)
			}
			for check, want := range c.on {
				if got := slices.Contains(cfg.Typed, check); got != want {
					t.Errorf("%s: enabled %v, golangci-lint 2.15.0 runs the migrated file with it %v\n%s", check, got, want, res.Config)
				}
			}
		})
	}
}
