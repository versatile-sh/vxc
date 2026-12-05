package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/app"
)

func goLog(t *testing.T) func() []string {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	real, err = filepath.Abs(real)
	if err != nil {
		t.Fatal(err)
	}
	bin, log := t.TempDir(), filepath.Join(t.TempDir(), "go.log")
	script := "#!/bin/sh\necho \"$*\" >> " + log + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		data, _ := os.ReadFile(log)
		_ = os.Remove(log)
		return slices.DeleteFunc(strings.Split(string(data), "\n"), func(l string) bool { return l == "" })
	}
}

func warmModule(t *testing.T) (dir, cacheDir string, ran func() []string) {
	t.Helper()
	ran = goLog(t)
	dir, cacheDir = memoModule(t)
	app.SetMemoClock(t, func() time.Time { return time.Now().Add(time.Hour) })
	if _, code, out := memoRun(t, dir, cacheDir); code != 0 || len(ran()) == 0 {
		t.Fatalf("cold run: exit %d, want 0 and some go processes\n%s", code, out)
	}
	return dir, cacheDir, ran
}

func TestANoEditRunStartsNoGoProcess(t *testing.T) {
	dir, cacheDir, ran := warmModule(t)
	for range 2 {
		if _, code, out := memoRun(t, dir, cacheDir); code != 0 {
			t.Fatalf("warm run: exit %d\n%s", code, out)
		}
		if got := ran(); len(got) != 0 {
			t.Fatalf("a no-edit run started %d go processes, want none: %q", len(got), got)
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
