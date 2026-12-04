package modernize_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/modernize"
)

var upstream = map[string]string{
	"any":               "any",
	"forvar":            "forvar",
	"omitzero":          "omitzero/...",
	"plusbuild":         "plusbuild",
	"slicesclip":        "slicesclip",
	"slicessort":        "slicessort",
	"rangeint":          "rangeint",
	"minmax":            "minmax/...",
	"slicescontains":    "slicescontains",
	"mapsloop":          "mapsloop",
	"reflecttypefor":    "reflecttypefor",
	"stringscutprefix":  "stringscutprefix/...",
	"errorsastype":      "errorsastype/...",
	"newexpr":           "newexpr",
	"stditerators":      "stditerators",
	"stringsbuilder":    "stringsbuilder",
	"testingcontext":    "testingcontext",
	"waitgroupgo":       "waitgroupgo",
	"atomictypes":       "atomictypes/...",
	"importcomment":     "./...",
	"reflecttypeassert": "reflecttypeassert",
	"slicesbackward":    "slicesbackward",
	"stringsseq":        "splitseq/...",
	"unsafefuncs":       "unsafefuncs",
	"embedlit":          "embedlit",
	"stringscut":        "stringscut",
}

func byName(t *testing.T, name string) *analysis.Analyzer {
	t.Helper()
	for _, a := range modernize.Suite {
		if a.Name == name {
			return a
		}
	}
	t.Fatalf("%s is not in the ported suite", name)
	return nil
}

func TestSubAnalyzersReportAndFixWhatTheUpstreamTestDataExpects(t *testing.T) {
	if len(upstream) != len(modernize.Suite) {
		t.Fatalf("%d test data sets for %d ported sub-analyzers", len(upstream), len(modernize.Suite))
	}
	for name, pattern := range upstream {
		t.Run(name, func(t *testing.T) {
			if name == "plusbuild" {
				t.Setenv("GOOS", "linux")
				t.Setenv("GOARCH", "amd64")
			}
			dir := analysistest.TestData()
			patterns := []string{pattern}
			switch name {
			case "importcomment":
				dir = filepath.Join(dir, "importcommentmod")
			case "stringsseq":
				patterns = append(patterns, "fieldsseq")
			}
			analysistest.RunWithSuggestedFixes(t, dir, byName(t, name), patterns...)
		})
	}
}

func TestWithoutDropsTheDisabledSubAnalyzers(t *testing.T) {
	got := modernize.Without([]string{"any", "forvar"})
	if len(got) != len(modernize.Suite)-2 {
		t.Fatalf("Without kept %d of %d", len(got), len(modernize.Suite))
	}
	for _, a := range got {
		if a.Name == "any" || a.Name == "forvar" {
			t.Errorf("%s was not dropped", a.Name)
		}
	}
	if names := modernize.Names(); len(names) != len(modernize.Suite) {
		t.Errorf("Names lists %d of %d", len(names), len(modernize.Suite))
	}
}
