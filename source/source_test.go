package source_test

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/versatile-sh/go-versatile-lint/source"
)

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func rel(t *testing.T, root string, paths []string) []string {
	t.Helper()
	out := make([]string, len(paths))
	for i, p := range paths {
		r, err := filepath.Rel(root, p)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = filepath.ToSlash(r)
	}
	return out
}

func TestFilesSeesWhatGoListSees(t *testing.T) {
	root := tree(t, map[string]string{
		"go.mod":                  "module m\n",
		"a.go":                    "package m\n",
		"a_test.go":               "package m\n",
		"sub/b.go":                "package sub\n",
		"nested/go.mod":           "module n\n",
		"nested/c.go":             "package n\n",
		"testdata/d.go":           "package d\n",
		"vendor/v/e.go":           "package v\n",
		"node_modules/x/f.go":     "package x\n",
		".hidden/g.go":            "package g\n",
		"_skip/h.go":              "package h\n",
		"sub/_ignored.go":         "package sub\n",
		"sub/.ignored.go":         "package sub\n",
		"sub/notes.txt":           "not go\n",
		"sub/deeper/nested/go.go": "package nested\n",
	})
	got, err := source.Files(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a.go", "a_test.go", "sub/b.go", "sub/deeper/nested/go.go"}
	if r := rel(t, root, got); !slices.Equal(r, want) {
		t.Fatalf("Files = %v, want %v", r, want)
	}
}

func TestLoadHonoursBuildConstraints(t *testing.T) {
	root := tree(t, map[string]string{
		"kept.go":         "package m\n",
		"ignored.go":      "//go:build ignore\n\npackage m\n",
		"other_plan9.go":  "package m\n",
		"windows_only.go": "//go:build windows\n\npackage m\n",
	})
	cases := map[string]bool{"kept.go": true, "ignored.go": false, "other_plan9.go": false, "windows_only.go": runtime.GOOS == "windows"}
	for name, want := range cases {
		src, ok, err := source.Load(filepath.Join(root, name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if ok != want || (ok && len(src) == 0) {
			t.Errorf("%s: included=%v, want %v", name, ok, want)
		}
	}
}

func TestLoadReportsAMissingFile(t *testing.T) {
	if _, _, err := source.Load(filepath.Join(t.TempDir(), "missing.go")); err == nil {
		t.Fatal("Load of a missing file returned no error")
	}
}

func TestModulePathReadsGoMod(t *testing.T) {
	root := tree(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n"})
	if got, err := source.ModulePath(root); err != nil || got != "example.com/m" {
		t.Fatalf("ModulePath = %q, %v", got, err)
	}
	if got, err := source.ModulePath(t.TempDir()); err != nil || got != "" {
		t.Fatalf("ModulePath without go.mod = %q, %v", got, err)
	}
}
