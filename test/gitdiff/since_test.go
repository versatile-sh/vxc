package gitdiff_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/gitdiff"
)

func TestSinceComparesWithTheCommitOfEveryKindOfRevision(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	put(t, dir, "a.txt", "one\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	gitIn(t, dir, "tag", "-a", "v1", "-m", "v1")
	gitIn(t, dir, "checkout", "-q", "-b", "side")
	put(t, dir, "b.txt", "two\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "side")
	gitIn(t, dir, "checkout", "-q", "main")
	put(t, dir, "c.txt", "three\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "main")
	gitIn(t, dir, "checkout", "-q", "side")
	put(t, dir, "d.txt", "four\n")
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		rev   string
		merge bool
		want  int
		at    string
	}{{"HEAD", false, 1, "side"}, {"v1", false, 2, "v1^{commit}"}, {"HEAD~1", false, 2, "side~1"}, {"main", false, 3, "main"}, {"main", true, 2, "side~1"}, {"^HEAD", false, 1, "^side"}} {
		d, err := gitdiff.Since(t.Context(), sub, tc.rev, tc.merge)
		if err != nil {
			t.Fatalf("%s: %v", tc.rev, err)
		}
		want, err := exec.CommandContext(t.Context(), "git", "-C", dir, "rev-parse", tc.at).Output()
		if err != nil || d.Rev != strings.TrimSpace(string(want)) {
			t.Errorf("%s merge %v: compared with %s, want %s: %v", tc.rev, tc.merge, d.Rev, want, err)
		}
		if got, _ := filepath.EvalSymlinks(d.Root); got != root || len(d.Changes) != tc.want {
			t.Errorf("%s merge %v: root %s, %d changes %v, want %s and %d", tc.rev, tc.merge, d.Root, len(d.Changes), d.Changes, root, tc.want)
		}
	}
	for _, rev := range []string{"none", "-q", ""} {
		if d, err := gitdiff.Since(t.Context(), dir, rev, false); err == nil {
			t.Errorf("%q: got %v, want an error", rev, d)
		}
	}
	if _, err := gitdiff.Since(t.Context(), t.TempDir(), "HEAD", false); err == nil {
		t.Error("a directory outside a repository has no diff")
	}
}
