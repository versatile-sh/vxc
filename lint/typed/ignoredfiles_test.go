package typed_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

func ignoredFilesFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "a.go"), "package m\n")
	writeFile(t, filepath.Join(dir, "b_windows.go"), "//go:build linux\n// +build !linux\n\npackage m\n")
	writeFile(t, filepath.Join(dir, "ignore.go"), "//go:build ignore\n// +build !ignore\n\npackage m\n")
	return dir
}

func TestBuildExcludedFilesReachTheAnalyzers(t *testing.T) {
	dir := ignoredFilesFixture(t)
	want := []string{
		"b_windows.go:2: buildtag: +build lines do not match //go:build condition",
		"ignore.go:2: buildtag: +build lines do not match //go:build condition",
	}
	store := cache.NewMemory()
	for _, st := range []cache.Store{nil, store, store} {
		if got := lint(t, dir, st, nil, "v1", "buildtag").findings; !slices.Equal(got, want) {
			t.Fatalf("findings = %q, want the golangci-lint 2.15.0 findings %q", got, want)
		}
	}
	edit(t, filepath.Join(dir, "ignore.go"), "!ignore", "ignore")
	if got := lint(t, dir, store, nil, "v1", "buildtag").findings; !slices.Equal(got, want[:1]) {
		t.Fatalf("after fixing the ignored file, findings = %q, want %q", got, want[:1])
	}
}
