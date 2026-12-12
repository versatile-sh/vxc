package envx_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/versatile-sh/vxc/test/envx"
)

func TestLookupTakesTheLastValue(t *testing.T) {
	if v, ok := envx.Lookup([]string{"A=1", "B=2", "A=3"}, "A"); !ok || v != "3" {
		t.Fatalf("got %q %v", v, ok)
	}
	if _, ok := envx.Lookup([]string{"A=1"}, "B"); ok {
		t.Fatal("B is not set")
	}
}

func TestAProgramNotOnTheScopedPathIsNotFoundEvenIfTheProcessPathHasIt(t *testing.T) {
	dir := t.TempDir()
	name := "only-on-the-process-path"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if _, err := envx.LookPath(nil, false, name); err != nil {
		t.Fatalf("the process PATH must find it: %v", err)
	}
	if _, err := envx.LookPath([]string{"PATH=" + t.TempDir()}, true, name); err == nil {
		t.Fatal("found on the process PATH although the scoped PATH lacks it")
	}
}

func TestTempDirFollowsTheScopedEnvironment(t *testing.T) {
	if got := envx.TempDir(t.Context()); got != "" {
		t.Fatalf("unscoped: %q", got)
	}
	if got := envx.TempDir(envx.With(t.Context(), []string{"TMPDIR=/scoped"})); got != "/scoped" && runtime.GOOS != "windows" {
		t.Fatalf("scoped: %q", got)
	}
}

func TestLookPathUsesThePathOfTheScopedEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PATHEXT")
	}
	dir := t.TempDir()
	tool := filepath.Join(dir, "scoped-tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := envx.LookPath([]string{"PATH=" + dir}, true, "scoped-tool")
	if err != nil || got != tool {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := envx.LookPath([]string{"PATH=" + t.TempDir()}, true, "scoped-tool"); err == nil {
		t.Fatal("found a tool that is not on the scoped PATH")
	}
}

func TestWindowsLookPathUsesThePathAndPathextOfTheEnvironment(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"tool.exe", "script.cmd", "plain"} {
		if err := os.WriteFile(filepath.Join(dir, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env := []string{"PATH=" + dir + ";" + t.TempDir(), "PATHEXT=.EXE;.CMD"}
	for name, want := range map[string]string{"tool": "tool.exe", "tool.exe": "tool.exe", "script": "script.cmd"} {
		if got, err := envx.LookPathAs(env, "windows", name); err != nil || got != filepath.Join(dir, want) {
			t.Fatalf("%s: got %q, %v", name, got, err)
		}
	}
	if _, err := envx.LookPathAs(env, "windows", "plain"); err == nil {
		t.Fatal("a file without a PATHEXT extension was found")
	}
	if _, err := envx.LookPathAs([]string{"PATH=" + t.TempDir()}, "windows", "tool"); err == nil {
		t.Fatal("found a tool that is not on the scoped PATH")
	}
}
