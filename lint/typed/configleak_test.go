package typed_test

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func hostTestdata(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "host", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func pick(t *testing.T, as []typed.Analyzer, name string) typed.Analyzer {
	t.Helper()
	for _, a := range as {
		if a.Name == name {
			return a
		}
	}
	t.Fatalf("no analyzer %s", name)
	return typed.Analyzer{}
}

func TestConfigureDoesNotLeakBetweenRequests(t *testing.T) {
	as, err := full.Select([]string{"ineffassign", "unused", "shadow"})
	if err != nil {
		t.Fatal(err)
	}
	set := map[string]map[string]any{
		"ineffassign": {"check-escaping-errors": true},
		"unused":      {"field-writes-are-uses": false},
		"shadow":      {"strict": true},
	}
	first, err := full.Configure(as, set)
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, hostTestdata(t), pick(t, first, "ineffassign").Analyzer, "ineffassignescaping")
	if got := pick(t, first, "shadow").Flags.Lookup("strict").Value.String(); got != "true" {
		t.Fatalf("shadow strict = %s with strict set", got)
	}

	second, err := full.Configure(as, nil)
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, hostTestdata(t), pick(t, second, "ineffassign").Analyzer, "ineffassignescapingoff")
	analysistest.Run(t, hostTestdata(t), pick(t, second, "unused").Analyzer, "unused")
	if got := pick(t, second, "shadow").Flags.Lookup("strict").Value.String(); got != "false" {
		t.Fatalf("shadow strict = %s leaked into a request without settings", got)
	}
}

func TestConfigureResetsListFlags(t *testing.T) {
	as, err := full.Select([]string{"printf"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := full.Configure(as, map[string]map[string]any{"printf": {"funcs": []any{"a.Logf"}}}); err != nil {
		t.Fatal(err)
	}
	out, err := full.Configure(as, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := pick(t, out, "printf").Flags.Lookup("funcs").Value.String(); strings.Contains(got, "a.Logf") {
		t.Fatalf("printf funcs kept a.Logf: %s", got)
	}
}
