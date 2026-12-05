package typed

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/typed/native"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestReportedNamesAreGolangciNames(t *testing.T) {
	raw, err := os.ReadFile("../coverage/golangci.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Linters []struct {
			Name string `json:"name"`
		} `json:"linters"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, l := range doc.Linters {
		known[l.Name] = true
	}
	for _, l := range host.Linters {
		checkReportedName(t, "host", l.Name, l.Analyzer.Name, known)
	}
	govet := typedapi.Members()["govet"]
	for _, l := range slices.Concat(native.Linters, native.Owned) {
		if slices.Contains(govet, l.Analyzer.Name) {
			continue
		}
		checkReportedName(t, "native", l.Analyzer.Name, l.Analyzer.Name, known)
	}
}

func checkReportedName(t *testing.T, kind, want, got string, known map[string]bool) {
	t.Helper()
	if !known[want] {
		t.Errorf("%s linter %q is not a golangci-lint 2.15.0 linter in lint/coverage/golangci.json", kind, want)
	}
	if got != want {
		t.Errorf("%s linter %q reports its findings as %q; golangci-lint 2.15.0 reports them as %q", kind, want, got, want)
	}
}
