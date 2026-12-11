package app

import (
	"context"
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
		switch settled, found := gitEntry(filepath.Join(cur, ".git")); {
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

func gitEntry(path string) (settled, found bool) {
	fi, err := os.Lstat(path)
	if err != nil {
		return false, false
	}
	if fi.IsDir() {
		if _, err := os.Stat(filepath.Join(path, "HEAD")); err != nil {
			return false, true
		}
		cfg, err := os.ReadFile(filepath.Clean(filepath.Join(path, "config")))
		return err == nil && !strings.Contains(string(cfg), "worktree"), true
	}
	if !fi.Mode().IsRegular() || fi.Size() > 4096 {
		return false, true
	}
	b, err := os.ReadFile(filepath.Clean(path))
	return err == nil && strings.HasPrefix(string(b), "gitdir: "), true
}
