package app

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var gitDiscoveryEnv = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_CEILING_DIRECTORIES", "GIT_DISCOVERY_ACROSS_FILESYSTEM", "GIT_NAMESPACE"}

func repoRoot(ctx context.Context, dir string) string {
	if top, ok := walkRoot(dir); ok {
		return top
	}
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel")
	cmd.Dir = dir
	top, err := cmd.Output()
	if err != nil {
		return resolveLinks(dir)
	}
	return resolveLinks(strings.TrimSpace(string(top)))
}

func walkRoot(dir string) (string, bool) {
	for _, k := range gitDiscoveryEnv {
		if _, set := os.LookupEnv(k); set {
			return "", false
		}
	}
	cur := resolveLinks(dir)
	if !filepath.IsAbs(cur) {
		return "", false
	}
	dev, ok := deviceOf(cur)
	if !ok {
		return "", false
	}
	for {
		if filepath.Base(cur) == ".git" {
			return "", false
		}
		if isGitDir(cur) {
			return "", false
		}
		switch settled, found := gitEntry(cur); {
		case found && settled:
			return cur, true
		case found:
			return "", false
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", false
		}
		if pdev, ok := deviceOf(parent); !ok || pdev != dev {
			return "", false
		}
		cur = parent
	}
}

func gitEntry(cur string) (settled, found bool) {
	r, err := os.OpenRoot(cur)
	if err != nil {
		return false, false
	}
	defer r.Close()
	fi, err := r.Lstat(".git")
	if err != nil {
		return false, false
	}
	if !ownedByCaller(fi) {
		return false, true
	}
	if fi.IsDir() {
		return gitDirSettles(filepath.Join(cur, ".git")), true
	}
	if !fi.Mode().IsRegular() || fi.Size() > 4096 {
		return false, true
	}
	b, err := r.ReadFile(".git")
	if err != nil {
		return false, true
	}
	target, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: ")
	if !ok {
		return false, true
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(cur, target)
	}
	return gitDirSettles(target), true
}

func isGitDir(dir string) bool {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer r.Close()
	if _, err := r.Stat("HEAD"); err != nil {
		return false
	}
	for _, n := range []string{"objects", "refs"} {
		if fi, err := r.Stat(n); err != nil || !fi.IsDir() {
			return false
		}
	}
	return true
}

func gitDirSettles(dir string) bool {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer r.Close()
	if _, err := r.Stat("HEAD"); err != nil {
		return false
	}
	common := commonDir(r, dir)
	if !isGitDir(common) {
		return false
	}
	for _, d := range []string{dir, common} {
		dr, err := os.OpenRoot(d)
		if err != nil {
			return false
		}
		cfg, err := dr.ReadFile("config")
		dr.Close()
		if err == nil && !configSettles(string(cfg)) || err != nil && !errors.Is(err, os.ErrNotExist) {
			return false
		}
	}
	return true
}

func commonDir(r *os.Root, dir string) string {
	b, err := r.ReadFile("commondir")
	if err != nil {
		return dir
	}
	c := strings.TrimSpace(string(b))
	if !filepath.IsAbs(c) {
		c = filepath.Join(dir, c)
	}
	return c
}

func configSettles(cfg string) bool {
	for line := range strings.SplitSeq(strings.ToLower(cfg), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[include") {
			return false
		}
		key, val, _ := strings.Cut(line, "=")
		key, val = strings.TrimSpace(key), strings.TrimSpace(val)
		switch {
		case key == "worktree":
			return false
		case key == "bare" && val != "false" && val != "no" && val != "off" && val != "0":
			return false
		}
	}
	return true
}
