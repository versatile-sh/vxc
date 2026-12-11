package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitTop(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return resolveLinks(dir)
	}
	return resolveLinks(strings.TrimSpace(string(out)))
}

func initRepo(t *testing.T, dir string, args ...string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"init", "-q", "-b", "main"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
}

func TestRepoRootMatchesGitWithoutRunningIt(t *testing.T) {
	top := t.TempDir()
	initRepo(t, top)
	deep := filepath.Join(top, "a", "b", "c")
	if err := os.MkdirAll(deep, 0o750); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(deep, link); err != nil {
		t.Skip("symlinks unavailable")
	}
	shim := t.TempDir()
	if err := os.WriteFile(filepath.Join(shim, "git"), []byte("#!/bin/sh\nexit 97\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{"top": top, "nested": deep, "symlinked": link}
	want := map[string]string{}
	for name, dir := range cases {
		want[name] = gitTop(t, dir)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	for name, dir := range cases {
		if got := repoRoot(t.Context(), dir); got != want[name] {
			t.Errorf("%s: repoRoot = %q, git says %q", name, got, want[name])
		}
	}
}

func TestRepoRootOfALinkedWorktreeIsTheWorktree(t *testing.T) {
	main := t.TempDir()
	initRepo(t, main)
	for _, args := range [][]string{{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "base"}, {"worktree", "add", "-q", "--detach", filepath.Join(main, "wt")}} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = main
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	dir := filepath.Join(main, "wt")
	if got, want := repoRoot(t.Context(), dir), gitTop(t, dir); got != want {
		t.Errorf("repoRoot = %q, git says %q", got, want)
	}
}

func TestRepoRootLeavesWhatItCannotSettleToGit(t *testing.T) {
	top := t.TempDir()
	initRepo(t, top)
	sub := filepath.Join(top, "sub")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Run("a work tree configured away from the repository", func(t *testing.T) {
		elsewhere := t.TempDir()
		cfg := filepath.Join(top, ".git", "config")
		old, err := os.ReadFile(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cfg, append(old, []byte("[core]\n\tworktree = "+elsewhere+"\n")...), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.WriteFile(cfg, old, 0o600) })
		if _, ok := walkRoot(sub); ok {
			t.Error("walkRoot settled a repository whose core.worktree is set; git must decide")
		}
	})
	t.Run("GIT_DIR set", func(t *testing.T) {
		t.Setenv("GIT_DIR", filepath.Join(top, ".git"))
		if _, ok := walkRoot(sub); ok {
			t.Error("walkRoot settled with GIT_DIR set; git must decide")
		}
	})
	t.Run("not a repository", func(t *testing.T) {
		dir := t.TempDir()
		if got, want := repoRoot(t.Context(), dir), gitTop(t, dir); got != want {
			t.Errorf("repoRoot = %q, git says %q", got, want)
		}
	})
	t.Run("inside the git directory", func(t *testing.T) {
		dir := filepath.Join(top, ".git", "refs")
		if got, want := repoRoot(t.Context(), dir), gitTop(t, dir); got != want {
			t.Errorf("repoRoot = %q, git says %q", got, want)
		}
	})
}
