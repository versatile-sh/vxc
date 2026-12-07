package app_test

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/app"
)

const goLogSource = `package main

import (
	"os"
	"strings"
)

func init() {
	if p := os.Getenv("VXC_TEST_GO_LOG"); p != "" {
		if f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			_, _ = f.WriteString(strings.Join(os.Args[1:], " ") + "\n")
			_ = f.Close()
		}
	}
}
`

var logging struct {
	once sync.Once
	root string
	err  error
}

func loggingGoroot() (string, error) {
	logging.once.Do(func() {
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			logging.err = err
			return
		}
		real := strings.TrimSpace(string(out))
		root := filepath.Join(os.Getenv("XDG_CACHE_HOME"), "logging-goroot")
		err = filepath.WalkDir(real, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(real, p)
			if err != nil || rel == filepath.Join("bin", "go") {
				return err
			}
			to := filepath.Join(root, rel)
			switch {
			case d.IsDir():
				return os.MkdirAll(to, 0o750)
			case d.Type()&fs.ModeSymlink != 0:
				target, err := os.Readlink(p)
				if err != nil {
					return err
				}
				return os.Symlink(target, to)
			}
			return os.Link(p, to)
		})
		if err == nil {
			err = os.WriteFile(filepath.Join(root, "src", "cmd", "go", "zz_testlog.go"), []byte(goLogSource), 0o600)
		}
		if err == nil {
			build := exec.Command(filepath.Join(real, "bin", "go"), "build", "-trimpath", "-o", filepath.Join(root, "bin", "go"), ".")
			build.Dir = filepath.Join(root, "src", "cmd", "go")
			build.Env = append(os.Environ(), "GOROOT="+root, "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local")
			if out, berr := build.CombinedOutput(); berr != nil {
				err = fmt.Errorf("build a logging go command: %w\n%s", berr, out)
			}
		}
		time.Sleep(3 * time.Second)
		logging.root, logging.err = root, err
	})
	return logging.root, logging.err
}

func goLog(t *testing.T) func() []string {
	t.Helper()
	root, err := loggingGoroot()
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "go.log")
	t.Setenv("VXC_TEST_GO_LOG", log)
	t.Setenv("GOROOT", root)
	t.Setenv("PATH", filepath.Join(root, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		data, _ := os.ReadFile(log)
		_ = os.Remove(log)
		return slices.DeleteFunc(strings.Split(string(data), "\n"), func(l string) bool { return l == "" })
	}
}

func warmModule(t *testing.T, flags ...string) (dir, cacheDir string, ran func() []string) {
	t.Helper()
	ran = goLog(t)
	dir, cacheDir = memoModule(t)
	app.SetMemoClock(t, func() time.Time { return time.Now().Add(time.Hour) })
	for range 2 {
		if _, code, out := memoRun(t, dir, cacheDir, flags...); code != 0 || len(ran()) == 0 {
			t.Fatalf("cold run: exit %d, want 0 and some go processes\n%s", code, out)
		}
	}
	return dir, cacheDir, ran
}

func TestANoEditRunStartsNoGoProcess(t *testing.T) {
	for _, loader := range []string{"kit", "go-list"} {
		t.Run(loader, func(t *testing.T) {
			dir, cacheDir, ran := warmModule(t, "-loader", loader)
			for range 2 {
				if _, code, out := memoRun(t, dir, cacheDir, "-loader", loader); code != 0 {
					t.Fatalf("warm run: exit %d\n%s", code, out)
				}
				if got := ran(); len(got) != 0 {
					t.Fatalf("a no-edit run started %d go processes, want none: %q", len(got), got)
				}
			}
		})
	}
}

func TestAGoWrapperOnPathRunsEveryGoCommand(t *testing.T) {
	dir, cacheDir, ran := warmModule(t)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\nexec "+real+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for range 2 {
		memoRun(t, dir, cacheDir)
		if got := ran(); !slices.ContainsFunc(got, func(l string) bool { return strings.HasPrefix(l, "list ") }) {
			t.Fatalf("with a go wrapper on PATH the run did not list the packages: %q", got)
		}
	}
}

func TestEachInputOfTheListingListsAgain(t *testing.T) {
	edits := []struct {
		name string
		edit func(t *testing.T, dir string)
	}{
		{"a new file", func(t *testing.T, dir string) {
			t.Helper()
			write(t, dir, map[string]string{"a/c.go": "package a\n\n// C is three.\nfunc C() int { return 3 }\n"})
		}},
		{"a renamed package", func(t *testing.T, dir string) {
			t.Helper()
			write(t, dir, map[string]string{"a/a.go": "package z\n\n// A is one.\nfunc A() int { return 1 }\n", "a/b.go": "package z\n\n// B is two.\nfunc B() int { return 2 }\n"})
		}},
		{"a changed build tag", func(t *testing.T, dir string) {
			t.Helper()
			write(t, dir, map[string]string{"a/b.go": "//go:build ignore\n\npackage a\n\n// B is two.\nfunc B() int { return 2 }\n"})
		}},
		{"an edited go.mod", func(t *testing.T, dir string) {
			t.Helper()
			write(t, dir, map[string]string{"go.mod": "module fx\n\ngo 1.23\n"})
		}},
		{"a changed GOFLAGS", func(t *testing.T, _ string) {
			t.Helper()
			t.Setenv("GOFLAGS", "-tags=x")
		}},
	}
	for _, e := range edits {
		t.Run(e.name, func(t *testing.T) {
			dir, cacheDir, ran := warmModule(t)
			e.edit(t, dir)
			memoRun(t, dir, cacheDir)
			if got := ran(); !slices.ContainsFunc(got, func(l string) bool { return strings.HasPrefix(l, "list ") }) {
				t.Fatalf("after %s the run did not list the packages again: %q", e.name, got)
			}
		})
	}
}
