package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fakeGo(t *testing.T, root string) (bin, count string) {
	t.Helper()
	bin, count = t.TempDir(), filepath.Join(t.TempDir(), "count")
	script := "#!/bin/sh\necho x >> " + count + "\necho '{\"GOROOT\":\"" + root + "\",\"GOOS\":\"linux\",\"GOARCH\":\"amd64\",\"GOVERSION\":\"go1.99\",\"GOFLAGS\":\"" + os.Getenv("GOFLAGS") + "\"}'\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GOENV", filepath.Join(t.TempDir(), "env"))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOTOOLCHAIN", "local")
	return bin, count
}

func runs(t *testing.T, count string) int {
	t.Helper()
	b, _ := os.ReadFile(count)
	return strings.Count(string(b), "x")
}

func TestGoEnvIsAskedOnceWhileNothingItReadsChanges(t *testing.T) {
	_, count := fakeGo(t, t.TempDir())
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		_, env, err := goEnv(context.Background(), dir)
		if err != nil || env["GOVERSION"] != "go1.99" {
			t.Fatalf("env %v err %v", env, err)
		}
	}
	if n := runs(t, count); n != 1 {
		t.Fatalf("go env ran %d times for three loads of an unchanged setup, want 1", n)
	}
}

func TestGoEnvIsAskedAgainWhenAnythingItReadsChanges(t *testing.T) {
	bin, count := fakeGo(t, t.TempDir())
	dir := t.TempDir()
	gomod := filepath.Join(dir, "go.mod")
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(gomod, "module m\n\ngo 1.22\n")
	load := func() {
		t.Helper()
		if _, _, err := goEnv(context.Background(), dir); err != nil {
			t.Fatal(err)
		}
	}
	load()
	want := 1
	step := func(name string, change func()) {
		t.Helper()
		change()
		load()
		want++
		if n := runs(t, count); n != want {
			t.Errorf("%s: go env ran %d times in total, want %d", name, n, want)
		}
	}
	step("go.mod content", func() { write(gomod, "module m\n\ngo 1.23\ntoolchain go1.99\n") })
	step("go.work appears", func() { write(filepath.Join(dir, "go.work"), "go 1.23\n") })
	step("GOFLAGS", func() { t.Setenv("GOFLAGS", "-mod=mod") })
	step("GOTOOLCHAIN", func() { t.Setenv("GOTOOLCHAIN", "auto") })
	step("GOENV file", func() { write(os.Getenv("GOENV"), "GOFLAGS=-tags=x\n") })
	step("HOME", func() { t.Setenv("HOME", t.TempDir()) })
	step("go binary", func() {
		write(filepath.Join(bin, "go"), "#!/bin/sh\necho x >> "+count+"\necho '{\"GOROOT\":\"/other\",\"GOOS\":\"linux\",\"GOARCH\":\"amd64\",\"GOVERSION\":\"go1.100\"}'\n# a different toolchain\n")
		if err := os.Chmod(filepath.Join(bin, "go"), 0o700); err != nil {
			t.Fatal(err)
		}
		later := time.Now().Add(time.Hour)
		_ = os.Chtimes(filepath.Join(bin, "go"), later, later)
	})
}

func TestGoEnvCacheCanBeSwitchedOff(t *testing.T) {
	_, count := fakeGo(t, t.TempDir())
	t.Setenv("VXTEST_GOENV_CACHE", "off")
	dir := t.TempDir()
	for range 2 {
		if _, _, err := goEnv(context.Background(), dir); err != nil {
			t.Fatal(err)
		}
	}
	if n := runs(t, count); n != 2 {
		t.Fatalf("with the cache off go env ran %d times, want 2", n)
	}
}
