package app

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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
	shared := sharedEntries(string(b))
	var total int64
	for _, f := range shared {
		total += f.size
	}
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
	all := make([]evictee, 0, len(evictable)+len(shared))
	for _, e := range evictable {
		all = append(all, evictee{e.used, e.size, func() { drop(e.dir, e.name) }})
	}
	for _, f := range shared {
		all = append(all, evictee{f.used, f.size, func() { evictFile(f.path) }})
	}
	slices.SortFunc(all, func(x, y evictee) int { return x.used.Compare(y.used) })
	for _, e := range all {
		if total <= limit {
			return
		}
		e.evict()
		total -= e.size
	}
}

type evictee struct {
	used  time.Time
	size  int64
	evict func()
}

type sharedFile struct {
	path string
	version
}

func sharedEntries(bin string) []sharedFile {
	root := filepath.Dir(bin)
	if filepath.Base(root) != "vxtest" {
		return nil
	}
	var out []sharedFile
	for _, name := range []string{"obj", "vet"} {
		_ = filepath.WalkDir(filepath.Join(root, name), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") || d.Name() == "trim.txt" {
				return nil
			}
			if info, err := d.Info(); err == nil && info.Mode().IsRegular() {
				out = append(out, sharedFile{p, version{d.Name(), info.ModTime(), info.Size()}})
			}
			return nil
		})
	}
	return out
}

func evictFile(path string) {
	gone := filepath.Join(filepath.Dir(path), ".evict-"+strconv.FormatInt(time.Now().UnixNano(), 36)+"-"+filepath.Base(path))
	if os.Rename(path, gone) == nil {
		_ = os.Remove(gone)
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
