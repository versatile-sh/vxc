package typed_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func skipFixture(t *testing.T, brokenSrc string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "c/c.go"), brokenSrc)
	writeFile(t, filepath.Join(dir, "a/a.go"), "package a\n\nimport \"example.com/m/c\"\n\nfunc F() int {\n\tx := 1\n\tx = 2\n\treturn c.V\n}\n")
	return dir
}

func skipRun(t *testing.T, dir string, store cache.Store, skip bool) (findings []string, cut bool) {
	t.Helper()
	as, err := full.Select([]string{"ineffassign"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Store: store, Workers: 2, Version: "v1", Levers: typed.AllLevers(), SkipOnIllTyped: skip})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range res.Findings {
		rel, _ := filepath.Rel(dir, f.Pos.Filename)
		findings = append(findings, rel+":"+f.Rule)
	}
	slices.Sort(findings)
	return findings, res.Cut
}

const brokenC = "package c\n\nvar V int = \"s\"\n"

const fixedC = "package c\n\nvar V int = 1\n"

func TestAnIllTypedRootStopsTheAnalysisOfThePackagesAfterIt(t *testing.T) {
	dir := skipFixture(t, brokenC)
	cut, wasCut := skipRun(t, dir, nil, true)
	if !wasCut || strings.Contains(strings.Join(cut, " "), "ineffassign") || !strings.Contains(strings.Join(cut, " "), "c/c.go:typecheck") {
		t.Errorf("cut=%v findings %v", wasCut, cut)
	}
	full, wasCut := skipRun(t, dir, nil, false)
	if wasCut || !strings.Contains(strings.Join(full, " "), "a/a.go:ineffassign") {
		t.Errorf("cut=%v findings %v", wasCut, full)
	}
}

func TestACutRunLeavesNoPartialEntryInTheCache(t *testing.T) {
	dir := skipFixture(t, brokenC)
	store := cache.NewMemory()
	skipRun(t, dir, store, true)
	broken, _ := skipRun(t, dir, store, false)
	if want, _ := skipRun(t, dir, nil, false); !slices.Equal(broken, want) {
		t.Errorf("broken tree after a cut run: %v, want %v", broken, want)
	}
	skipRun(t, dir, store, true)
	writeFile(t, filepath.Join(dir, "c/c.go"), fixedC)
	fixed, wasCut := skipRun(t, dir, store, true)
	want, _ := skipRun(t, dir, nil, false)
	if wasCut || !slices.Equal(fixed, want) || !strings.Contains(strings.Join(fixed, " "), "a/a.go:ineffassign") {
		t.Errorf("fixed tree: cut=%v %v, want %v", wasCut, fixed, want)
	}
}
