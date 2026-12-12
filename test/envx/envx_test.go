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

func TestCommandCarriesOnlyAScopedEnvironment(t *testing.T) {
	if cmd := envx.Command(t.Context(), "", "go"); cmd.Env != nil {
		t.Fatalf("unscoped: env %v, want the inherited one", cmd.Env)
	}
	ctx := envx.With(t.Context(), []string{"ONLY=1"})
	if cmd := envx.Command(ctx, "", "go"); len(cmd.Env) != 1 || cmd.Env[0] != "ONLY=1" {
		t.Fatalf("scoped: env %v", cmd.Env)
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
