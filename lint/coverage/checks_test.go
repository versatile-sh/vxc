package coverage_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/tools/staticcheck/analysis/lint"
	"github.com/versatile-sh/vxc/tools/staticcheck/quickfix"
	"github.com/versatile-sh/vxc/tools/staticcheck/simple"
	"github.com/versatile-sh/vxc/tools/staticcheck/staticcheck"
	"github.com/versatile-sh/vxc/tools/staticcheck/stylecheck"

	"github.com/versatile-sh/vxc/lint/host/catalog"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

var titleMarkdown = strings.NewReplacer("\\'", "`", "\\\"", "`")

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.TrimSpace(line)
}

func checks() map[string][]catalog.Check {
	var sc []catalog.Check
	for _, a := range append(append(append(append([]*lint.Analyzer{}, staticcheck.Analyzers...), simple.Analyzers...), stylecheck.Analyzers...), quickfix.Analyzers...) {
		c := catalog.Check{ID: a.Analyzer.Name, Description: titleMarkdown.Replace(a.Doc.Title)}
		if a.Doc.NonDefault {
			c.Tags = []string{"non-default"}
		}
		sc = append(sc, c)
	}
	var vet []catalog.Check
	for _, n := range full.Members["govet"] {
		vet = append(vet, catalog.Check{ID: n, Description: firstLine(full.Registry[n].Doc)})
	}
	return map[string][]catalog.Check{
		"staticcheck": sc,
		"govet":       vet,
		"gocritic":    catalog.Gocritic(),
		"gosec":       catalog.Gosec(),
		"revive":      catalog.Revive(),
	}
}

func TestChecksAreCurrent(t *testing.T) {
	want, err := json.MarshalIndent(checks(), "", " ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if *update {
		if err := os.WriteFile("checks.json", want, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile("checks.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("lint/coverage/checks.json is stale: go test ./lint/coverage -update")
	}
}
