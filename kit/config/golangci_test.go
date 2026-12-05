package config_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/kit/config"
)

var recordV1 = flag.Bool("record-v1", false, "run golangci-lint migrate 2.15.0 on every v1 linters section of the matrix and rewrite testdata/v1linters.jsonl")

const v1Golden = "testdata/v1linters.jsonl"

type v1Section struct {
	EnableAll  bool     `json:"enable-all,omitempty"`
	DisableAll bool     `json:"disable-all,omitempty"`
	Fast       bool     `json:"fast,omitempty"`
	Enable     []string `json:"enable,omitempty"`
	Disable    []string `json:"disable,omitempty"`
	Presets    []string `json:"presets,omitempty"`
}

type v1Record struct {
	V1         v1Section `json:"v1"`
	Default    string    `json:"default,omitempty"`
	Enable     []string  `json:"enable,omitempty"`
	Disable    []string  `json:"disable,omitempty"`
	Formatters []string  `json:"formatters,omitempty"`
}

func v1Matrix() []config.V1Linters {
	var out []config.V1Linters
	add := func(l config.V1Linters) {
		for _, mode := range []config.V1Linters{{}, {DisableAll: true}, {EnableAll: true}} {
			for _, fast := range []bool{false, true} {
				c := l
				c.DisableAll, c.EnableAll, c.Fast = mode.DisableAll, mode.EnableAll, fast
				out = append(out, c)
			}
		}
	}
	named := func(names ...string) {
		add(config.V1Linters{Enable: names})
		add(config.V1Linters{Disable: names})
	}
	add(config.V1Linters{})
	for _, p := range []string{"bugs", "comment", "complexity", "error", "format", "import", "metalinter", "module", "performance", "sql", "style", "test", "unused"} {
		add(config.V1Linters{Presets: []string{p}})
	}
	add(config.V1Linters{Presets: []string{"bugs", "comment"}})
	add(config.V1Linters{Presets: []string{"STYLE"}})
	add(config.V1Linters{Presets: []string{"Bugs", "comment"}})
	add(config.V1Linters{Presets: []string{"style", "test", "unused"}})
	add(config.V1Linters{Presets: []string{"comment", "format"}, Disable: []string{"godot", "gofmt"}})
	for _, alias := range []string{"gas", "goerr113", "gomnd", "logrlint", "megacheck", "vet", "vetshadow"} {
		named(alias)
		add(config.V1Linters{Presets: []string{"bugs", "style"}, Disable: []string{alias}})
	}
	for _, n := range []string{"GODOT", "GoSec", "ERRCHECK", "Staticcheck"} {
		named(n)
	}
	family := []string{"staticcheck", "gosimple", "stylecheck"}
	for mask := 1; mask < 8; mask++ {
		var set []string
		for i, n := range family {
			if mask&(1<<i) != 0 {
				set = append(set, n)
			}
		}
		named(set...)
	}
	for _, on := range family {
		for _, off := range family {
			if on != off {
				add(config.V1Linters{Enable: []string{on}, Disable: []string{off}})
			}
		}
		for _, p := range []string{"bugs", "metalinter", "style"} {
			add(config.V1Linters{Presets: []string{p}, Disable: []string{on}})
		}
	}
	for _, n := range []string{"tenv", "golint", "typecheck", "exportloopref", "exhaustruct_v5", "wsl_v5", "modernize", "gofmt", "godot", "gosec"} {
		named(n)
	}
	named("gci", "goimports")
	named("gosec", "godot")
	add(config.V1Linters{Presets: []string{"format"}, Disable: []string{"gci"}})
	add(config.V1Linters{Presets: []string{"import"}, Enable: []string{"gofumpt"}})
	add(config.V1Linters{Enable: []string{"gosec"}, Disable: []string{"errcheck"}})
	out = append(out, config.V1Linters{EnableAll: true, DisableAll: true, Presets: []string{"comment"}, Disable: []string{"gofmt"}})
	return out
}

func v1YAML(l config.V1Linters) string {
	var b strings.Builder
	b.WriteString("linters:\n")
	flagLine := func(key string, on bool) {
		if on {
			b.WriteString("  " + key + ": true\n")
		}
	}
	list := func(key string, names []string) {
		if len(names) > 0 {
			b.WriteString("  " + key + ": [" + strings.Join(names, ", ") + "]\n")
		}
	}
	flagLine("enable-all", l.EnableAll)
	flagLine("disable-all", l.DisableAll)
	flagLine("fast", l.Fast)
	list("presets", l.Presets)
	list("enable", l.Enable)
	list("disable", l.Disable)
	return b.String()
}

