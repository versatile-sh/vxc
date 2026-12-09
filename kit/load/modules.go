package load

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"go/version"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/gomod"
)

type modules struct {
	cache     string
	mains     []*Module
	mainFile  map[string]*gomod.File
	workspace bool
	pruned    bool
	roots     map[string]string
	replace   map[gomod.Version]gomod.Version
	exclude   map[gomod.Version]bool
	vendorDir string
	vendorPkg map[string]*Module

	graphOnce sync.Once
	selected  map[string]string
	graphErr  error

	vendorExplicit map[string]string

	mu   sync.Mutex
	mods map[gomod.Version]*Module
}

func openModules(cfg Config) (*modules, error) {
	dir, err := filepath.Abs(cfg.Dir)
	if err != nil {
		return nil, err
	}
	m := &modules{cache: cfg.GOMODCACHE, mainFile: map[string]*gomod.File{}, replace: map[gomod.Version]gomod.Version{},
		exclude: map[gomod.Version]bool{}, mods: map[gomod.Version]*Module{}}
	work := cfg.GOWORK
	if work == "" {
		work = findUp(dir, "go.work")
	}
	if work != "" && work != "off" {
		return m, m.openWork(cfg, work)
	}
	modFile := findUp(dir, "go.mod")
	if modFile == "" {
		return m, nil
	}
	main, f, err := m.addMain(filepath.Dir(modFile))
	if err != nil {
		return nil, err
	}
	if err := needGo(cfg.GoVersion, main.GoVersion, "go.mod"); err != nil {
		return nil, err
	}
	m.roots = map[string]string{}
	for _, r := range f.Require {
		if !m.exclude[r.Mod] && gomod.Compare(r.Mod.Version, m.roots[r.Mod.Path]) > 0 {
			m.roots[r.Mod.Path] = r.Mod.Version
		}
	}
	vendor := useVendor(cfg.Mod, main.GoVersion, 14, main.Dir)
	if cfg.Mod == "mod" && !vendor {
		m.raiseGo(main, f)
	}
	m.pruned = goAtLeast(main.GoVersion, 17)
	if vendor {
		if err := m.readVendor(main.Dir); err != nil {
			return nil, err
		}
		return m, m.vendorConsistent(main.Dir, f)
	}
	if !m.pruned {
		return m, m.graphSums(main.Dir, f)
	}
	return m, nil
}

func (m *modules) raiseGo(main *Module, f *gomod.File) {
	if main.GoVersion == "" {
		return
	}
	for _, r := range m.requires(f) {
		if _, v, err := m.summary(r); err == nil && v != "" && version.Compare("go"+v, "go"+main.GoVersion) > 0 {
			main.GoVersion = v
		}
	}
}

