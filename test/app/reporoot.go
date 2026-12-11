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
	if !ownedByCaller(fi) {
		return false, true
	}
	if fi.IsDir() {
		return gitDirSettles(path), true
	}
	if !fi.Mode().IsRegular() || fi.Size() > 4096 {
		return false, true
	}
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return false, true
	}
	target, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: ")
	if !ok {
		return false, true
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return gitDirSettles(filepath.Clean(target)), true
}

func isGitDir(dir string) bool {
	if _, err := os.Stat(filepath.Clean(filepath.Join(dir, "HEAD"))); err != nil {
		return false
	}
	for _, n := range []string{"objects", "refs"} {
		if fi, err := os.Stat(filepath.Clean(filepath.Join(dir, n))); err != nil || !fi.IsDir() {
			return false
		}
	}
	return true
}

func gitDirSettles(dir string) bool {
	common := commonDir(dir)
	if !fileExists(filepath.Clean(filepath.Join(dir, "HEAD"))) || !isGitDir(common) {
		return false
	}
	for _, d := range []string{dir, common} {
		cfg, err := os.ReadFile(filepath.Clean(filepath.Join(d, "config")))
		if err == nil && !configSettles(string(cfg)) {
			return false
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return false
		}
	}
	return true
}

func commonDir(dir string) string {
	b, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "commondir")))
	if err != nil {
		return dir
	}
	c := strings.TrimSpace(string(b))
	if !filepath.IsAbs(c) {
		c = filepath.Join(dir, c)
	}
	return filepath.Clean(c)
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
