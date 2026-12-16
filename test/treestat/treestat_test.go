//go:build linux

package treestat_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/treestat"
)

func tree(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"a.txt": "one", "sub/b.txt": "two", "sub/deep/c.txt": "three", ".git/HEAD": "ref", ".git/objects/aa/bb": "blob", "cache/x": "x"} {
		put(t, filepath.Join(dir, name), body)
	}
	if err := os.Symlink("b.txt", filepath.Join(dir, "sub", "link")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o750), os.WriteFile(path, []byte(body), 0o600)); err != nil {
		t.Fatal(err)
	}
}

func state(t *testing.T, dir string) string {
	t.Helper()
	s, err := treestat.Take(dir, 100, filepath.Join(dir, "cache"))
	if err != nil {
		t.Fatal(err)
	}
	return s.Digest
}

func TestEveryChangeOfAFileChangesTheDigest(t *testing.T) {
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for name, change := range map[string]func(dir string) error{
		"content of the same size with the old time": func(dir string) error {
			p := filepath.Join(dir, "a.txt")
			info, err := os.Stat(p)
			return errors.Join(err, os.WriteFile(p, []byte("two"), 0o600), os.Chtimes(p, info.ModTime(), info.ModTime()))
		},
		"a deep file":     func(dir string) error { return os.WriteFile(filepath.Join(dir, "sub/deep/c.txt"), []byte("3"), 0o600) },
		"a new file":      func(dir string) error { return os.WriteFile(filepath.Join(dir, "sub/new"), nil, 0o600) },
		"a new empty dir": func(dir string) error { return os.Mkdir(filepath.Join(dir, "empty"), 0o750) },
		"a removed file":  func(dir string) error { return os.Remove(filepath.Join(dir, "a.txt")) },
		"permissions":     func(dir string) error { return os.Chmod(filepath.Join(dir, "a.txt"), 0o700) },
		"dir permissions": func(dir string) error { return os.Chmod(filepath.Join(dir, "sub"), 0o700) },
		"only the time":   func(dir string) error { return os.Chtimes(filepath.Join(dir, "a.txt"), old, old) },
		"a renamed file":  func(dir string) error { return os.Rename(filepath.Join(dir, "a.txt"), filepath.Join(dir, "z.txt")) },
		"the target a link": func(dir string) error {
			return errors.Join(os.Remove(filepath.Join(dir, "sub/link")), os.Symlink("deep", filepath.Join(dir, "sub/link")))
		},
		"the git head": func(dir string) error { return os.WriteFile(filepath.Join(dir, ".git/HEAD"), []byte("new"), 0o600) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := tree(t)
			before := state(t, dir)
			if state(t, dir) != before {
				t.Fatal("an untouched tree has two digests")
			}
			if err := change(dir); err != nil {
				t.Fatal(err)
			}
			if state(t, dir) == before {
				t.Fatal("the change left the digest as it was")
			}
		})
	}
}

func TestScratchFilesGitObjectsAndSkippedDirectoriesLeaveTheDigest(t *testing.T) {
	dir := tree(t)
	before := state(t, dir)
	put(t, filepath.Join(dir, "sub/scratch"), "x")
	if err := os.Remove(filepath.Join(dir, "sub/scratch")); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "cache/y"), "y")
	put(t, filepath.Join(dir, ".git/objects/cc/dd"), "blob")
	if state(t, dir) != before {
		t.Fatal("the digest moved")
	}
}

func TestATreeThatCannotBeToldIsRefused(t *testing.T) {
	for name, spoil := range map[string]func(dir string) error{
		"a link that leaves it":       func(dir string) error { return os.Symlink(os.TempDir(), filepath.Join(dir, "out")) },
		"a link to the store of git":  func(dir string) error { return os.Symlink(".git/objects/aa/bb", filepath.Join(dir, "blob")) },
		"a link to a skipped dir":     func(dir string) error { return os.Symlink("cache/x", filepath.Join(dir, "x")) },
		"a dangling link that leaves": func(dir string) error { return os.Symlink("/nonexistent/file", filepath.Join(dir, "gone")) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := tree(t)
			if err := spoil(dir); err != nil {
				t.Fatal(err)
			}
			if _, err := treestat.Take(dir, 100, filepath.Join(dir, "cache")); !errors.Is(err, treestat.ErrUnknown) {
				t.Fatalf("err %v", err)
			}
		})
	}
	if _, err := treestat.Take(tree(t), 3); !errors.Is(err, treestat.ErrUnknown) {
		t.Fatalf("more files than the limit: err %v", err)
	}
}
