package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		t.Fatal("symlink: ", err)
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
		if _, ok := walkRoot(environment{}, sub); ok {
			t.Error("walkRoot settled a repository whose core.worktree is set; git must decide")
		}
	})
	t.Run("GIT_DIR set", func(t *testing.T) {
		t.Setenv("GIT_DIR", filepath.Join(top, ".git"))
		if _, ok := walkRoot(environment{}, sub); ok {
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

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", slices.Concat([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "protocol.file.allow=always"}, args)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func mkdirs(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	return dir
}

func appendConfig(t *testing.T, repo, text string) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(repo, ".git", "config"), os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func TestRepoRootAgreesWithGitWhereItDelegates(t *testing.T) {
	agree := func(t *testing.T, dir string, settles bool) {
		t.Helper()
		if _, ok := walkRoot(environment{}, dir); ok != settles {
			t.Errorf("walkRoot settled = %v, want %v", ok, settles)
		}
		if got, want := repoRoot(t.Context(), dir), gitTop(t, dir); got != want {
			t.Errorf("repoRoot = %q, git says %q", got, want)
		}
	}
	fresh := func(t *testing.T) string {
		t.Helper()
		top := t.TempDir()
		initRepo(t, top)
		return top
	}
	t.Run("a submodule", func(t *testing.T) {
		inner := fresh(t)
		gitIn(t, inner, "commit", "-q", "--allow-empty", "-m", "inner")
		top := fresh(t)
		gitIn(t, top, "submodule", "add", "-q", inner, "sm")
		agree(t, filepath.Join(top, "sm"), false)
	})
	t.Run("a bare repository inside a work tree", func(t *testing.T) {
		top := fresh(t)
		bare := mkdirs(t, filepath.Join(top, "mirror.git"))
		gitIn(t, bare, "init", "-q", "--bare")
		agree(t, bare, false)
	})
	t.Run("a config that says bare", func(t *testing.T) {
		top := fresh(t)
		appendConfig(t, top, "[core]\n\tbare = true\n")
		agree(t, mkdirs(t, filepath.Join(top, "sub")), false)
	})
	t.Run("GIT_CEILING_DIRECTORIES", func(t *testing.T) {
		top := fresh(t)
		t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(top))
		agree(t, mkdirs(t, filepath.Join(top, "sub")), false)
	})
	t.Run("GIT_WORK_TREE", func(t *testing.T) {
		top := fresh(t)
		t.Setenv("GIT_WORK_TREE", t.TempDir())
		agree(t, mkdirs(t, filepath.Join(top, "sub")), false)
	})
	t.Run("a repository nested in another", func(t *testing.T) {
		top := fresh(t)
		inner := mkdirs(t, filepath.Join(top, "vendor", "x"))
		gitIn(t, inner, "init", "-q", "-b", "main")
		agree(t, mkdirs(t, filepath.Join(inner, "pkg")), true)
	})
	t.Run("a malformed .git file", func(t *testing.T) {
		top := fresh(t)
		bad := mkdirs(t, filepath.Join(top, "bad"))
		if err := os.WriteFile(filepath.Join(bad, ".git"), []byte("not a gitfile\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		agree(t, mkdirs(t, filepath.Join(bad, "sub")), false)
	})
	t.Run("a .git file whose target is missing", func(t *testing.T) {
		top := fresh(t)
		gone := mkdirs(t, filepath.Join(top, "gone"))
		if err := os.WriteFile(filepath.Join(gone, ".git"), []byte("gitdir: "+filepath.Join(top, "nowhere")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		agree(t, gone, false)
	})
	t.Run("a .git directory without objects and refs", func(t *testing.T) {
		top := fresh(t)
		fake := mkdirs(t, filepath.Join(top, "fake"))
		gitDir := mkdirs(t, filepath.Join(fake, ".git"))
		if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/main\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		agree(t, fake, false)
	})
	for name, text := range map[string]string{
		"core.workTree in another case": "[core]\n\tworkTree = /elsewhere\n",
		"core.WORKTREE":                 "[Core]\n\tWORKTREE = /elsewhere\n",
		"an include":                    "[include]\n\tpath = other\n",
		"an includeIf":                  "[includeIf \"gitdir:/x/\"]\n\tpath = other\n",
	} {
		t.Run(name, func(t *testing.T) {
			top := fresh(t)
			appendConfig(t, top, text)
			agree(t, mkdirs(t, filepath.Join(top, "sub")), false)
		})
	}
	t.Run("a plain repository settles without git", func(t *testing.T) {
		top := fresh(t)
		agree(t, mkdirs(t, filepath.Join(top, "a", "b")), true)
	})
}
