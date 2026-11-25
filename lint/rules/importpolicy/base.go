package importpolicy

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

type baseLookup struct {
	mode   string
	config string
	base   string
	goMod  sync.Map
}

func newBaseLookup(o Options, wd string) (*baseLookup, error) {
	b := &baseLookup{mode: o.RelativePathMode, config: filepath.ToSlash(o.Dir)}
	if b.config == "" {
		b.config = filepath.ToSlash(wd)
	}
	switch b.mode {
	case "", "cfg":
		b.mode, b.base = "cfg", b.config
	case "wd":
		b.base = filepath.ToSlash(wd)
	case "gomod":
	case "gitroot":
		root := upward(wd, ".git")
		if root == "" {
			return nil, fmt.Errorf("relative-path-mode gitroot: %s is not inside a git repository", wd)
		}
		b.base = filepath.ToSlash(root)
	default:
		return nil, fmt.Errorf("relative-path-mode %q is not one of cfg, gomod, wd, gitroot", o.RelativePathMode)
	}
	return b, nil
}

func upward(dir, name string) string {
	for {
		if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func (b *baseLookup) basePath(abs string) string {
	if b.mode != "gomod" {
		return b.base
	}
	dir := path.Dir(abs)
	if v, ok := b.goMod.Load(dir); ok {
		return v.(string)
	}
	root := filepath.ToSlash(upward(filepath.FromSlash(dir), "go.mod"))
	b.goMod.Store(dir, root)
	return root
}

func (b *baseLookup) expand(pattern, abs string) string {
	pattern = strings.ReplaceAll(pattern, "${config-path}", b.config)
	return strings.ReplaceAll(pattern, "${base-path}", b.basePath(abs))
}
