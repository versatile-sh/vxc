package typed_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

const (
	levelSrc = `package level

type Level int

const (
	Low Level = iota
	Mid
	High
)
`
	useSrc = `package use

import "example.com/m/level"

func Pick(l level.Level) {
	switch l {
	case level.Low:
	}
}
`
)

func exhaustiveModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "level/level.go"), levelSrc)
	writeFile(t, filepath.Join(dir, "use/use.go"), useSrc)
	return dir
}

func TestExhaustiveReadsTheEnumsOfADependencyThroughItsFacts(t *testing.T) {
	dir := exhaustiveModule(t)
	store := cache.NewMemory()
	want := []string{"use/use.go:6: exhaustive: missing cases in expression switch: level.Mid, level.High"}
	if got := lint(t, dir, store, nil, "v1", "exhaustive").findings; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	edit(t, filepath.Join(dir, "use/use.go"), "case level.Low:", "case level.Low:\n\t\t_ = 1")
	again := lint(t, dir, store, nil, "v1", "exhaustive")
	if !slices.Equal(again.findings, []string{"use/use.go:6: exhaustive: missing cases in expression switch: level.Mid, level.High"}) {
		t.Fatalf("with the dependency's facts from the cache: %q", again.findings)
	}
	edit(t, filepath.Join(dir, "level/level.go"), "\tHigh\n", "\tHigh\n\tTop\n")
	last := lint(t, dir, store, nil, "v1", "exhaustive")
	if !slices.Equal(last.findings, []string{"use/use.go:6: exhaustive: missing cases in expression switch: level.Mid, level.High, level.Top"}) {
		t.Fatalf("after a new enum member: %q", last.findings)
	}
}
