package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/config"
)

type options struct {
	Limit int `yaml:"limit"`
}

var schema = config.Schema[options]{Rules: []string{"alpha", "beta"}, Check: func(options) error { return nil }}

func TestOverridesAndExcludeDecideTheLevelPerFile(t *testing.T) {
	c, err := config.Parse("t.yml", []byte("rules:\n  alpha: warn\noverrides:\n  - files: ['gen/**']\n    rules: {alpha: off}\nexclude: ['vendor/**']\n"), schema)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Level("alpha", "a.go"); got != config.Warn {
		t.Errorf("alpha on a.go = %v, want warn", got)
	}
	if got := c.Level("alpha", "gen/x.go"); got != config.Off {
		t.Errorf("alpha on gen/x.go = %v, want off", got)
	}
	if got := c.Level("beta", "a.go"); got != config.Error {
		t.Errorf("beta default = %v, want error", got)
	}
	if !c.Excluded("vendor/v.go") || c.Excluded("a.go") {
		t.Error("exclude does not follow its glob")
	}
}

func TestUnknownRuleIsReportedWithItsLine(t *testing.T) {
	_, err := config.Parse("t.yml", []byte("rules:\n  gamma: off\n"), schema)
	if err == nil || !strings.Contains(err.Error(), `t.yml:2: unknown rule "gamma"`) {
		t.Fatalf("err = %v", err)
	}
}

func TestFindTriesTheNamesInOrderInEachFolder(t *testing.T) {
	dir := t.TempDir()
	if _, ok := config.Find(dir, dir, "new.yml", "old.yml"); ok {
		t.Fatal("found a file that does not exist")
	}
}

type listOptions struct {
	Dirs  []string `yaml:"dirs"`
	Limit int      `yaml:"limit"`
}

var layered = config.Schema[listOptions]{
	Rules:      []string{"alpha", "beta", "gamma"},
	Categories: map[string]string{"alpha": "style", "beta": "style", "gamma": "restriction"},
	Presets:    map[string]string{"vxc:strict": "categories: {restriction: warn}\nrules: {beta: off}\n"},
	Settings:   map[string]config.Kind{"prefixes": config.Strings, "depth": config.Int},
	Check: func(o listOptions) error {
		if o.Limit < 0 {
			return &config.OptionError{Rule: "alpha", Err: errors.New("limit must not be negative")}
		}
		return nil
	},
}

func write(t *testing.T, dir, name, text string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLevelPrecedenceIsDefaultThenCategoryThenRuleThenOverride(t *testing.T) {
	for _, tc := range []struct {
		name, yml, rule, file string
		want                  config.Level
	}{
		{"default", "", "alpha", "a.go", config.Error},
		{"category beats default", "categories: {style: warn}", "alpha", "a.go", config.Warn},
		{"category is per rule", "categories: {style: off}", "gamma", "a.go", config.Error},
		{"rule beats category", "categories: {style: off}\nrules: {alpha: error}", "alpha", "a.go", config.Error},
		{"rule beats category the other way", "categories: {style: error}\nrules: {alpha: off}", "alpha", "a.go", config.Off},
		{"sibling keeps the category", "categories: {style: warn}\nrules: {alpha: error}", "beta", "a.go", config.Warn},
		{"override beats rule", "categories: {style: off}\nrules: {alpha: warn}\noverrides: [{files: ['x/**'], rules: {alpha: error}}]", "alpha", "x/a.go", config.Error},
		{"override beats category", "categories: {style: off}\noverrides: [{files: ['x/**'], rules: {alpha: warn}}]", "alpha", "x/a.go", config.Warn},
		{"override skips other files", "categories: {style: off}\noverrides: [{files: ['x/**'], rules: {alpha: warn}}]", "alpha", "y/a.go", config.Off},
		{"nolint-unused is off until its category is turned on", "", "nolint-unused", "a.go", config.Off},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := config.Parse("t.yml", []byte(tc.yml), layered)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.Level(tc.rule, tc.file); got != tc.want {
				t.Errorf("%s on %s = %v, want %v", tc.rule, tc.file, got, tc.want)
			}
		})
	}
}

