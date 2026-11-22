package config_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/config"
)

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o750); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSuggestNamesTheClosestKey(t *testing.T) {
	known := []string{"fmt", "lint", "load", "strict", "test"}
	for in, want := range map[string]string{"lnt": "lint", "fmts": "fmt", "tset": "test", "stirct": "strict", "formatter": ""} {
		if got := config.Suggest(in, known); got != want {
			t.Errorf("Suggest(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSuiteRejectsAMisspelledSectionWithASuggestion(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "lint: {}\nfmts:\n  enable: [gofmt]\n"})
	_, err := config.LoadSuite(filepath.Join(dir, "vxc.yml"), nil)
	if err == nil || !strings.Contains(err.Error(), `vxc.yml:2: unknown key "fmts"; did you mean "fmt"?`) {
		t.Fatalf("err = %v", err)
	}
}

func TestStrictFalseTurnsUnknownKeysIntoWarnings(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "strict: false\nlnt: {}\nlint: {}\n"})
	var warn bytes.Buffer
	s, err := config.LoadSuite(filepath.Join(dir, "vxc.yml"), &warn)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warn.String(), `unknown key "lnt"; did you mean "lint"? (ignored: strict is false)`) {
		t.Fatalf("warn = %q", warn.String())
	}
	if _, ok := s.Section("lint", nil); !ok {
		t.Fatal("the lint section is lost")
	}
}

func TestSectionKeysAreCheckedAgainstTheToolsType(t *testing.T) {
	type inner struct {
		MaxLen int `yaml:"max-len"`
	}
	type tool struct {
		Enable   []string `yaml:"enable"`
		Settings inner    `yaml:"settings"`
	}
	dir := tree(t, map[string]string{"vxc.yml": "fmt:\n  enable: [gofmt]\n  settings:\n    max-lne: 3\n"})
	s, err := config.LoadSuite(filepath.Join(dir, "vxc.yml"), nil)
	if err != nil {
		t.Fatal(err)
	}
	sec, _ := s.Section("fmt", nil)
	err = sec.Check(reflect.TypeFor[tool]())
	if err == nil || !strings.Contains(err.Error(), `vxc.yml:4: fmt: unknown key "max-lne"; did you mean "max-len"?`) {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadTakesNoKeyYet(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "load:\n  rate: 3\n"})
	if _, err := config.LoadSuite(filepath.Join(dir, "vxc.yml"), nil); err == nil || !strings.Contains(err.Error(), `unknown key "rate"`) {
		t.Fatalf("err = %v", err)
	}
}

func TestBothSpellingsInOneFolderAreAnError(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "", "vxc.yaml": "", "sub/x": ""})
	_, err := config.Nearest(filepath.Join(dir, "sub"), "", config.SuiteNames)
	if err == nil || !strings.Contains(err.Error(), "vxc.yml and ") || !strings.Contains(err.Error(), "vxc.yaml exist; keep one") {
		t.Fatalf("err = %v", err)
	}
}

func TestNearestStopsAtTheRepositoryRoot(t *testing.T) {
	dir := tree(t, map[string]string{"repo/sub/x": ""})
	if err := os.Mkdir(filepath.Join(dir, "repo", ".git"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "vxc.yml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := config.Nearest(filepath.Join(dir, "repo", "sub"), "", config.SuiteNames); err != nil || got != "" {
		t.Fatalf("found %q above the repository root: %v", got, err)
	}
}

func resolve(t *testing.T, dir, tool string, names ...string) (config.Source, string) {
	t.Helper()
	var warn bytes.Buffer
	src, err := config.Resolve(dir, "", tool, func() (string, error) { return config.Nearest(dir, "", names) }, &warn)
	if err != nil {
		t.Fatal(err)
	}
	return src, warn.String()
}

func TestTheSuiteSectionWinsWholeAndNamesTheShadowedFile(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "fmt:\n  enable: [gofumpt]\n", "sub/.vxfmt.yml": "enable: [gofmt]\n"})
	src, warn := resolve(t, filepath.Join(dir, "sub"), "fmt", ".vxfmt.yml")
	if !src.Found || src.Section.Tool != "fmt" || src.Shadowed != filepath.Join(dir, "sub", ".vxfmt.yml") {
		t.Fatalf("src = %+v", src)
	}
	if !strings.Contains(warn, ".vxfmt.yml is ignored") || src.Section.String() != filepath.Join(dir, "vxc.yml")+" (fmt: section)" {
		t.Fatalf("warn = %q, source = %s", warn, src.Section)
	}
}

func TestASuiteWithoutTheSectionFallsBackToThePerToolFile(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "lint: {}\n", ".vxfmt.yml": "enable: [gofmt]\n"})
	src, warn := resolve(t, dir, "fmt", ".vxfmt.yml")
	if !src.Found || src.Section.Tool != "" || src.Section.Path != filepath.Join(dir, ".vxfmt.yml") || warn != "" {
		t.Fatalf("src = %+v warn = %q", src, warn)
	}
	if src, _ := resolve(t, dir, "test", ".vxtest.yml"); src.Found {
		t.Fatalf("no test config, found %+v", src)
	}
}

