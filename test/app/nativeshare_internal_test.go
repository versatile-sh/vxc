package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/test/build"
)

func TestEveryUserOfASharedBuildHearsThatGoListedTheFolders(t *testing.T) {
	dir := t.TempDir()
	if err := errors.Join(os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/s\n\ngo 1.26\n"), 0o600), os.WriteFile(filepath.Join(dir, "s.go"), []byte("package s\n"), 0o600)); err != nil {
		t.Fatal(err)
	}
	s := newNativeShare(loaded{})
	defer s.close()
	s.groups[dir] = []build.Package{{ImportPath: "example.com/s", Dir: dir, ModulePath: "example.com/s", GoFiles: []string{"s.go"}}}
	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	_, _ = s.resolve(t.Context(), dir, options{build: "scheduled"}, nil, env, build.Instrument{})
	heard := false
	_, _ = s.resolve(t.Context(), dir, options{build: "scheduled", byGo: func() { heard = true }}, nil, env, build.Instrument{})
	if !heard {
		t.Error("the second user of the build does not know that go listed the folders")
	}
}