func (m *modules) vendorConsistent(dir string, f *gomod.File) error {
	var problems []string
	required := map[string]string{}
	for _, r := range f.Require {
		required[r.Mod.Path] = r.Mod.Version
		if v, ok := m.vendorExplicit[r.Mod.Path]; !ok || v != r.Mod.Version {
			problems = append(problems, fmt.Sprintf("%s@%s: is explicitly required in go.mod, but not marked as explicit in vendor/modules.txt", r.Mod.Path, r.Mod.Version))
		}
	}
	for path, v := range m.vendorExplicit {
		if _, ok := required[path]; !ok || required[path] != v {
			problems = append(problems, fmt.Sprintf("%s@%s: is marked as explicit in vendor/modules.txt, but not explicitly required in go.mod", path, v))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return fmt.Errorf("inconsistent vendoring in %s:\n\t%s", dir, strings.Join(problems, "\n\t"))
}

func (m *modules) graphSums(dir string, f *gomod.File) error {
	sums, err := fs.ReadFile(os.DirFS(dir), "go.sum")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, r := range f.Require {
		if _, replaced := m.replacement(r.Mod); replaced || m.exclude[r.Mod] {
			continue
		}
		if !bytes.Contains(sums, []byte(r.Mod.Path+" "+r.Mod.Version+"/go.mod ")) {
			return fmt.Errorf("%s@%s: missing go.sum entry for go.mod file", r.Mod.Path, r.Mod.Version)
		}
	}
	return nil
}

func (m *modules) openWork(cfg Config, work string) error {
	data, err := os.ReadFile(filepath.Clean(work))
	if err != nil {
		return err
	}
	wf, err := gomod.ParseWork(work, data)
	if err != nil {
		return err
	}
	m.workspace = true
	root := filepath.Dir(work)
	for _, u := range wf.Use {
		main, _, err := m.addMain(absUnder(root, u))
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("cannot load module %s listed in go.work file: open %s: no such file or directory", path.Clean(u), path.Join(u, "go.mod"))
		}
		if err != nil {
			return err
		}
		if err := needGo(cfg.GoVersion, main.GoVersion, "go.mod"); err != nil {
			return err
		}
	}
	for _, r := range wf.Replace {
		m.addReplace(root, r)
	}
	if err := needGo(cfg.GoVersion, wf.Go, "go.work"); err != nil {
		return err
	}
	if useVendor(cfg.Mod, wf.Go, 22, root) {
		return m.readVendor(root)
	}
	return nil
}

func needGo(running, want, file string) error {
	if want == "" || !version.IsValid(running) || version.Compare(running, "go"+want) >= 0 {
		return nil
	}
	return fmt.Errorf("%s requires go >= %s (running go %s)", file, want, strings.TrimPrefix(running, "go"))
}

func (m *modules) addMain(dir string) (*Module, *gomod.File, error) {
	file := filepath.Join(dir, "go.mod")
	data, err := fs.ReadFile(os.DirFS(dir), "go.mod")
	if err != nil {
		return nil, nil, err
	}
	f, err := gomod.Parse(file, data)
	if err != nil {
		return nil, nil, err
	}
	if f.Module == nil {
		return nil, nil, fmt.Errorf("%s: no module directive", file)
	}
	main := &Module{Path: f.Module.Path, Dir: dir, Main: true, GoVersion: f.Go}
	m.mains = append(m.mains, main)
	m.mainFile[main.Path] = f
	for _, r := range f.Replace {
		m.addReplace(dir, r)
	}
	for _, x := range f.Exclude {
		m.exclude[x] = true
	}
	return main, f, nil
}

func (m *modules) addReplace(dir string, r gomod.Replace) {
	to := r.New
	if to.Version == "" {
		to.Path = absUnder(dir, to.Path)
	}
	m.replace[r.Old] = to
}

func useVendor(flag, goVersion string, minMinor int, root string) bool {
	if flag != "" {
		return flag == "vendor"
	}
	info, err := os.Stat(filepath.Join(root, "vendor"))
	return err == nil && info.IsDir() && goAtLeast(goVersion, minMinor)
}

func goAtLeast(v string, minor int) bool {
	n, ok := goMinor("go" + v)
	return ok && n >= minor
}

func (m *modules) readVendor(root string) error {
	m.vendorDir = filepath.Join(root, "vendor")
	m.vendorPkg = map[string]*Module{}
	m.vendorExplicit = map[string]string{}
	data, err := os.ReadFile(filepath.Join(m.vendorDir, "modules.txt"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var cur *Module
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "## "):
			if cur != nil {
				for f := range strings.SplitSeq(line[3:], ";") {
					f = strings.TrimSpace(f)
					if v, ok := strings.CutPrefix(f, "go "); ok {
						cur.GoVersion = v
					}
					if f == "explicit" {
						m.vendorExplicit[cur.Path] = cur.Version
					}
				}
			}
		case strings.HasPrefix(line, "# "):
			cur = vendorModule(strings.Fields(line[2:]), root)
		case line != "" && cur != nil:
			m.vendorPkg[line] = cur
		}
	}
	return sc.Err()
}

func vendorModule(f []string, root string) *Module {
	if len(f) == 0 {
		return nil
	}
	mod := &Module{Path: f[0]}
	rest := f[1:]
	if len(rest) > 0 && rest[0] != "=>" {
		mod.Version, rest = rest[0], rest[1:]
	}
	if len(rest) >= 2 && rest[0] == "=>" {
		r := &Module{Path: rest[1]}
		if len(rest) > 2 {
			r.Version = rest[2]
		} else {
			r.Dir = absUnder(root, rest[1])
		}
		mod.Replace = r
	}
	return mod
}

func (m *modules) replacement(v gomod.Version) (gomod.Version, bool) {
	if r, ok := m.replace[v]; ok {
		return r, true
	}
	r, ok := m.replace[gomod.Version{Path: v.Path}]
	return r, ok
}

func (m *modules) isMain(modPath string) bool {
	_, ok := m.mainFile[modPath]
	return ok
}

func (m *modules) version(modPath string, full bool) string {
	if m.isMain(modPath) {
		return ""
	}
	if m.pruned && !full {
		return m.roots[modPath]
	}
	m.graphOnce.Do(m.loadGraph)
	return m.selected[modPath]
}

func (m *modules) summary(v gomod.Version) ([]gomod.Version, string, error) {
	var file string
	if v.Version == "" && m.isMain(v.Path) {
		f := m.mainFile[v.Path]
		return m.requires(f), f.Go, nil
	}
	actual := v
	if r, ok := m.replacement(v); ok {
		actual = r
	}
	if actual.Version == "" {
		file = filepath.Join(actual.Path, "go.mod")
		if _, err := os.Stat(actual.Path); err != nil {
			return nil, "", fmt.Errorf("replacement directory %s for module %s does not exist", actual.Path, v.Path)
		}
	} else {
		ep, err1 := gomod.EscapePath(actual.Path)
		ev, err2 := gomod.EscapeVersion(actual.Version)
		if err := errors.Join(err1, err2); err != nil {
			return nil, "", err
		}
		file = filepath.Join(m.cache, "cache", "download", ep, "@v", ev+".mod")
	}
	data, err := os.ReadFile(filepath.Clean(file))
	if errors.Is(err, fs.ErrNotExist) && actual.Version == "" {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", fmt.Errorf("module %s@%s: go.mod is not in the module cache (%s); run go mod download %s", actual.Path, actual.Version, file, actual.Path)
	}
	f, err := gomod.ParseLax(file, data)
	if err != nil {
		return nil, "", err
	}
	return m.requires(f), f.Go, nil
}