func TestForceBeatsACategoryThatTurnsTheRuleOff(t *testing.T) {
	c, err := config.Parse("t.yml", []byte("categories: {style: off}"), layered)
	if err != nil {
		t.Fatal(err)
	}
	if c.Enabled("alpha") || !c.Force([]string{"alpha"}).Enabled("alpha") {
		t.Error("Force does not override the category")
	}
}

func TestExtendsMergeInOrderAndTheChildWins(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "base.yml", "categories: {style: warn}\nrules: {alpha: off, gamma: warn}\noptions: {limit: 1}\n")
	write(t, dir, "sub/mid.yml", "extends: [../base.yml]\nrules: {gamma: error}\nexclude: ['a/**']\nsettings: {prefixes: [x]}\n")
	write(t, dir, "other.yml", "rules: {alpha: warn}\nexclude: ['b/**']\nfull-parse: true\nsettings: {prefixes: [y], depth: 2}\n")
	for _, tc := range []struct {
		name, yml, rule string
		want            config.Level
	}{
		{"later extends wins", "extends: [base.yml, other.yml]", "alpha", config.Warn},
		{"earlier is overridden by the later", "extends: [other.yml, base.yml]", "alpha", config.Off},
		{"the file wins over its extends", "extends: [base.yml, other.yml]\nrules: {alpha: error}", "alpha", config.Error},
		{"nested extends", "extends: [sub/mid.yml]", "gamma", config.Error},
		{"category from an extended file", "extends: [sub/mid.yml]", "beta", config.Warn},
		{"preset under the file", "extends: [vxc:strict]\nrules: {beta: error}", "beta", config.Error},
		{"preset category", "extends: [vxc:strict]", "gamma", config.Warn},
		{"preset rule", "extends: [vxc:strict]", "beta", config.Off},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := config.Parse(filepath.Join(dir, "root.yml"), []byte(tc.yml), layered)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.Level(tc.rule, "a.go"); got != tc.want {
				t.Errorf("%s = %v, want %v", tc.rule, got, tc.want)
			}
		})
	}
	c, err := config.Parse(filepath.Join(dir, "root.yml"), []byte("extends: [sub/mid.yml, other.yml]"), layered)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Excluded("a/x.go") || !c.Excluded("b/x.go") || !c.FullParse {
		t.Errorf("exclude lists and full-parse are not merged: %v %v", c.Exclude, c.FullParse)
	}
	if got := c.Setting("prefixes"); !reflect.DeepEqual(got, []any{"y"}) || c.Setting("depth") != 2 {
		t.Errorf("settings = %v", c.Settings)
	}
}

func TestOverridesOptionsApplyKeyByKeyOnTopOfTheFileOptions(t *testing.T) {
	flat := "options: {dirs: [a, b], limit: 3}\noverrides:\n  - files: ['x/**']\n    options: {dirs: [c]}\n  - files: ['x/deep/**']\n    options: {limit: 9}\n"
	c, err := config.Parse("t.yml", []byte(flat), layered)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		file string
		want listOptions
		key  string
	}{
		{"y/a.go", listOptions{[]string{"a", "b"}, 3}, ""},
		{"x/a.go", listOptions{[]string{"c"}, 3}, "0,"},
		{"x/deep/a.go", listOptions{[]string{"c"}, 9}, "0,1,"},
	} {
		got, key := c.OptionsFor(tc.file), c.OptionsKey(tc.file)
		if !reflect.DeepEqual(got, tc.want) || key != tc.key {
			t.Errorf("%s = %v %q, want %v %q", tc.file, got, key, tc.want, tc.key)
		}
	}
	if !reflect.DeepEqual(c.Options.Dirs, []string{"a", "b"}) {
		t.Errorf("an override changed the file options: %v", c.Options)
	}
}

func TestInvalidLayeredFilesAreCleanErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.yml", "extends: [b.yml]\n")
	write(t, dir, "b.yml", "\nextends: [a.yml]\n")
	write(t, dir, "bad.yml", "rules:\n  alpha: loud\n")
	for _, tc := range []struct{ name, yml, want string }{
		{"unknown category", "categories:\n  stylish: off\n", `root.yml:2: unknown category "stylish"; known categories: correctness, suspicious, style, perf, restriction, pedantic`},
		{"bad category level", "categories:\n  style: loud\n", `root.yml:2: level must be off, warn or error, got "loud"`},
		{"missing extends file", "rules: {alpha: off}\nextends:\n  - nope.yml\n", `root.yml:3: extends "nope.yml": file not found`},
		{"absolute extends", "extends: [/etc/x.yml]\n", `root.yml:1: extends "/etc/x.yml": the path must be relative to this file`},
		{"unknown preset", "extends: [vxc:nope]\n", `root.yml:1: unknown preset "vxc:nope"; known presets: vxc:strict`},
		{"cycle", "extends: [a.yml]\n", "b.yml:2: extends cycle: a.yml -> b.yml -> a.yml"},
		{"self cycle", "extends: [root.yml]\n", "root.yml:1: extends cycle: "},
		{"error inside an extended file", "extends: [bad.yml]\n", "bad.yml:2: level must be off, warn or error"},
		{"extends is not a list of strings", "extends: [{a: b}]\n", "root.yml:1: extends takes a list"},
		{"wrong option type under an override", "overrides:\n  - files: ['x/**']\n    options:\n      limit: many\n", "root.yml:4:"},
		{"unknown option under an override", "overrides:\n  - files: ['x/**']\n    options:\n      nope: 1\n", `root.yml:4: unknown key "nope"`},
		{"rejected option under an override", "overrides:\n  - files: ['x/**']\n    options:\n      limit: -1\n", "root.yml:3: options.alpha: limit must not be negative"},
		{"unknown setting", "settings:\n  nope: 1\n", `root.yml:2: unknown setting "nope"; known settings: depth, prefixes`},
		{"wrong setting type", "settings:\n  prefixes: x\n", `root.yml:2: setting "prefixes" must be a list of strings`},
		{"unknown rule in an override", "overrides:\n  - files: ['x']\n    rules: {zeta: off}\n", `root.yml:3: unknown rule "zeta"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := config.Parse(filepath.Join(dir, "root.yml"), []byte(tc.yml), layered)
			if err == nil {
				t.Fatal("want an error")
			}
			msg := strings.ReplaceAll(err.Error(), dir+string(filepath.Separator), "")
			if !strings.Contains(msg, tc.want) {
				t.Errorf("error:\n%s\nwant it to contain:\n%s", msg, tc.want)
			}
		})
	}
}

func TestUniqByLineIsOnUntilAFileTurnsItOff(t *testing.T) {
	dir := t.TempDir()
	for yml, want := range map[string]bool{"": false, "uniq-by-line: false": true, "uniq-by-line: true": false} {
		c, err := config.Parse(filepath.Join(dir, "root.yml"), []byte(yml), layered)
		if err != nil {
			t.Fatal(err)
		}
		if c.NoUniq != want {
			t.Errorf("%q: NoUniq = %v, want %v", yml, c.NoUniq, want)
		}
	}
}

func TestCacheIsOnUntilAFileTurnsItOffAndTheLastFileWins(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "off.yml", "cache: false\n")
	write(t, dir, "on.yml", "cache: true\n")
	for yml, want := range map[string]bool{"": false, "cache: false": true, "extends: [off.yml]": true, "extends: [off.yml, on.yml]": false, "extends: [off.yml]\ncache: true": false} {
		c, err := config.Parse(filepath.Join(dir, "root.yml"), []byte(yml), layered)
		if err != nil {
			t.Fatal(err)
		}
		if c.NoCache != want {
			t.Errorf("%q: NoCache = %v, want %v", yml, c.NoCache, want)
		}
	}
	if _, err := config.Parse(filepath.Join(dir, "root.yml"), []byte("cache: maybe"), layered); err == nil {
		t.Error("cache: maybe is accepted")
	}
}

func TestExcludeRegexpIsUnanchoredAndValidated(t *testing.T) {
	c, err := config.Parse("t.yml", []byte("exclude-regexp: ['legacy/', '\\.pb\\.go$']\n"), schema)
	if err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]bool{"legacy/a.go": true, "x/legacy/a.go": true, "legacy2/a.go": false, "x/a.pb.go": true, "a.go": false} {
		if c.Excluded(rel) != want {
			t.Errorf("Excluded(%q) = %v, want %v", rel, !want, want)
		}
	}
	if _, err := config.Parse("t.yml", []byte("exclude-regexp: ['([']\n"), schema); err == nil {
		t.Error("a regular expression that does not compile was accepted")
	}
}

func TestTypedEngineIsValidatedAndTheExecutableIsRelativeToItsFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sub/base.yml", "typed-engine: subprocess\ntyped-executable: ../bin/vxlint-typed\n")
	c, err := config.Parse(filepath.Join(dir, "root.yml"), []byte("extends: [sub/base.yml]\n"), layered)
	if err != nil {
		t.Fatal(err)
	}
	if c.Engine != "subprocess" || c.EngineExe != filepath.Join(dir, "bin", "vxlint-typed") {
		t.Fatalf("Engine %q, EngineExe %q", c.Engine, c.EngineExe)
	}
	c, err = config.Parse(filepath.Join(dir, "root.yml"), []byte("extends: [sub/base.yml]\ntyped-engine: daemon\n"), layered)
	if err != nil || c.Engine != "daemon" {
		t.Fatalf("the file wins over its extends: %v, %v", c, err)
	}
	if _, err := config.Parse("t.yml", []byte("typed-engine: remote\n"), layered); err == nil || !strings.Contains(err.Error(), "t.yml:1: typed-engine takes one of auto, inprocess, subprocess, daemon, off") {
		t.Fatalf("unknown engine: %v", err)
	}
}

func TestMaxSameIssuesAndBuildTagsAreReadAndTheLastFileWins(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "base.yml", "max-same-issues: 5\nbuild-tags: [a]\n")
	for yml, want := range map[string]struct {
		n    int
		tags []string
	}{
		"":                    {0, nil},
		"max-same-issues: 3":  {3, nil},
		"extends: [base.yml]": {5, []string{"a"}},
		"extends: [base.yml]\nmax-same-issues: 0\nbuild-tags: [b, c]": {0, []string{"b", "c"}},
	} {
		c, err := config.Parse(filepath.Join(dir, "root.yml"), []byte(yml), layered)
		if err != nil {
			t.Fatal(err)
		}
		if c.MaxSame != want.n || !slices.Equal(c.BuildTags, want.tags) {
			t.Errorf("%q: MaxSame=%d BuildTags=%v, want %d %v", yml, c.MaxSame, c.BuildTags, want.n, want.tags)
		}
	}
}

func TestExcludesTestsOnlyForAGlobOverEveryTestFile(t *testing.T) {
	for yml, want := range map[string]bool{
		"exclude: ['**/*_test.go']\n":       true,
		"exclude: ['*_test.go']\n":          true,
		"exclude: ['pkg/**/*_test.go']\n":   false,
		"exclude-regexp: ['_test\\.go$']\n": false,
		"exclude: ['vendor/**']\n":          false,
		"exclude: ['**/x_test.go']\n":       false,
		"exclude: ['x_test.go']\n":          false,
		"exclude: ['**/?_test.go']\n":       false,
		"exclude: ['**/*x*']\n":             false,
		"exclude: ['**']\n":                 false,
	} {
		c, err := config.Parse("t.yml", []byte(yml), schema)
		if err != nil {
			t.Fatal(err)
		}
		if got := c.ExcludesTests(); got != want {
			t.Errorf("%q: ExcludesTests = %v, want %v", yml, got, want)
		}
	}
	var none *config.Config[options]
	if none.ExcludesTests() {
		t.Error("a nil config excludes tests")
	}
}
