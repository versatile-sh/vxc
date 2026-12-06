package gocmd_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/gocmd"
)

func TestANestedEmbeddedFileInTheModuleCacheRunsACompileCommandAgain(t *testing.T) {
	c := newMemoCase(t, module)
	modCache := t.TempDir()
	dep := filepath.Join(modCache, "example.com", "x@v1.0.0")
	writeFile(t, filepath.Join(dep, "x.go"), "package x\n\nimport _ \"embed\"\n\n//go:embed data/x.txt\nvar X string\n")
	writeFile(t, filepath.Join(dep, "data", "x.txt"), "one\n")
	c.call.Environ = append(c.call.Environ, "GOMODCACHE="+modCache, "GOFLAGS=-mod=mod")
	c.call.Content = true
	c.out = func() []byte {
		a, _ := json.Marshal(map[string]any{"Dir": filepath.Join(c.dir, "a")})
		x, _ := json.Marshal(map[string]any{"Dir": dep, "Module": map[string]string{"Dir": dep}})
		return append(a, x...)
	}
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	writeFile(t, filepath.Join(dep, "data", "x.txt"), "two\n")
	c.settle()
	c.wantRuns(2, "an embedded file edited in a subfolder of a module cache package")
}

func TestAScriptAsTheToolchainGoKeepsNothing(t *testing.T) {
	root := privateGoroot(t)
	bin := filepath.Join(root, "bin")
	if err := os.Rename(filepath.Join(bin, "go"), filepath.Join(bin, "go.real")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(bin, "go"), "#!/bin/sh\nexec "+filepath.Join(bin, "go.real")+" \"$@\"\n")
	if err := os.Chmod(filepath.Join(bin, "go"), 0o700); err != nil {
		t.Fatal(err)
	}
	c := newMemoCase(t, module)
	c.call.Environ = os.Environ()
	c.wantRuns(1, "cold")
	c.wantRuns(2, "a GOROOT/bin/go that is a script running another program")
	runs := 0
	for range 2 {
		if _, err := gocmd.MemoEnv(t.Context(), t.TempDir(), c.memo.Now, c.dir, os.Environ(), func(ctx context.Context, dir string) (gocmd.Env, error) {
			runs++
			return gocmd.RunEnv(ctx, dir, os.Environ())
		}); err != nil {
			t.Fatal(err)
		}
	}
	if runs != 2 {
		t.Fatalf("go env through a script as GOROOT/bin/go ran %d times, want 2", runs)
	}
}

func TestAnUnsetGOCACHEFollowsXDGCacheHome(t *testing.T) {
	c := newMemoCase(t, module)
	c.call.Content = true
	var environ []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GOCACHE=") && !strings.HasPrefix(kv, "XDG_CACHE_HOME=") {
			environ = append(environ, kv)
		}
	}
	c.call.Environ = append(environ, "XDG_CACHE_HOME="+t.TempDir())
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	c.call.Environ = append(environ, "XDG_CACHE_HOME="+t.TempDir())
	c.wantRuns(2, "another XDG_CACHE_HOME while GOCACHE is unset")
}

func TestTheDefaultCgoSettingFollowsTheCCompilerOnPath(t *testing.T) {
	root := privateGoroot(t)
	cc := t.TempDir()
	writeFile(t, filepath.Join(cc, "gcc"), "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(filepath.Join(cc, "gcc"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC", "")
	if err := os.Unsetenv("CC"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(root, "bin")+string(os.PathListSeparator)+cc)
	c := newMemoCase(t, map[string]string{"go.mod": module["go.mod"], "m.go": "package m\n", "c.go": "//go:build cgo\n\npackage m\n"})
	c.call.Environ = os.Environ()
	c.out = goList(c, "list", "-e", "-json=Dir,GoFiles", "./...")
	c.wantRuns(1, "cold")
	if out := c.output(); c.runs != 1 || !strings.Contains(string(out), "c.go") {
		t.Fatalf("no edit: %d runs, output %s", c.runs, out)
	}
	if err := os.Remove(filepath.Join(cc, "gcc")); err != nil {
		t.Fatal(err)
	}
	c.settle()
	if out := c.output(); strings.Contains(string(out), "c.go") {
		t.Fatalf("with no C compiler on PATH cgo is off, yet the output still lists c.go after %d runs: %s", c.runs, out)
	}
}

