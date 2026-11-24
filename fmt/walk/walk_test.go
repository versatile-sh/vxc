package walk_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/fmt/walk"
)

func tree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"a.go", "b/c.go", "b/d_test.go", "vendor/x.go", "testdata/y.go", ".hidden/z.go", "e.txt"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("package p\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestEachEmitsTheFilesFilesListsInTheSameOrder(t *testing.T) {
	root := tree(t)
	want, err := walk.Files([]string{root, filepath.Join(root, "a.go")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []walk.File
	if err := walk.Each([]string{root, filepath.Join(root, "a.go")}, nil, func(f walk.File) { got = append(got, f) }); err != nil {
		t.Fatal(err)
	}
	if len(want) != 4 || !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !want[3].Explicit || want[0].Explicit {
		t.Fatalf("only the file named on the command line is explicit: %v", want)
	}
}

func TestACheckedPathThatDoesNotExistIsAnErrorBeforeAnyFileIsListed(t *testing.T) {
	root := tree(t)
	missing := filepath.Join(root, "missing")
	if err := walk.Check([]string{root, missing}); err == nil {
		t.Fatal("Check accepted a missing path")
	}
	if files, err := walk.Files([]string{root, missing}, nil); err == nil || files != nil {
		t.Fatalf("Files returned %v, %v for a missing path", files, err)
	}
}
