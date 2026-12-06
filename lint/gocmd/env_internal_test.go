package gocmd

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGoEnvIsMemoisedUntilWhatItReadsChanges(t *testing.T) {
	dir, cacheDir := t.TempDir(), t.TempDir()
	mod := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(mod, []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runs := 0
	root := goroot(t)
	run := func(context.Context, string) (Env, error) {
		runs++
		return Env{GoVersion: "go1.99", GoMod: mod, GOROOT: root}, nil
	}
	for range 2 {
		env, err := MemoEnv(t.Context(), cacheDir, time.Now, dir, os.Environ(), run)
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
	if _, err := MemoEnv(t.Context(), cacheDir, time.Now, dir, os.Environ(), run); err != nil || runs != 2 {
		t.Fatalf("go env ran %d times after a go.mod edit, want 2 (%v)", runs, err)
	}
	if _, err := MemoEnv(t.Context(), cacheDir, time.Now, dir, append(os.Environ(), "GOFLAGS=-tags=x"), run); err != nil || runs != 3 {
		t.Fatalf("go env ran %d times after a GOFLAGS change, want 3 (%v)", runs, err)
	}
}

func TestAGoEnvAnswerIsNotKeptWhenItsInputsChangedWhileItRan(t *testing.T) {
	dir, cacheDir := t.TempDir(), t.TempDir()
	mod := filepath.Join(dir, "go.mod")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(mod, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	before, during := "module example.com/m\n\ngo 1.22\n", "module example.com/m\n\ngo 1.23\n"
	write(before)
	root := goroot(t)
	racing := func(context.Context, string) (Env, error) {
		write(during)
		return Env{GoVersion: "read while go.mod changed", GOROOT: root}, nil
	}
	if _, err := MemoEnv(t.Context(), cacheDir, time.Now, dir, os.Environ(), racing); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{before, during} {
		write(body)
		env, err := MemoEnv(t.Context(), cacheDir, time.Now, dir, os.Environ(), func(context.Context, string) (Env, error) {
			return Env{GoVersion: "fresh"}, nil
		})
		if err != nil || env.GoVersion != "fresh" {
			t.Fatalf("go env = %+v, %v; want the answer of a new run, not the one read while go.mod changed", env, err)
		}
	}
}

func TestAGoEnvAnswerIsKeptOnlyForTheToolchainOnPath(t *testing.T) {
	dir, cacheDir := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\nexec "+real+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	root := goroot(t)
	environs := map[string][]string{
		"a go wrapper on PATH":     append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH")),
		"a GOROOT of another go":   os.Environ(),
		"a GOROOT without a go":    os.Environ(),
		"an answer without GOROOT": os.Environ(),
	}
	answers := map[string]string{"a go wrapper on PATH": root, "a GOROOT of another go": filepath.Dir(bin), "a GOROOT without a go": t.TempDir()}
	for name, environ := range environs {
		runs := 0
		for range 2 {
			_, err := MemoEnv(t.Context(), cacheDir, time.Now, dir, append(environ, "GOFLAGS=-tags="+strings.ReplaceAll(name, " ", "_")), func(context.Context, string) (Env, error) {
				runs++
				return Env{GOROOT: answers[name]}, nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		if runs != 2 {
			t.Errorf("%s: go env ran %d times in 2 calls, want 2", name, runs)
		}
	}
}

func goroot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestEveryToolVersionFileIsPartOfTheGoEnvKey(t *testing.T) {
	for _, name := range []string{"mise.toml", "mise.lock", "mise.local.lock", ".config/mise.lock", ".tool-versions", ".go-version"} {
		dir := t.TempDir()
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
			t.Fatal(err)
		}
		before, ok := envSum(dir, os.Environ(), time.Now().Add(time.Hour))
		if !ok {
			t.Fatal("no go command on PATH")
		}
		if err := os.WriteFile(file, []byte("go 1.99.0\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if after, _ := envSum(dir, os.Environ(), time.Now().Add(time.Hour)); after == before {
			t.Errorf("%s is not part of the go env key", name)
		}
	}
}

func TestAGoBinaryReplacedWithTheSameSizeAndTimeChangesTheKey(t *testing.T) {
	real := goroot(t)
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o750); err != nil {
		t.Fatal(err)
	}
	goBin := filepath.Join(bin, "go")
	data, err := os.ReadFile(filepath.Join(real, "bin", "go"))
	if err != nil {
		t.Fatal(err)
	}
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	install := func() {
		t.Helper()
		if err := os.Remove(goBin); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if err := os.WriteFile(goBin, data, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(goBin, old, old); err != nil {
			t.Fatal(err)
		}
	}
	install()
	dir := t.TempDir()
	environ := append(os.Environ(), "PATH="+bin, "GOROOT="+real)
	later := time.Now().Add(time.Hour)
	before, ok := envSum(dir, environ, later)
	if !ok {
		t.Fatal("no key for a settled go binary")
	}
	install()
	if after, ok := envSum(dir, environ, later); !ok || after == before {
		t.Fatal("a go binary replaced by one of the same size and modification time keeps the key")
	}
	if _, ok := envSum(dir, environ, time.Now().Add(-time.Hour)); ok {
		t.Fatal("a go binary that changed after the settle time has a key")
	}
}

func TestTheShippedGoEnvAndVersionArePartOfTheGoEnvKey(t *testing.T) {
	for _, name := range []string{"go.env", "VERSION"} {
		root, dir := t.TempDir(), t.TempDir()
		environ := append(os.Environ(), "GOROOT="+root)
		later := time.Now().Add(time.Hour)
		before, ok := envSum(dir, environ, later)
		if !ok {
			t.Fatal("no go command on PATH")
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte("GOTOOLCHAIN=go1.99.0\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if after, _ := envSum(dir, environ, later); after == before {
			t.Errorf("GOROOT/%s is not part of the go env key", name)
		}
	}
}