func TestARetargetedDefaultCCompilerChangesTheGoEnvKey(t *testing.T) {
	root := privateGoroot(t)
	ccDir, targets := t.TempDir(), t.TempDir()
	for _, name := range []string{"one", "two"} {
		writeFile(t, filepath.Join(targets, name), "#!/bin/sh\necho 'gcc version 14.1."+name+"' >&2\n")
		if err := os.Chmod(filepath.Join(targets, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(ccDir, "gcc")
	if err := os.Symlink(filepath.Join(targets, "one"), link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC", "")
	if err := os.Unsetenv("CC"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(root, "bin")+string(os.PathListSeparator)+ccDir)
	c := newMemoCase(t, module)
	c.call.Environ = os.Environ()
	runs := 0
	envRun := func(ctx context.Context, dir string) (gocmd.Env, error) {
		runs++
		return gocmd.RunEnv(ctx, dir, os.Environ())
	}
	cacheDir := t.TempDir()
	for range 2 {
		if _, err := gocmd.MemoEnv(t.Context(), cacheDir, c.memo.Now, c.dir, os.Environ(), envRun); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(targets, "two"), link); err != nil {
		t.Fatal(err)
	}
	if _, err := gocmd.MemoEnv(t.Context(), cacheDir, c.memo.Now, c.dir, os.Environ(), envRun); err != nil {
		t.Fatal(err)
	}
	if runs != 2 {
		t.Fatalf("go env ran %d times around a gcc link retargeted to another compiler, want 2", runs)
	}
}

func TestACompileCommandFollowsTheCCompilerVersion(t *testing.T) {
	cc := filepath.Join(t.TempDir(), "cc")
	version := func(v string) {
		writeFile(t, cc, "#!/bin/sh\necho 'gcc version "+v+" (probe)' >&2\n")
		if err := os.Chmod(cc, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	version("14.1.0")
	c := newMemoCase(t, module)
	c.call.Content = true
	c.call.Environ = append(os.Environ(), "CC="+cc, "CGO_ENABLED=1")
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	version("15.0.0")
	c.settle()
	c.wantRuns(2, "another C compiler version")
}

func TestACompileCommandFollowsTheCCompilerWithNoEnvOnPath(t *testing.T) {
	root := privateGoroot(t)
	ccDir := t.TempDir()
	cc := filepath.Join(ccDir, "gcc")
	version := func(v string) {
		writeFile(t, cc, "#!/bin/sh\necho 'gcc version "+v+" (probe)' >&2\n")
		if err := os.Chmod(cc, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	version("14.1.0")
	t.Setenv("PATH", filepath.Join(root, "bin")+string(os.PathListSeparator)+ccDir)
	c := newMemoCase(t, module)
	c.call.Content = true
	c.call.Environ = append(os.Environ(), "CGO_ENABLED=1")
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	version("15.0.0")
	c.settle()
	c.wantRuns(2, "another C compiler version with no env on PATH")
}

func TestACompileCommandWhoseCompilerProbeFailsIsNeverKept(t *testing.T) {
	cc := filepath.Join(t.TempDir(), "cc")
	writeFile(t, cc, "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(cc, 0o700); err != nil {
		t.Fatal(err)
	}
	c := newMemoCase(t, module)
	c.call.Content = true
	c.call.Environ = append(os.Environ(), "CC="+cc, "CGO_ENABLED=1")
	c.neverKept("a C compiler whose -### probe fails")
}

func TestACompileListingWithACgoPackageMissingItsCompiledFilesIsNotKept(t *testing.T) {
	c := newMemoCase(t, module)
	c.call.Content = true
	c.call.Args = []string{"list", "-e", "-compiled", "-export", "-deps", "./..."}
	c.out = func() []byte {
		line, _ := json.Marshal(map[string]any{"ImportPath": "example.com/m/a", "Dir": filepath.Join(c.dir, "a"), "GoFiles": []string{"a.go"}, "CgoFiles": []string{"c.go"}})
		main, _ := json.Marshal(map[string]any{"ImportPath": "example.com/m/a.test", "Dir": filepath.Join(c.dir, "a")})
		return append(line, main...)
	}
	c.neverKept("a cgo package that the listing left without compiled files")
}

func TestACompileListingWithATestMainIsKept(t *testing.T) {
	c := newMemoCase(t, module)
	c.call.Content = true
	c.call.Args = []string{"list", "-e", "-compiled", "-test", "./a"}
	c.out = func() []byte {
		line, _ := json.Marshal(map[string]any{"ImportPath": "example.com/m/a", "Dir": filepath.Join(c.dir, "a"), "CompiledGoFiles": []string{"a.go"}})
		main, _ := json.Marshal(map[string]any{"ImportPath": "example.com/m/a.test", "Dir": filepath.Join(c.dir, "a")})
		return append(line, main...)
	}
	c.wantRuns(1, "cold")
	c.wantRuns(1, "a test main, which go list -compiled lists without compiled files")
}

func TestAPatternOverTheToolchainListsANewToolchainPackage(t *testing.T) {
	for _, pattern := range []string{"std", "fmt/..."} {
		t.Run(pattern, func(t *testing.T) {
			root := privateGoroot(t)
			c := newMemoCase(t, map[string]string{"go.mod": module["go.mod"], "m.go": "package m\n"})
			c.call.Environ = os.Environ()
			c.call.Args = []string{"list", "-e", "-json=ImportPath,Dir", pattern}
			c.out = goList(c, c.call.Args...)
			c.output()
			c.output()
			writeFile(t, filepath.Join(root, "src", "fmt", "zzprobe", "p.go"), "package zzprobe\n")
			c.settle()
			if out := c.output(); !strings.Contains(string(out), "fmt/zzprobe") {
				t.Fatalf("%s: a new package under GOROOT/src/fmt is missing from the output after %d runs", pattern, c.runs)
			}
		})
	}
}

func TestAnAnswerIsKeptOnTheSecondMissOfACommand(t *testing.T) {
	c := newMemoCase(t, module)
	c.memo.Eager = false
	c.wantRuns(1, "cold")
	c.wantRuns(2, "the first rerun, which keeps the answer")
	c.wantRuns(2, "no edit")
}
