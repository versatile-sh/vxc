package golang_test

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/golang"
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
		"vendor/top.go":           "package vendor\n",
		"sub/vendor/w.go":         "package vendor\n",
		"sub/vendor/deep/x.go":    "package deep\n",
		"node_modules/x/f.go":     "package x\n",
		"gomoddir/go.mod/x.go":    "package gomoddir\n",
		".hidden/g.go":            "package g\n",
		"_skip/h.go":              "package h\n",
		"sub/_ignored.go":         "package sub\n",
		"sub/.ignored.go":         "package sub\n",
		"sub/notes.txt":           "not go\n",
		"sub/deeper/nested/go.go": "package nested\n",
	})
	got, err := golang.Files(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a.go", "a_test.go", "gomoddir/go.mod/x.go", "node_modules/x/f.go", "sub/b.go", "sub/deeper/nested/go.go", "sub/vendor/w.go", "vendor/top.go"}
	if r := rel(t, root, got); !slices.Equal(r, want) {
		t.Fatalf("Files = %v, want %v", r, want)
	}
}

func TestFilesResolvesASymlinkedRoot(t *testing.T) {
	root := tree(t, map[string]string{"a.go": "package m\n"})
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	got, err := golang.Files(link)
	if err != nil || len(got) != 1 {
		t.Fatalf("Files(symlink) = %v, %v", got, err)
	}
}

func TestFilesSkipsASymlinkToADirectoryNamedLikeGo(t *testing.T) {
	root := tree(t, map[string]string{"a.go": "package m\n", "real/x.go": "package real\n"})
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "dir.go")); err != nil {
		t.Fatal(err)
	}
	got, err := golang.Files(root)
	if err != nil {
		t.Fatal(err)
	}
	if r := rel(t, root, got); !slices.Equal(r, []string{"a.go", "real/x.go"}) {
		t.Fatalf("Files = %v", r)
	}
}

func TestLocateWalksUpToTheNearestGoMod(t *testing.T) {
	root := tree(t, map[string]string{"go.mod": "module example.com/m\n", "a/b/c.go": "package b\n"})
	got, path, err := golang.Locate(filepath.Join(root, "a", "b"))
	want, _ := filepath.EvalSymlinks(root)
	if err != nil || got != want || path != "example.com/m" {
		t.Fatalf("Locate = %q, %q, %v; want %q", got, path, err, want)
	}
}

func TestLocateRefusesAWorkspaceRootWithoutAModule(t *testing.T) {
	root := tree(t, map[string]string{"go.work": "go 1.22\n\nuse ./a\n", "a/go.mod": "module a\n", "a/a.go": "package a\n"})
	if _, _, err := golang.Locate(root); err == nil || !strings.Contains(err.Error(), "workspace") {
		t.Fatalf("Locate = %v, want a workspace error", err)
	}
}

func TestLocateIgnoresAGoModDirectory(t *testing.T) {
	root := tree(t, map[string]string{"go.mod/x": "", "a.go": "package m\n"})
	if got, path, err := golang.Locate(root); err != nil || path != "" || got == "" {
		t.Fatalf("Locate = %q, %q, %v", got, path, err)
	}
}

func TestBuildTagsComeFromTheFlagOrGOFLAGS(t *testing.T) {
	root := tree(t, map[string]string{"tagged.go": "//go:build integration\n\npackage m\n"})
	file := filepath.Join(root, "tagged.go")
	load := func(b *golang.Build) bool {
		_, ok, err := b.Load(file)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	t.Setenv("GOFLAGS", "")
	if load(golang.NewBuild(nil, os.Environ())) {
		t.Fatal("included without the tag")
	}
	if !load(golang.NewBuild([]string{"integration"}, os.Environ())) {
		t.Fatal("excluded with -tags")
	}
	t.Setenv("GOFLAGS", "-mod=mod -tags=other,integration")
	if !load(golang.NewBuild(nil, os.Environ())) {
		t.Fatal("excluded with GOFLAGS -tags")
	}
	if load(golang.NewBuild([]string{"other"}, os.Environ())) {
		t.Fatal("the -tags flag did not replace GOFLAGS")
	}
}

func TestBuildTagsComeFromGoEnvW(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(envFile, []byte("GOFLAGS=-tags=integration\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", envFile)
	t.Setenv("GOFLAGS", "")
	root := tree(t, map[string]string{"tagged.go": "//go:build integration\n\npackage m\n"})
	if _, ok, err := golang.NewBuild(nil, os.Environ()).Load(filepath.Join(root, "tagged.go")); err != nil || !ok {
		t.Fatalf("Load = %v, %v", ok, err)
	}
}

func TestCgoFilesAreExcludedWhenCgoIsDisabled(t *testing.T) {
	root := tree(t, map[string]string{"c.go": "package m\n\n// int x;\nimport \"C\"\n"})
	for _, tc := range []struct {
		cgo  string
		want bool
	}{{"0", false}, {"1", true}} {
		t.Setenv("CGO_ENABLED", tc.cgo)
		_, ok, err := golang.NewBuild(nil, os.Environ()).Load(filepath.Join(root, "c.go"))
		if err != nil || ok != tc.want {
			t.Errorf("CGO_ENABLED=%s: included=%v, %v; want %v", tc.cgo, ok, err, tc.want)
		}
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
		src, ok, err := golang.Load(filepath.Join(root, name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if ok != want || (ok && len(src) == 0) {
			t.Errorf("%s: included=%v, want %v", name, ok, want)
		}
	}
}

func TestLoadReportsAMissingFile(t *testing.T) {
	if _, _, err := golang.Load(filepath.Join(t.TempDir(), "missing.go")); err == nil {
		t.Fatal("Load of a missing file returned no error")
	}
}

func TestModulePathReadsGoMod(t *testing.T) {
	root := tree(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n"})
	if got, err := golang.ModulePath(root); err != nil || got != "example.com/m" {
		t.Fatalf("ModulePath = %q, %v", got, err)
	}
	if got, err := golang.ModulePath(t.TempDir()); err != nil || got != "" {
		t.Fatalf("ModulePath without go.mod = %q, %v", got, err)
	}
}
