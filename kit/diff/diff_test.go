package diff_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/diff"
)

const patch = `diff --git a/a.go b/a.go
index 1111111..2222222 100644
--- a/a.go
+++ b/a.go
@@ -1,4 +1,5 @@
 package a
-var x = 1
+var x = 2
+var y = 3
 func f() {}
@@ -10,3 +11,3 @@ func g() {
 	a()
-	b()
+	c()
 }
diff --git a/sub/gone.go b/sub/gone.go
deleted file mode 100644
--- a/sub/gone.go
+++ /dev/null
@@ -1,2 +0,0 @@
-package sub
-var z = 1
diff --git a/sub/trim.go b/sub/trim.go
--- a/sub/trim.go
+++ b/sub/trim.go
@@ -1,3 +1,2 @@
 package sub
-var w = 1
 var v = 2
`

func TestParseRecordsAddedLinesOnTheNewSide(t *testing.T) {
	c, err := diff.Parse(strings.NewReader(patch))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		file string
		line int
		want bool
	}{
		{"a.go", 1, false},
		{"a.go", 2, true},
		{"a.go", 3, true},
		{"a.go", 4, false},
		{"a.go", 12, true},
		{"a.go", 11, false},
		{"sub/trim.go", 2, false},
		{"sub/gone.go", 1, false},
		{"other.go", 1, false},
	}
	for _, tc := range cases {
		if got := c.Has(tc.file, tc.line); got != tc.want {
			t.Errorf("Has(%s, %d) = %v, want %v", tc.file, tc.line, got, tc.want)
		}
	}
	if !c.Whole().Has("a.go", 1) || c.Whole().Has("other.go", 1) {
		t.Error("Whole must mark every touched file new and no other")
	}
	if dirs := c.Dirs(); !dirs["."] || !dirs["sub"] || len(dirs) != 2 {
		t.Errorf("Dirs = %v, want . and sub", dirs)
	}
}

func TestParseRejectsAMalformedHunk(t *testing.T) {
	if _, err := diff.Parse(strings.NewReader("+++ b/a.go\n@@ -1 x @@\n")); err == nil {
		t.Fatal("want an error for a malformed hunk header")
	}
}

func TestGitFollowsGolangciSemantics(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "main")
	write("a.go", "package a\nvar x = 1\n")
	run("add", ".")
	run("commit", "-q", "-m", "one")
	write("a.go", "package a\nvar x = 1\nvar y = 2\n")
	run("commit", "-qam", "two")
	ctx := context.Background()

	c, err := diff.Git(ctx, dir, diff.Request{})
	if err != nil {
		t.Fatal(err)
	}
	if !c.Has("a.go", 3) || c.Has("a.go", 2) {
		t.Errorf("a clean tree must fall back to the last commit, got %v", c)
	}

	write("a.go", "package a\nvar x = 9\nvar y = 2\n")
	write("new.go", "package a\n")
	c, err = diff.Git(ctx, dir, diff.Request{})
	if err != nil {
		t.Fatal(err)
	}
	if !c.Has("a.go", 2) || c.Has("a.go", 3) || !c.Has("new.go", 1) {
		t.Errorf("unstaged and untracked changes only, got %v", c)
	}

	c, err = diff.Git(ctx, dir, diff.Request{Rev: "HEAD~"})
	if err != nil {
		t.Fatal(err)
	}
	if !c.Has("a.go", 2) || !c.Has("a.go", 3) || !c.Has("new.go", 1) {
		t.Errorf("from a revision to the work tree with untracked files, got %v", c)
	}

	run("checkout", "-q", "-b", "topic")
	c, err = diff.Git(ctx, dir, diff.Request{MergeBase: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if !c.Has("a.go", 2) || c.Has("a.go", 3) {
		t.Errorf("from the merge base, got %v", c)
	}

	if _, err := diff.Git(ctx, t.TempDir(), diff.Request{}); !errors.Is(err, diff.ErrNoRepo) {
		t.Errorf("outside a repository: got %v, want ErrNoRepo", err)
	}
}
