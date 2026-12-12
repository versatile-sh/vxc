package app

import (
	"encoding/json"
	"flag"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func suite(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files[".git/HEAD"] = ""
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

func TestTestSectionSetsEveryFlagBelowEnvAndFlags(t *testing.T) {
	t.Setenv("VXTEST_CACHE", "")
	dir := suite(t, map[string]string{"vxc.yml": "test:\n  format: json\n  cache: /from/file\n  procs: 3\n  all: true\n  ignore: [docs/**, '*.md']\n"})
	o, err := parse(t.Context(), dir, nil, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if o.format != "json" || o.cache != "/from/file" || o.res.procs != 3 || !o.all || strings.Join(o.ignore, ",") != "docs/**,*.md" {
		t.Fatalf("file not applied: %+v", o)
	}
	t.Setenv("VXTEST_CACHE", "/from/env")
	if o, _ = parse(t.Context(), dir, nil, io.Discard); o.cache != "/from/env" {
		t.Fatalf("env must beat the file: %q", o.cache)
	}
	if o, _ = parse(t.Context(), dir, []string{"-cache", "/from/flag", "-format", "text", "-ignore", "x"}, io.Discard); o.cache != "/from/flag" || o.format != "text" || strings.Join(o.ignore, ",") != "x" {
		t.Fatalf("flags must beat env and file: %+v", o)
	}
	if o, _ = parse(t.Context(), dir, []string{"-no-config"}, io.Discard); o.format != "text" || o.all {
		t.Fatalf("-no-config must ignore the file: %+v", o)
	}
}

func TestVxtestOwnFileAndErrors(t *testing.T) {
	dir := suite(t, map[string]string{".vxtest.yaml": "granularity: test\n"})
	if o, err := parse(t.Context(), dir, nil, io.Discard); err != nil || o.granularity != "test" {
		t.Fatalf("the per-tool file: %+v %v", o, err)
	}
	for body, want := range map[string]string{
		"test:\n  granularty: test\n": `vxc.yml:2: test: unknown key "granularty"; did you mean "granularity"?`,
		"test:\n  config: x\n":        `unknown key "config"`,
		"test:\n  procs: many\n":      `vxc.yml:2: test: procs: parse error`,
		"test:\n  format: xml\n":      `unknown format "xml"`,
	} {
		dir := suite(t, map[string]string{"vxc.yml": body})
		if _, err := parse(t.Context(), dir, nil, io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
}

func TestSchemaTestSectionListsEveryFlag(t *testing.T) {
	raw, err := os.ReadFile("../../docs/vxc.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties struct {
			Test struct {
				Properties map[string]struct {
					Description string `json:"description"`
				} `json:"properties"`
			} `json:"test"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	var o options
	var cf configFlags
	var flags []string
	flagSet(&o, &cf, io.Discard).VisitAll(func(f *flag.Flag) {
		if !slices.Contains(notInFile, f.Name) {
			flags = append(flags, f.Name)
		}
	})
	got := slices.Sorted(maps.Keys(schema.Properties.Test.Properties))
	if !slices.Equal(got, flags) {
		t.Fatalf("docs/vxc.schema.json test: lists %v, the flags are %v", got, flags)
	}
	for k, p := range schema.Properties.Test.Properties {
		if !strings.Contains(p.Description, "Configurable") {
			t.Errorf("test.%s: the description must say it is configurable", k)
		}
	}
}

func TestBothVxtestSpellingsAreAnError(t *testing.T) {
	dir := suite(t, map[string]string{".vxtest.yml": "all: true\n", ".vxtest.yaml": "all: true\n"})
	if _, err := parse(t.Context(), dir, nil, io.Discard); err == nil || !strings.Contains(err.Error(), "keep one") {
		t.Fatalf("err = %v", err)
	}
}

func TestStatsReadsTheCacheOfTheTestSection(t *testing.T) {
	t.Setenv("VXTEST_CACHE", "")
	dir := suite(t, map[string]string{"vxc.yml": "test:\n  cache: /from/file\n"})
	if v, ok := configValue(dir, "cache"); !ok || v != "/from/file" {
		t.Fatalf("got %q %v", v, ok)
	}
}
