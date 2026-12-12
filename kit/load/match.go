package load

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type candidate struct {
	path, dir string
	mod       *Module
	std       bool
	wild      bool
	err       error
}

func (l *loader) match(patterns []string) ([]*Package, error) {
	var found []candidate
	for _, pattern := range patterns {
		c, err := l.candidates(pattern)
		if err != nil {
			return nil, err
		}
		found = append(found, c...)
	}
	seen := map[string]bool{}
	found = slices.DeleteFunc(found, func(c candidate) bool {
		dup := seen[c.path]
		seen[c.path] = true
		return dup
	})
	l.wild = map[string]bool{}
	for _, c := range found {
		l.roots[c.path] = true
		if c.wild {
			l.wild[c.path] = true
		}
	}
	roots := make([]*Package, 0, len(found))
	for _, c := range found {
		if c.err != nil {
			roots = append(roots, failed(c.path, c.err))
			continue
		}
		if c.dir == "" {
			r := l.resolve(c.path, false)
			roots = append(roots, failed(c.path, r.err))
			continue
		}
		roots = append(roots, l.packageFor(c.path, c.dir, c.mod, c.std))
	}
	return roots, nil
}

func (l *loader) candidates(pattern string) ([]candidate, error) {
	if pattern == "." || pattern == ".." || strings.HasPrefix(pattern, "./") || strings.HasPrefix(pattern, "../") || filepath.IsAbs(pattern) {
		base, wild := strings.CutSuffix(filepath.ToSlash(pattern), "/...")
		if pattern == "..." {
			base, wild = ".", true
		}
		dir := absUnder(l.cfg.Dir, filepath.FromSlash(base))
		if _, _, err := l.dirPath(dir); err != nil {
			where := "main module or its"
			if l.mods.workspace {
				where = "modules listed in go.work or their"
			}
			return []candidate{{path: pattern, err: errorf("pattern %s: directory prefix %s does not contain %s selected dependencies", pattern, base, where)}}, nil
		}
		if !wild && !isDir(dir) {
			return []candidate{{path: pattern, err: errorf("stat %s: directory not found", dir)}}, nil
		}
		if !wild {
			path, mod, err := l.dirPath(dir)
			if err != nil {
				return nil, err
			}
			return []candidate{{path: path, dir: dir, mod: mod}}, nil
		}
		return l.walk(dir, func(string) bool { return true }, pattern, true), nil
	}
	if prefix, wild := strings.CutSuffix(pattern, "/..."); wild {
		if strings.Contains(prefix, "...") {
			return nil, errorf("pattern %s: only a trailing /... is supported", pattern)
		}
		var out []candidate
		for _, m := range l.mods.mains {
			if !within(prefix, m.Path) && !within(m.Path, prefix) {
				continue
			}
			out = append(out, l.walk(m.Dir, func(path string) bool { return within(path, prefix) }, pattern, false)...)
		}
		slices.SortStableFunc(out, func(a, b candidate) int { return strings.Compare(a.path, b.path) })
		return out, nil
	}
	if strings.Contains(pattern, "...") || pattern == "all" || pattern == "std" || pattern == "cmd" {
		return nil, errorf("pattern %s is not supported", pattern)
	}
	r := l.resolve(pattern, false)
	return []candidate{{path: pattern, dir: r.dir, mod: r.mod, std: r.std}}, nil
}

func (l *loader) dirPath(dir string) (string, *Module, error) {
	var best *Module
	for _, m := range l.mods.mains {
		if (dir == m.Dir || strings.HasPrefix(dir, m.Dir+string(filepath.Separator))) && (best == nil || len(m.Dir) > len(best.Dir)) {
			best = m
		}
	}
	if best == nil {
		return "", nil, errorf("directory %s is outside the main modules", dir)
	}
	rel, err := filepath.Rel(best.Dir, dir)
	if err != nil {
		return "", nil, err
	}
	if rel == "." {
		return best.Path, best, nil
	}
	return best.Path + "/" + filepath.ToSlash(rel), best, nil
}

