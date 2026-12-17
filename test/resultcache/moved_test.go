package resultcache_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func TestMovedSeesEveryChangeOfAHashedSource(t *testing.T) {
	put := func(t *testing.T, path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, tc := range map[string]struct {
		change func(t *testing.T, dir string)
		want   bool
	}{
		"nothing":            {func(t *testing.T, _ string) { t.Helper() }, false},
		"a file of the test": {func(t *testing.T, dir string) { t.Helper(); put(t, filepath.Join(dir, "out.txt"), "x") }, false},
		"other content":      {func(t *testing.T, dir string) { t.Helper(); put(t, filepath.Join(dir, "p.go"), "package q\n") }, true},
		"there and back": {func(t *testing.T, dir string) {
			t.Helper()
			put(t, filepath.Join(dir, "p.go"), "package q\n")
			time.Sleep(30 * time.Millisecond)
			put(t, filepath.Join(dir, "p.go"), "package p\n")
		}, true},
		"a new source":     {func(t *testing.T, dir string) { t.Helper(); put(t, filepath.Join(dir, "n.go"), "package p\n") }, true},
		"a source gone":    {func(t *testing.T, dir string) { t.Helper(); _ = os.Remove(filepath.Join(dir, "p.go")) }, true},
		"an embedded file": {func(t *testing.T, dir string) { t.Helper(); put(t, filepath.Join(dir, "e.txt"), "other") }, true},
		"go.mod": {func(t *testing.T, dir string) {
			t.Helper()
			put(t, filepath.Join(dir, "go.mod"), "module m\n\ngo 1.26\n")
		}, true},
		"go.work": {func(t *testing.T, dir string) { t.Helper(); put(t, filepath.Join(dir, "go.work"), "go 1.26\n") }, true},
	} {
		for _, young := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				for f, text := range map[string]string{"p.go": "package p\n", "e.txt": "text", "go.mod": "module m\n", "go.work": "go 1.25\n"} {
					put(t, filepath.Join(dir, f), text)
				}
				if !young || name == "nothing" || name == "a file of the test" {
					time.Sleep(30 * time.Millisecond)
				}
				p := &load.Package{ImportPath: "m", Name: "p", Dir: dir, GoFiles: []string{"p.go"}, EmbedFiles: []string{"e.txt"}, Module: &load.Module{Path: "m", Dir: dir}}
				main := &load.Package{ImportPath: "m.test", GoFiles: []string{"_testmain.go"}, Imported: []*load.Package{p}}
				hashes := resultcache.NewFileHashes(time.Now)
				hashes.Note(filepath.Join(dir, "go.work"))
				src := resultcache.Sources{Files: hashes, GoMod: true}
				if len(src.Keys([]*load.Package{main})) != 1 {
					t.Fatal("no key")
				}
				tc.change(t, dir)
				if got := hashes.Moved([]*load.Package{p}); (len(got) == 1) != tc.want {
					t.Errorf("moved %d, want %t", len(got), tc.want)
				}
			})
		}
	}
}

func TestPackagesOfOneDirectoryKeepTheirOwnMarks(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "p.go")
	if err := os.WriteFile(file, []byte("package p\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	one := &load.Package{ImportPath: "m/p", Name: "p", Dir: dir, GoFiles: []string{"p.go"}}
	two := &load.Package{ImportPath: "m/p [m/p.test]", Name: "p", Dir: dir, GoFiles: []string{"p.go"}}
	main := func(p *load.Package) []*load.Package {
		return []*load.Package{{ImportPath: "m/p.test", GoFiles: []string{"_testmain.go"}, Imported: []*load.Package{p}}}
	}
	hashes := resultcache.NewFileHashes(time.Now)
	(&resultcache.Sources{Files: hashes}).Keys(main(one))
	time.Sleep(30 * time.Millisecond)
	if err := os.WriteFile(file, []byte("package p // new\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	(&resultcache.Sources{Files: hashes}).Keys(main(two))
	for _, order := range [][]*load.Package{{one, two}, {two, one}} {
		if got := hashes.Moved(order); len(got) != 1 || got[0] != one {
			t.Errorf("got %v", got)
		}
	}
}

func TestAFolderWrittenToAndLeftWithTheSameSourcesHasNotMoved(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(t *testing.T, dir string)
		want   bool
	}{
		"a temporary file made and removed": {func(t *testing.T, dir string) {
			t.Helper()
			tmp := filepath.Join(dir, "tmp.txt")
			if err := os.WriteFile(tmp, []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(tmp); err != nil {
				t.Fatal(err)
			}
		}, false},
		"a file that is no source": {func(t *testing.T, dir string) {
			t.Helper()
			if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, false},
		"a new source": {func(t *testing.T, dir string) {
			t.Helper()
			if err := os.WriteFile(filepath.Join(dir, "n.go"), []byte("package p\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, true},
		"a source gone": {func(t *testing.T, dir string) {
			t.Helper()
			if err := os.Remove(filepath.Join(dir, "p.go")); err != nil {
				t.Fatal(err)
			}
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte("package p\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			time.Sleep(30 * time.Millisecond)
			p := &load.Package{ImportPath: "m", Name: "p", Dir: dir, GoFiles: []string{"p.go"}, Module: &load.Module{Path: "m", Dir: dir}}
			main := &load.Package{ImportPath: "m.test", GoFiles: []string{"_testmain.go"}, Imported: []*load.Package{p}}
			hashes := resultcache.NewFileHashes(time.Now)
			if len((&resultcache.Sources{Files: hashes}).Keys([]*load.Package{main})) != 1 {
				t.Fatal("no key")
			}
			time.Sleep(30 * time.Millisecond)
			tc.change(t, dir)
			if own, _ := hashes.FoldersMoved([]*load.Package{p}); own != tc.want {
				t.Errorf("own folder moved %t, want %t", own, tc.want)
			}
		})
	}
}