func TestOpenReadsTheToolsSectionOfANamedSuite(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yaml": "test:\n  all: true\n"})
	if _, err := config.Open(filepath.Join(dir, "vxc.yaml"), "lint", nil); err == nil || !strings.Contains(err.Error(), "has no lint: section") {
		t.Fatalf("err = %v", err)
	}
	sec, err := config.Open(filepath.Join(dir, "vxc.yaml"), "test", nil)
	if err != nil || sec.Tool != "test" {
		t.Fatalf("sec = %+v err = %v", sec, err)
	}
}

func TestSetSectionAddsAndReplacesOnlyWithForce(t *testing.T) {
	dir := tree(t, nil)
	p := filepath.Join(dir, "vxc.yml")
	if err := config.SetSection(p, "lint", "rules:\n  layout: off\n", false); err != nil {
		t.Fatal(err)
	}
	if err := config.SetSection(p, "fmt", "enable: [gofmt]\n", false); err != nil {
		t.Fatal(err)
	}
	if err := config.SetSection(p, "lint", "rules: {}\n", false); err == nil {
		t.Fatal("replaced a section without force")
	}
	if err := config.SetSection(p, "lint", "rules:\n  layout: warn\n", true); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	want := "# yaml-language-server: $schema=" + config.SchemaURL + "\nfmt:\n  enable: [gofmt]\nlint:\n  rules:\n    layout: warn\n"
	if string(data) != want {
		t.Fatalf("got\n%s\nwant\n%s", data, want)
	}
	s, err := config.LoadSuite(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Section("fmt", nil); !ok {
		t.Fatal("fmt section lost")
	}
}

func TestAPerToolFileKeepsTheSameKeysInsideTheSuite(t *testing.T) {
	alone := "rules:\n  alpha: warn\n"
	dir := tree(t, map[string]string{".vxlint.yml": alone, "vxc.yml": "lint:\n  rules:\n    alpha: warn\n"})
	a, err := config.Load(filepath.Join(dir, ".vxlint.yml"), schema)
	if err != nil {
		t.Fatal(err)
	}
	sec, err := config.Open(filepath.Join(dir, "vxc.yml"), "lint", nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := config.ParseSection(sec, schema)
	if err != nil {
		t.Fatal(err)
	}
	if a.Level("alpha", "x.go") != b.Level("alpha", "x.go") || b.Dir != dir {
		t.Fatalf("alone %v, in the suite %v (dir %s)", a.Level("alpha", "x.go"), b.Level("alpha", "x.go"), b.Dir)
	}
	if _, err := config.Parse("vxc.yml", []byte("rulse: {}\n"), schema); err == nil || !strings.Contains(err.Error(), `did you mean "rules"?`) {
		t.Fatalf("err = %v", err)
	}
}

func TestANearerSuiteWithoutTheSectionDoesNotHideAFartherOne(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "fmt:\n  enable: [gofumpt]\n", "sub/vxc.yml": "lint: {}\n"})
	src, _ := resolve(t, filepath.Join(dir, "sub"), "fmt", ".vxfmt.yml")
	if !src.Found || src.Section.Path != filepath.Join(dir, "vxc.yml") {
		t.Fatalf("src = %+v", src)
	}
}

func TestStrictFalseWarnsOnUnknownKeysInsideASection(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "strict: false\nlint:\n  rulse: {}\n"})
	var warn bytes.Buffer
	sec, err := config.Open(filepath.Join(dir, "vxc.yml"), "lint", &warn)
	if err != nil {
		t.Fatal(err)
	}
	c, err := config.ParseSection(sec, schema)
	if err != nil || c == nil || !strings.Contains(warn.String(), `vxc.yml:3: lint: unknown key "rulse"; did you mean "rules"? (ignored: strict is false)`) {
		t.Fatalf("err = %v warn = %q", err, warn.String())
	}
}

func TestSuitePathKeepsTheExistingSpelling(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yaml": ""})
	if got, err := config.SuitePath(dir); err != nil || got != filepath.Join(dir, "vxc.yaml") {
		t.Fatalf("got %q %v", got, err)
	}
	if got, _ := config.SuitePath(t.TempDir()); filepath.Base(got) != "vxc.yml" {
		t.Fatalf("got %q", got)
	}
}

func TestAToolsMemoryKeyWinsOverTheTopLevelOneKeyByKey(t *testing.T) {
	dir := tree(t, map[string]string{"vxc.yml": "memory:\n  gc_percent: 200\n  limit: 1GiB\nlint:\n  memory:\n    limit: 4GiB\n"})
	s, err := config.LoadSuite(filepath.Join(dir, "vxc.yml"), nil)
	if err != nil {
		t.Fatal(err)
	}
	sec, _ := s.Section("lint", nil)
	c, err := config.ParseSection(sec, schema)
	if err != nil {
		t.Fatal(err)
	}
	if c.Memory.GCPercent != 200 || c.Memory.Limit != "4GiB" {
		t.Fatalf("memory = %+v, want gc_percent 200 from the top level and limit 4GiB from lint:", c.Memory)
	}
}

func TestATopLevelMemoryKeyIsChecked(t *testing.T) {
	for body, want := range map[string]string{"memory:\n  gc: 200\n": `unknown key "gc"`, "memory:\n  limit: 1GB\n": "memory.limit"} {
		dir := tree(t, map[string]string{"vxc.yml": body})
		if _, err := config.LoadSuite(filepath.Join(dir, "vxc.yml"), nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
}