func recordV1Linters(t *testing.T) {
	t.Helper()
	version, err := exec.Command("golangci-lint", "version").CombinedOutput()
	if err != nil || !strings.Contains(string(version), "version 2.15.0 ") {
		t.Fatalf("-record-v1 needs golangci-lint 2.15.0 on PATH: %v: %s", err, version)
	}
	var out bytes.Buffer
	for _, l := range v1Matrix() {
		path := filepath.Join(t.TempDir(), ".golangci.yml")
		if err := os.WriteFile(path, []byte(v1YAML(l)), 0o600); err != nil {
			t.Fatal(err)
		}
		if msg, err := exec.Command("golangci-lint", "migrate", "--skip-validation", "-c", path).CombinedOutput(); err != nil {
			t.Fatalf("golangci-lint migrate on\n%s: %v: %s", v1YAML(l), err, msg)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var migrated struct {
			Version string `yaml:"version"`
			Linters struct {
				Default string   `yaml:"default"`
				Enable  []string `yaml:"enable"`
				Disable []string `yaml:"disable"`
			} `yaml:"linters"`
			Formatters struct {
				Enable []string `yaml:"enable"`
			} `yaml:"formatters"`
		}
		if err := yaml.Unmarshal(data, &migrated); err != nil || migrated.Version != "2" {
			t.Fatalf("golangci-lint migrate wrote no version 2 file for\n%s: %v\n%s", v1YAML(l), err, data)
		}
		line, err := json.Marshal(v1Record{V1: v1Section(l), Default: migrated.Linters.Default, Enable: migrated.Linters.Enable, Disable: migrated.Linters.Disable, Formatters: migrated.Formatters.Enable})
		if err != nil {
			t.Fatal(err)
		}
		out.Write(append(line, '\n'))
	}
	if err := os.WriteFile(v1Golden, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readV1Golden(t *testing.T) []v1Record {
	t.Helper()
	f, err := os.Open(v1Golden)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var out []v1Record
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var r v1Record
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMigrateV1LintersWritesWhatGolangciLintMigrateWrites(t *testing.T) {
	if *recordV1 {
		recordV1Linters(t)
	}
	golden, matrix := readV1Golden(t), v1Matrix()
	if len(golden) != len(matrix) {
		t.Fatalf("%s has %d sections, the matrix %d: record it again with -record-v1", v1Golden, len(golden), len(matrix))
	}
	for i, want := range golden {
		if !reflect.DeepEqual(config.V1Linters(want.V1), matrix[i]) {
			t.Fatalf("%s line %d is not section %d of the matrix: record it again with -record-v1", v1Golden, i+1, i)
		}
		got := config.MigrateV1Linters(matrix[i])
		if got.Default != want.Default || !slices.Equal(got.Enable, want.Enable) || !slices.Equal(got.Disable, want.Disable) || !slices.Equal(got.Formatters, want.Formatters) {
			t.Errorf("%sgot  default %q enable %v disable %v formatters %v\nwant default %q enable %v disable %v formatters %v",
				v1YAML(matrix[i]), got.Default, got.Enable, got.Disable, got.Formatters, want.Default, want.Enable, want.Disable, want.Formatters)
		}
	}
}

func TestV1MigrationKeepsTheFamiliesOfTheV1Section(t *testing.T) {
	standard := []string{"errcheck", "govet", "ineffassign", "staticcheck", "unused"}
	cases := []struct {
		name                              string
		v1                                config.V1Linters
		staticcheck, gosimple, stylecheck bool
	}{
		{"default", config.V1Linters{}, true, true, false},
		{"fast", config.V1Linters{Fast: true}, false, false, false},
		{"fast with staticcheck named", config.V1Linters{Fast: true, Enable: []string{"staticcheck"}}, true, false, false},
		{"staticcheck disabled", config.V1Linters{Disable: []string{"staticcheck"}}, false, true, false},
		{"gosimple disabled", config.V1Linters{Disable: []string{"gosimple"}}, true, false, false},
		{"only gosimple", config.V1Linters{DisableAll: true, Enable: []string{"gosimple"}}, true, true, false},
		{"preset metalinter alone", config.V1Linters{DisableAll: true, Presets: []string{"metalinter"}}, true, false, false},
		{"preset style alone", config.V1Linters{DisableAll: true, Presets: []string{"style"}}, true, true, true},
		{"megacheck", config.V1Linters{DisableAll: true, Enable: []string{"megacheck"}}, true, true, false},
		{"enable-all", config.V1Linters{EnableAll: true}, true, true, true},
		{"enable-all less stylecheck", config.V1Linters{EnableAll: true, Disable: []string{"stylecheck"}}, true, true, false},
	}
	for _, c := range cases {
		m := config.MigrateV1Linters(c.v1)
		if got := m.On("staticcheck", standard); got != c.staticcheck || m.Gosimple != c.gosimple || m.Stylecheck != c.stylecheck {
			t.Errorf("%s: staticcheck %v gosimple %v stylecheck %v, want %v %v %v", c.name, got, m.Gosimple, m.Stylecheck, c.staticcheck, c.gosimple, c.stylecheck)
		}
	}
}