func (m *modules) requires(f *gomod.File) []gomod.Version {
	out := make([]gomod.Version, 0, len(f.Require))
	for _, r := range f.Require {
		if !m.exclude[r.Mod] {
			out = append(out, r.Mod)
		}
	}
	return out
}

const (
	unpruned = iota
	pruned
	workspace
)

func (m *modules) loadGraph() {
	m.selected = map[string]string{}
	reqs := map[gomod.Version][]gomod.Version{}
	loaded := map[gomod.Version]bool{}
	type key struct {
		v gomod.Version
		p int
	}
	seen := map[key]bool{}
	require := func(rs []gomod.Version) {
		for _, r := range rs {
			if !m.isMain(r.Path) && gomod.Compare(r.Version, m.selected[r.Path]) > 0 {
				m.selected[r.Path] = r.Version
			}
		}
	}
	var enqueue func(v gomod.Version, pruning int)
	enqueue = func(v gomod.Version, pruning int) {
		if v.Version == "none" || seen[key{v, pruning}] {
			return
		}
		seen[key{v, pruning}] = true
		rs, goVersion, err := m.summary(v)
		if err != nil {
			m.graphErr = errors.Join(m.graphErr, err)
			return
		}
		if !loaded[v] {
			loaded[v] = true
			reqs[v] = rs
			require(rs)
		}
		next := unpruned
		isPruned := goAtLeast(goVersion, 17)
		if isPruned {
			next = pruned
		}
		if pruning == unpruned {
			next = unpruned
		}
		for _, r := range rs {
			if pruning != pruned || !isPruned {
				enqueue(r, next)
			}
		}
	}
	if !m.workspace {
		main := m.mains[0]
		rs := m.requires(m.mainFile[main.Path])
		require(rs)
		pruning := unpruned
		if m.pruned {
			pruning = pruned
		}
		for _, r := range rs {
			enqueue(r, pruning)
		}
		return
	}
	inAll := map[string]bool{}
	done := map[gomod.Version]bool{}
	for _, main := range m.mains {
		enqueue(gomod.Version{Path: main.Path}, workspace)
		inAll[main.Path] = true
	}
	for {
		var more []gomod.Version
		for p := range inAll {
			v := gomod.Version{Path: p, Version: m.selectedOrMain(p)}
			if !done[v] {
				more = append(more, v)
				continue
			}
			for _, r := range reqs[v] {
				s := gomod.Version{Path: r.Path, Version: m.selectedOrMain(r.Path)}
				if gomod.Compare(s.Version, r.Version) > 0 && !done[s] {
					more = append(more, s)
				}
			}
		}
		if len(more) == 0 {
			return
		}
		for _, v := range more {
			enqueue(v, workspace)
			done[v] = true
			inAll[v.Path] = true
		}
	}
}

func (m *modules) selectedOrMain(modPath string) string {
	if m.isMain(modPath) {
		return ""
	}
	return m.selected[modPath]
}

func (m *modules) module(modPath, version string) *Module {
	v := gomod.Version{Path: modPath, Version: version}
	m.mu.Lock()
	defer m.mu.Unlock()
	if mod, ok := m.mods[v]; ok {
		return mod
	}
	mod := &Module{Path: modPath, Version: version}
	if r, ok := m.replacement(v); ok {
		mod.Replace = &Module{Path: r.Path, Version: r.Version}
		if r.Version == "" {
			mod.Replace.Dir = r.Path
		} else {
			mod.Replace.Dir = m.cacheDir(r)
		}
		mod.Dir = mod.Replace.Dir
	} else {
		mod.Dir = m.cacheDir(v)
	}
	mod.GoVersion = goLine(filepath.Join(mod.Dir, "go.mod"))
	m.mods[v] = mod
	return mod
}

func (m *modules) cacheDir(v gomod.Version) string {
	ep, err1 := gomod.EscapePath(v.Path)
	ev, err2 := gomod.EscapeVersion(v.Version)
	if err1 != nil || err2 != nil {
		return ""
	}
	return filepath.Join(m.cache, ep+"@"+ev)
}

func goLine(file string) string {
	data, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return ""
	}
	f, err := gomod.ParseLax(file, data)
	if err != nil {
		return ""
	}
	return f.Go
}

func findUp(dir, name string) string {
	for d := dir; ; d = filepath.Dir(d) {
		if info, err := os.Stat(filepath.Join(d, name)); err == nil && info.Mode().IsRegular() {
			return filepath.Join(d, name)
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

func absUnder(dir, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(dir, p)
}
