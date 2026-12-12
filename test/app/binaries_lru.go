package app

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	keptVersions = 4
	keptBytes    = 4 << 30
)

func (b binaries) trim(limit int64) {
	if b == "" {
		return
	}
	pkgs, err := os.ReadDir(string(b))
	if err != nil {
		return
	}
	type old struct {
		dir string
		version
	}
	total := siblingBytes(string(b))
	var evictable []old
	for _, p := range pkgs {
		if !p.IsDir() || strings.HasPrefix(p.Name(), ".") {
			continue
		}
		dir := filepath.Join(string(b), p.Name())
		for i, v := range versions(dir, "") {
			total += v.size
			if i > 0 {
				evictable = append(evictable, old{dir, v})
			}
		}
	}
	slices.SortFunc(evictable, func(x, y old) int { return x.used.Compare(y.used) })
	for _, e := range evictable {
		if total <= limit {
			return
		}
		drop(e.dir, e.name)
		total -= e.size
	}
}

type version struct {
	name string
	used time.Time
	size int64
}

func versions(dir, newest string) []version {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var vs []version
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, ".") || strings.HasSuffix(n, inertSuffix) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		vs = append(vs, version{n, info.ModTime(), info.Size()})
	}
	slices.SortFunc(vs, func(x, y version) int {
		switch {
		case x.name == newest:
			return -1
		case y.name == newest:
			return 1
		}
		return cmp.Or(y.used.Compare(x.used), strings.Compare(x.name, y.name))
	})
	return vs
}

func drop(dir, name string) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return
	}
	defer root.Close()
	_ = root.Remove(name)
	_ = root.Remove(name + inertSuffix)
}

func touch(path string) {
	now := time.Now()
	_ = os.Chtimes(path, now, now)
}

func siblingBytes(bin string) int64 {
	root := filepath.Dir(bin)
	if filepath.Base(root) != "vxtest" {
		return 0
	}
	var total int64
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && p == bin {
			return filepath.SkipDir
		}
		if info, err := d.Info(); err == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	return total
}
