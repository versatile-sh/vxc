package rules_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/lint/rules"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func TestInvalidFilesReportEveryProblemWithItsLine(t *testing.T) {
	files, err := filepath.Glob("testdata/invalid/*.yml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".yml"), func(t *testing.T) {
			_, err := rules.Load(file)
			if err == nil {
				t.Fatal("want an error")
			}
			golden := strings.TrimSuffix(file, ".yml") + ".golden"
			if *update {
				if err := os.WriteFile(golden, []byte(err.Error()+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err2 := os.ReadFile(golden)
			if err2 != nil {
				t.Fatal(err2)
			}
			if got := err.Error() + "\n"; got != string(want) {
				t.Fatalf("error:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestLevelFollowsTheDefaultsThenTheOverridesInOrder(t *testing.T) {
	c, err := rules.Load("testdata/valid/full.yml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		rule, file string
		want       config.Level
	}{
		{"layout", "a/b.go", config.Error},
		{"doc-comment", "a/b.go", config.Warn},
		{"deny-import", "a/b.go", config.Off},
		{"nolint-unused", "a/b.go", config.Warn},
		{"doc-comment", "internal/legacy/x.go", config.Off},
		{"layout", "internal/legacy/x.go", config.Warn},
		{"doc-comment", "internal/legacy/keep/x.go", config.Error},
		{"deny-import", "internal/legacy/keep/x.go", config.Error},
		{"doc-comment", "x/y_gen.go", config.Off},
		{"doc-comment", "api/a.pb.go", config.Off},
		{"doc-comment", "api/v1/a.pb.go", config.Warn},
		{"no-init", "x.go", config.Error},
	} {
		if got := c.Level(tc.rule, tc.file); got != tc.want {
			t.Errorf("Level(%s, %s) = %d, want %d", tc.rule, tc.file, got, tc.want)
		}
	}
}

func TestExcludeEnabledAndForce(t *testing.T) {
	c, err := rules.Load("testdata/valid/full.yml")
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]bool{"vendor/a/b.go": true, "a/vendor/b.go": false, "x/y.pb.go": true, "a.go": false} {
		if got := c.Excluded(file); got != want {
			t.Errorf("Excluded(%s) = %v, want %v", file, got, want)
		}
	}
	if !c.Enabled("deny-import") {
		t.Error("an override turns deny-import on for some files")
	}
	if c.Force([]string{"deny-import"}).Level("deny-import", "a.go") != config.Error {
		t.Error("-rules must beat a top-level off")
	}
	var none *rules.Config
	if none.Level("layout", "a.go") != config.Error || none.Level("nolint-unused", "a.go") != config.Off || none.Excluded("a.go") || none.Force(nil) != nil {
		t.Error("a nil config is the defaults")
	}
}

func TestPerfRulesRunOnlyWhenAFileTurnsThemOn(t *testing.T) {
	if len(rules.Off()) != 9 {
		t.Fatalf("Off() = %v, want the three perf rules, max-line-length, blank-assign, named-result, import-policy, file-header and decl-groups", rules.Off())
	}
	for _, rule := range rules.Unconfigured() {
		if rules.Categories[rule.Name()] == "perf" || rule.Name() == "named-result" || rule.Name() == "file-header" || rule.Name() == "decl-groups" {
			t.Errorf("%s runs with no configuration file", rule.Name())
		}
	}
	for yml, want := range map[string]config.Level{
		"":                                config.Off,
		"rules: {layout: warn}":           config.Off,
		"categories: {perf: warn}":        config.Warn,
		"rules: {fmt-on-hot-path: error}": config.Error,
		"extends: [vxc:recommended]":      config.Warn,
		"categories: {suspicious: error}": config.Off,
	} {
		c, err := rules.Parse(".vxlint.yml", []byte(yml))
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Level("fmt-on-hot-path", "a.go"); got != want {
			t.Errorf("%q: level %d, want %d", yml, got, want)
		}
		if got := c.Enabled("fmt-on-hot-path"); got != (want != config.Off) {
			t.Errorf("%q: enabled %v", yml, got)
		}
	}
}

func TestEmptyFileIsTheDefaults(t *testing.T) {
	c, err := rules.Parse(".vxlint.yml", nil)
	if err != nil || c.Level("layout", "a.go") != config.Error {
		t.Fatalf("c=%v err=%v", c, err)
	}
}

func TestFindSearchesUpToTheStopFolder(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	if got, err := rules.Find(sub, root); err != nil || got != "" {
		t.Fatal("found a file that does not exist")
	}
	want := filepath.Join(root, "a", rules.FileName)
	if err := os.WriteFile(want, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := rules.Find(sub, root); err != nil || got != want {
		t.Fatalf("Find = %q %v, want %q", got, err, want)
	}
}

func TestSchemaListsTheRulesOfTheEngine(t *testing.T) {
	raw, err := os.ReadFile("../../docs/vxlint.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Definitions struct {
			Levels struct {
				PropertyNames struct {
					Enum []string `json:"enum"`
				} `json:"propertyNames"`
			} `json:"levels"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	want := append(rules.Names(), nolint.Unused)
	if !slices.Equal(schema.Definitions.Levels.PropertyNames.Enum, want) {
		t.Fatalf("schema rules = %v, engine rules = %v", schema.Definitions.Levels.PropertyNames.Enum, want)
	}
}

func TestEveryRuleHasOneKnownCategory(t *testing.T) {
	for _, name := range append(rules.Names(), nolint.Unused) {
		if !slices.Contains(config.Categories, rules.Categories[name]) {
			t.Errorf("%s has category %q", name, rules.Categories[name])
		}
	}
	if len(rules.Categories) != len(rules.Names())+1 {
		t.Errorf("categories name rules that do not exist: %v", rules.Categories)
	}
}

func TestPresetsParseAgainstTheSchema(t *testing.T) {
	for name := range rules.Presets {
		if _, err := rules.Parse(name, []byte("extends: ["+name+"]\n")); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
