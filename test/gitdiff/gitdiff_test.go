package gitdiff_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/gitdiff"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func put(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func digest(t *testing.T, dir string) (string, error) {
	t.Helper()
	tree, err := gitdiff.Snapshot(t.Context(), dir)
	if err != nil {
		return "", err
	}
	return fmt.Sprint(tree.Files), nil
}

func TestSnapshotFollowsTheContentOfTheWholeWorkTree(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	put(t, dir, "a.txt", "one\n")
	put(t, dir, ".gitignore", "ignored\n")
	if _, err := digest(t, dir); err == nil {
		t.Fatal("a repository with no commit has no snapshot")
	}
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	clean, err := digest(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := digest(t, dir)
	put(t, dir, "ignored", "not part of the tree\n")
	skipped, _ := digest(t, dir)
	if again != clean || skipped != clean {
		t.Fatalf("an unchanged tree and an ignored file keep the snapshot: %s %s %s", clean, again, skipped)
	}
	seen := map[string]string{clean: "clean"}
	step := func(name string, mutate func()) {
		t.Helper()
		mutate()
		fp, err := digest(t, dir)
		if err != nil {
			t.Fatal(err)
		}
		if prev, dup := seen[fp]; dup {
			t.Fatalf("%s must differ from %s", name, prev)
		}
		seen[fp] = name
	}
	step("an edit", func() { put(t, dir, "a.txt", "two\n") })
	step("another edit of the same size", func() { put(t, dir, "a.txt", "tre\n") })
	step("an untracked file", func() { put(t, dir, "b.txt", "x\n") })
	step("a deletion", func() {
		if err := os.Remove(filepath.Join(dir, "a.txt")); err != nil {
			t.Fatal(err)
		}
	})
	put(t, dir, "a.txt", "one\n")
	if err := os.Remove(filepath.Join(dir, "b.txt")); err != nil {
		t.Fatal(err)
	}
	if back, _ := digest(t, dir); back != clean {
		t.Fatalf("reverting every change restores the snapshot: %s want %s", back, clean)
	}
}

func TestSnapshotListsEveryFileSortedByPathWithSlashes(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	put(t, dir, "b.txt", "b\n")
	if err := os.MkdirAll(filepath.Join(dir, "d", "e"), 0o750); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "d/e/f.txt", "f\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	put(t, dir, "a.txt", "a\n")
	tree, err := gitdiff.Snapshot(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range tree.Files {
		got = append(got, f.Path)
	}
	if want := []string{"a.txt", "b.txt", "d/e/f.txt"}; !slices.Equal(got, want) {
		t.Fatalf("files %v, want %v", got, want)
	}
}

func TestSnapshotLeavesTheIndexAsItFoundIt(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	put(t, dir, "a.txt", "one\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "a.txt"), later, later); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := digest(t, dir); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join(dir, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("a snapshot must not refresh the index: a test that reads .git/index would see a new hash on every run")
	}
}

func TestSnapshotSeesAFileRewrittenWithTheSameSizeAndTimestampAsItsIndexEntry(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	stamp := time.Now().Add(-time.Hour)
	file, index := filepath.Join(dir, "a.txt"), filepath.Join(dir, ".git", "index")
	put(t, dir, "a.txt", "one\n")
	if err := os.Chtimes(file, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	if err := os.Chtimes(index, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	clean, err := digest(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, "a.txt", "two\n")
	if err := os.Chtimes(file, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	changed, err := digest(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	if clean == changed {
		t.Fatal("a rewrite that keeps the size and the timestamp is racy for git: the copy of the index must keep its timestamp so git compares the content")
	}
}