func (l *loader) walk(root string, keep func(string) bool, pattern string, local bool) []candidate {
	var out []candidate
	var first error
	_ = l.walkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if local {
				rel, rerr := filepath.Rel(l.cfg.Dir, p)
				if rerr != nil {
					rel = p
				}
				first = readErr(err, rel)
				return filepath.SkipAll
			}
			if first == nil {
				first = readErr(err, p)
			}
			if path, _, perr := l.dirPath(p); perr == nil && keep(path) {
				out = append(out, candidate{path: path, err: readErr(err, p)})
			}
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if p != root {
			name := d.Name()
			if name[0] == '.' || name[0] == '_' || name == "testdata" || l.listedGoMod(p) || l.ignored(p) {
				return filepath.SkipDir
			}
		}
		if l.hasGo(p) {
			path, mod, err := l.dirPath(p)
			if err != nil {
				first = err
				return filepath.SkipAll
			}
			if keep(path) {
				out = append(out, candidate{path: path, dir: p, mod: mod, wild: true})
			}
		}
		if p != root && d.Name() == "vendor" {
			return filepath.SkipDir
		}
		return nil
	})
	if first != nil {
		out = append(out, candidate{path: pattern, err: errorf("pattern %s: %w", pattern, first)})
	}
	return out
}

func (l *loader) walkDir(root string, fn fs.WalkDirFunc) error {
	info, err := os.Lstat(root)
	if err != nil {
		err = fn(root, nil, err)
	} else {
		err = l.walkEntry(root, fs.FileInfoToDirEntry(info), fn)
	}
	if errors.Is(err, filepath.SkipDir) || errors.Is(err, filepath.SkipAll) {
		return nil
	}
	return err
}

func (l *loader) walkEntry(path string, d fs.DirEntry, fn fs.WalkDirFunc) error {
	if err := fn(path, d, nil); err != nil || !d.IsDir() {
		if errors.Is(err, filepath.SkipDir) && d.IsDir() {
			err = nil
		}
		return err
	}
	r := l.list(path)
	if r.err != nil {
		if err := fn(path, d, r.err); err != nil {
			if errors.Is(err, filepath.SkipDir) && d.IsDir() {
				err = nil
			}
			return err
		}
	}
	for _, e := range r.entries {
		if err := l.walkEntry(filepath.Join(path, e.Name()), e, fn); err != nil {
			if errors.Is(err, filepath.SkipDir) {
				break
			}
			return err
		}
	}
	return nil
}

func (l *loader) listedGoMod(dir string) bool {
	r := l.list(dir)
	if r.err != nil {
		return regular(filepath.Join(dir, "go.mod"))
	}
	i, found := slices.BinarySearchFunc(r.entries, "go.mod", func(e os.DirEntry, name string) int { return strings.Compare(e.Name(), name) })
	switch {
	case !found:
		return false
	case r.entries[i].Type().IsRegular():
		return true
	case r.entries[i].Type()&fs.ModeSymlink != 0:
		return regular(filepath.Join(dir, "go.mod"))
	}
	return false
}

func (l *loader) ignored(dir string) bool {
	for _, m := range l.mods.mains {
		f := l.mods.mainFile[m.Path]
		if f == nil || dir != m.Dir && !strings.HasPrefix(dir, m.Dir+string(filepath.Separator)) {
			continue
		}
		for _, ig := range f.Ignore {
			if strings.HasPrefix(ig.Path, "./") {
				if rel, err := filepath.Rel(m.Dir, dir); err == nil && within(filepath.ToSlash(rel), strings.TrimSuffix(filepath.ToSlash(filepath.Clean(ig.Path)), "/")) {
					return true
				}
			} else if path, _, err := l.dirPath(dir); err == nil && within(path, ig.Path) {
				return true
			}
		}
	}
	return false
}

func readErr(err error, path string) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return &fs.PathError{Op: pe.Op, Path: path, Err: pe.Err}
	}
	return err
}

func isDir(dir string) bool {
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}
