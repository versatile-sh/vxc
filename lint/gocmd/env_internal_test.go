package gocmd

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestGoEnvIsMemoisedUntilWhatItReadsChanges(t *testing.T) {
	dir, cacheDir := t.TempDir(), t.TempDir()
	mod := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(mod, []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runs := 0
	run := func(context.Context, string) (Env, error) {
		runs++
		return Env{GoVersion: "go1.99", GoMod: mod}, nil
	}
	for range 2 {
		env, err := MemoEnv(t.Context(), cacheDir, dir, os.Environ(), run)
		if err != nil || env.GoVersion != "go1.99" {
			t.Fatalf("env = %+v, %v", env, err)
		}
	}
	if runs != 1 {
		t.Fatalf("go env ran %d times for an unchanged module, want 1", runs)
	}
	if err := os.WriteFile(mod, []byte("module example.com/m\n\ngo 1.23\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := MemoEnv(t.Context(), cacheDir, dir, os.Environ(), run); err != nil || runs != 2 {
		t.Fatalf("go env ran %d times after a go.mod edit, want 2 (%v)", runs, err)
	}
	if _, err := MemoEnv(t.Context(), cacheDir, dir, append(os.Environ(), "GOFLAGS=-tags=x"), run); err != nil || runs != 3 {
		t.Fatalf("go env ran %d times after a GOFLAGS change, want 3 (%v)", runs, err)
	}
}
