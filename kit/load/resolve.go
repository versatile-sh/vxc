package load

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
)

type resolved struct {
	path string
	dir  string
	mod  *Module
	std  bool
	err  error
}

func (l *loader) resolve(path string, fromStd bool) resolved {
	key := path
	if fromStd {
		key = "\x00" + path
	}
	if r, ok := l.res.Load(key); ok {
		return r.(resolved)
	}
	r := l.resolveUncached(path, fromStd)
	l.res.Store(key, r)
	return r
}

func (l *loader) resolveUncached(path string, fromStd bool) resolved {
	src := filepath.Join(l.cfg.GOROOT, "src")
	if fromStd && !isStdPath(path) {
		if dir := filepath.Join(src, "vendor", filepath.FromSlash(path)); l.hasGo(dir) {
			return resolved{path: "vendor/" + path, dir: dir, std: true}
		}
	}
	if isStdPath(path) {
		if dir := filepath.Join(src, filepath.FromSlash(path)); l.hasGo(dir) {
			return resolved{path: path, dir: dir, std: true}
		}
	}
	r := l.fromModules(path)
	if r.err != nil && r.dir == "" && isStdPath(path) && !l.mainPrefix(path) {
		r.err = errorf("package %s is not in std (%s)", path, filepath.Join(src, filepath.FromSlash(path)))
	}
	return r
}

func (l *loader) mainPrefix(path string) bool {
	for _, m := range l.mods.mains {
		if within(path, m.Path) {
			return true
		}
	}
	return false
}

func (l *loader) fromModules(path string) resolved {
	m := l.mods
	var found []resolved
	for _, main := range m.mains {
		if dir, ok := l.dirInModule(path, main.Path, main.Dir, true); ok {
			found = append(found, resolved{path: path, dir: dir, mod: main})
		}
	}
	if m.vendorDir != "" {
		if dir := filepath.Join(m.vendorDir, filepath.FromSlash(path)); len(found) == 0 && l.hasGo(dir) {
			found = append(found, resolved{path: path, dir: dir, mod: m.vendorPkg[path]})
		}
		return pick(path, found, "")
	}
	missing := ""
	search := func(full bool) {
		for prefix := path; ; {
			if v := m.version(prefix, full); v != "" && !m.isMain(prefix) {
				mod := m.module(prefix, v)
				if l.asked.kind(mod.Dir) == kindAbsent {
					missing = missingModule(path, mod)
				} else if dir, ok := l.dirInModule(path, prefix, mod.Dir, mod.Replace != nil && mod.Replace.Version == ""); ok {
					found = append(found, resolved{path: path, dir: dir, mod: mod})
				}
			}
			i := strings.LastIndexByte(prefix, '/')
			if i < 0 {
				return
			}
			prefix = prefix[:i]
		}
	}
	search(false)
	if len(found) == 0 && missing == "" && m.pruned {
		search(true)
		if m.graphErr != nil && len(found) == 0 {
			return resolved{path: path, err: m.graphErr}
		}
	}
	return pick(path, found, missing)
}

func pick(path string, found []resolved, missing string) resolved {
	switch {
	case len(found) == 1:
		return found[0]
	case len(found) > 1:
		var where []string
		for _, f := range found {
			where = append(where, f.mod.Path+" "+f.mod.Version+" ("+f.dir+")")
		}
		return resolved{path: path, err: errorf("ambiguous import: found package %s in multiple modules: %s", path, strings.Join(where, ", "))}
	case missing != "":
		return resolved{path: path, err: errors.New(missing)}
	}
	return resolved{path: path, err: errorf("no required module provides package %s", path)}
}

func missingModule(path string, mod *Module) string {
	if mod.Replace != nil && mod.Replace.Version == "" {
		return fmt.Sprintf("package %s: replacement directory %s for module %s@%s does not exist", path, mod.Replace.Dir, mod.Path, mod.Version)
	}
	return fmt.Sprintf("package %s: module %s@%s is not in the module cache (%s); run go mod download %s", path, mod.Path, mod.Version, mod.Dir, mod.Path)
}

func (l *loader) dirInModule(path, modPath, modDir string, local bool) (string, bool) {
	if !within(path, modPath) {
		return "", false
	}
	dir := filepath.Join(modDir, filepath.FromSlash(strings.TrimPrefix(path[len(modPath):], "/")))
	if local {
		for d := dir; d != modDir && len(d) > len(modDir); d = filepath.Dir(d) {
			if l.hasGoMod(d) {
				return "", false
			}
		}
	}
	return dir, l.hasGo(dir)
}

func within(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix) && path[len(prefix)] == '/'
}

func isStdPath(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

type listing struct {
	entries []os.DirEntry
	err     error
}

func (l *loader) list(dir string) listing {
	if e, ok := l.listings.Load(dir); ok {
		return e.(listing)
	}
	e, err := os.ReadDir(dir)
	r := listing{entries: e, err: err}
	l.listings.Store(dir, r)
	return r
}

func (l *loader) entries(dir string) []os.DirEntry {
	if r := l.list(dir); r.err == nil {
		return r.entries
	}
	return nil
}

func (l *loader) hasGo(dir string) bool {
	var id cache.Key
	scope := ""
	if l.idx != nil && l.immutable(dir) {
		scope = l.dirScope(dir, nil)
		id = sha256.Sum256([]byte("hasgo\x00" + l.cfg.GoVersion + "\x00" + dir))
		if v, ok := l.idx.get(scope, id, cache.Key{}); ok {
			return string(v) == "1"
		}
	}
	r := l.list(dir)
	has := false
	for _, e := range r.entries {
		if r.err == nil && !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			has = true
			break
		}
	}
	if id != (cache.Key{}) && r.err == nil {
		l.idx.put(scope, id, cache.Key{}, []byte(map[bool]string{true: "1", false: "0"}[has]))
	}
	return has
}

func (l *loader) hasGoMod(dir string) bool {
	if v, ok := l.gomods.Load(dir); ok {
		return v.(bool)
	}
	ok := l.asked.kind(filepath.Join(dir, "go.mod")) == kindRegular
	l.gomods.Store(dir, ok)
	return ok
}

func regular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func allowedInternal(importer, imported string, importerStd, importedStd bool) bool {
	var i int
	switch {
	case strings.HasSuffix(imported, "/internal"):
		i = len(imported) - len("internal")
	case strings.Contains(imported, "/internal/"):
		i = strings.LastIndex(imported, "/internal/") + 1
	case imported == "internal" || strings.HasPrefix(imported, "internal/"):
		return !importedStd || importerStd
	default:
		return true
	}
	parent := imported[:i-1]
	return within(importer, parent)
}
