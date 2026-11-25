package golang

import (
	"go/build"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func referenceFiles(root string) ([]string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	var out []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if parent := filepath.Dir(p); p != root && skipDir(p, d.Name(), parent != root && filepath.Base(parent) == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".go") && !ignoredName(d.Name()) && !linksToDir(p, d) {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

func TestFilesEqualsTheSerialWalk(t *testing.T) {
	r := rand.New(rand.NewPCG(8, 9))
	names := []string{"a", "b", "ab", "x.go", "y_test.go", "_z.go", ".h.go", "testdata", "vendor", "_u", ".v", "m", "go.mod", "n.txt", "dir.go"}
	for round := range 40 {
		root := t.TempDir()
		var grow func(dir string, depth int)
		grow = func(dir string, depth int) {
			for range 1 + r.IntN(6) {
				name := names[r.IntN(len(names))]
				p := filepath.Join(dir, name)
				switch {
				case name == "go.mod" || strings.Contains(name, "."):
					_ = os.WriteFile(p, []byte("module m\n"), 0o600)
				case depth < 4:
					if os.Mkdir(p, 0o750) == nil {
						grow(p, depth+1)
					}
				}
			}
			if r.IntN(4) == 0 {
				_ = os.Symlink(dir, filepath.Join(dir, "link.go"))
			}
		}
		grow(root, 0)
		got, gerr := Files(root)
		want, werr := referenceFiles(root)
		if !slices.Equal(got, want) || (gerr == nil) != (werr == nil) {
			t.Fatalf("round %d: Files = %v, %v; serial walk = %v, %v", round, got, gerr, want, werr)
		}
	}
}

func TestFilesEqualsTheSerialWalkOnRealTrees(t *testing.T) {
	for _, root := range []string{filepath.Join(build.Default.GOROOT, "src"), "../.."} {
		got, gerr := Files(root)
		want, werr := referenceFiles(root)
		if gerr != nil || werr != nil || len(got) == 0 || !slices.Equal(got, want) {
			t.Fatalf("%s: %d files, %v; serial walk %d files, %v", root, len(got), gerr, len(want), werr)
		}
	}
}

func TestFilesReportsTheFirstUnreadableDirectory(t *testing.T) {
	if os.Geteuid() == 0 && os.Getenv("VXC_SKIP_ROOT_TESTS") != "" {
		t.Skip("root reads everything")
	}
	root := t.TempDir()
	for _, d := range []string{"a", "b"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(root, "a"), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "a"), 0o750) })
	_, got := Files(root)
	_, want := referenceFiles(root)
	if got == nil || want == nil || got.Error() != want.Error() {
		t.Fatalf("Files error %v, serial walk error %v", got, want)
	}
}

func BenchmarkFiles(b *testing.B) {
	root := filepath.Join(build.Default.GOROOT, "src")
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Files(root); err != nil {
			b.Fatal(err)
		}
	}
}

func TestWalkFilesStopsWhenEmitReturnsFalse(t *testing.T) {
	root := filepath.Join(build.Default.GOROOT, "src")
	all, err := Files(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	err = WalkFiles(root, func(p string) bool {
		got = append(got, p)
		return len(got) < 25
	})
	if err != nil || !slices.Equal(got, all[:25]) {
		t.Fatalf("WalkFiles stopped with %d files, %v; want the first 25 of Files", len(got), err)
	}
}
