// Package gomod reads the module context the reference formatters take from the go command: the main modules, the
// build list, vendoring, and each file's governing go.mod, from the files on disk and with no subprocess.
package gomod

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

// Env is the part of the go environment the formatters read, gathered once by the composition root.
type Env struct {
	GOROOT     string
	GOMODCACHE string
	GOFLAGS    string
	GOWORK     string
	GOOS       string
	GOARCH     string
	CgoEnabled bool
}

// Module is a module of the build list, with the directory that holds its files.
type Module struct {
	Path      string
	Dir       string
	GoVersion string
	Main      bool
}

// Project is the module context of a run directory: what goimports and gci read through the go command from there.
type Project struct {
	Env     Env
	Work    string
	Mains   []Module
	Mods    []Module
	Vendor  string
	Locals  []string
	Hash    string
	modByGo sync.Map
}

// GoMod is the go.mod that governs a directory, as gofumpt reads it: the module path and the language version.
type GoMod struct {
	Dir  string
	Path string
	Lang string
	Hash string
}

var modFlag = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`-mod[ =](\w+)`) })

// Load reads the project seen from dir: the go.work named by GOWORK or found above dir, else the go.mod above dir.
func Load(env Env, dir string) (*Project, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	p := &Project{Env: env}
	h := sha256.New()
	work := env.GOWORK
	switch work {
	case "off":
		work = ""
	case "":
		work = findUp(abs, "go.work")
	}
	if work != "" {
		if err := p.loadWork(work, h); err != nil {
			return nil, err
		}
	} else if gomod := findUp(abs, "go.mod"); gomod != "" {
		if err := p.loadMod(gomod, h); err != nil {
			return nil, err
		}
	}
	p.Locals = gciLocals(abs)
	_, _ = h.Write([]byte(strings.Join(p.Locals, "\n")))
	p.Hash = hex.EncodeToString(h.Sum(nil))
	return p, nil
}

func findUp(dir, name string) string {
	for {
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

type hashWriter interface{ Write(p []byte) (int, error) }

func readHashed(path string, h hashWriter) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	_, _ = h.Write([]byte(path))
	_, _ = h.Write(data)
	return data, nil
}

func (p *Project) loadWork(path string, h hashWriter) error {
	data, err := readHashed(path, h)
	if err != nil {
		return err
	}
	wf, err := modfile.ParseWork(path, data, nil)
	if err != nil {
		return err
	}
	p.Work = path
	root := filepath.Dir(path)
	var files []*modfile.File
	for _, u := range wf.Use {
		dir := filepath.Join(root, filepath.FromSlash(u.Path))
		mf, err := parseMod(filepath.Join(dir, "go.mod"), h)
		if err != nil {
			continue
		}
		files = append(files, mf)
		p.Mains = append(p.Mains, Module{Path: modPath(mf), Dir: filepath.Clean(dir), GoVersion: goVersion(mf), Main: true})
	}
	if fi, err := os.Stat(filepath.Join(root, "vendor")); err == nil && fi.IsDir() {
		p.Vendor = filepath.Join(root, "vendor")
		return nil
	}
	p.buildList(files, wf.Replace, root)
	return nil
}

func (p *Project) loadMod(path string, h hashWriter) error {
	mf, err := parseMod(path, h)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	main := Module{Path: modPath(mf), Dir: dir, GoVersion: goVersion(mf), Main: true}
	p.Mains = []Module{main}
	if p.vendorEnabled(main) {
		p.Vendor = filepath.Join(dir, "vendor")
		return nil
	}
	p.buildList([]*modfile.File{mf}, nil, dir)
	return nil
}

func (p *Project) vendorEnabled(main Module) bool {
	if m := modFlag().FindStringSubmatch(p.Env.GOFLAGS); m != nil {
		return m[1] == "vendor"
	}
	fi, err := os.Stat(filepath.Join(main.Dir, "vendor"))
	return err == nil && fi.IsDir() && main.GoVersion != "" && semver.Compare("v"+main.GoVersion, "v1.14") >= 0
}

func parseMod(path string, h hashWriter) (*modfile.File, error) {
	data, err := readHashed(path, h)
	if err != nil {
		return nil, err
	}
	return modfile.Parse(path, data, nil)
}

func modPath(mf *modfile.File) string {
	if mf.Module == nil {
		return ""
	}
	return mf.Module.Mod.Path
}

func goVersion(mf *modfile.File) string {
	if mf.Go == nil {
		return ""
	}
	return mf.Go.Version
}

func (p *Project) buildList(files []*modfile.File, workReplace []*modfile.Replace, root string) {
	selected := map[string]string{}
	replace := map[string]*modfile.Replace{}
	for _, mf := range files {
		for _, r := range mf.Replace {
			replace[r.Old.Path] = r
		}
		for _, r := range mf.Require {
			if v, ok := selected[r.Mod.Path]; !ok || semver.Compare(r.Mod.Version, v) > 0 {
				selected[r.Mod.Path] = r.Mod.Version
			}
		}
	}
	for _, r := range workReplace {
		replace[r.Old.Path] = r
	}
	mains := map[string]bool{}
	for _, m := range p.Mains {
		mains[m.Path] = true
	}
	for path, version := range selected {
		if mains[path] {
			continue
		}
		dir := p.modDir(path, version, replace, root, files)
		if dir == "" {
			continue
		}
		p.Mods = append(p.Mods, Module{Path: path, Dir: dir})
	}
	slices.SortFunc(p.Mods, func(a, b Module) int { return strings.Compare(a.Path, b.Path) })
}

func (p *Project) modDir(path, version string, replace map[string]*modfile.Replace, root string, files []*modfile.File) string {
	if r, ok := replace[path]; ok && (r.Old.Version == "" || r.Old.Version == version) {
		if r.New.Version == "" {
			dir := r.New.Path
			if !filepath.IsAbs(dir) {
				dir = filepath.Join(replaceBase(r, root, files), filepath.FromSlash(dir))
			}
			return existing(filepath.Clean(dir))
		}
		path, version = r.New.Path, r.New.Version
	}
	ep, err := module.EscapePath(path)
	if err != nil {
		return ""
	}
	ev, err := module.EscapeVersion(version)
	if err != nil {
		return ""
	}
	return existing(filepath.Join(p.Env.GOMODCACHE, ep+"@"+ev))
}

func replaceBase(r *modfile.Replace, root string, files []*modfile.File) string {
	for _, mf := range files {
		if slices.Contains(mf.Replace, r) && mf.Syntax != nil {
			return filepath.Dir(mf.Syntax.Name)
		}
	}
	return root
}

func existing(dir string) string {
	if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
		return dir
	}
	return ""
}

func gciLocals(dir string) []string {
	if data, err := os.ReadFile(filepath.Join(dir, "go.work")); err == nil {
		wf, err := modfile.ParseWork("go.work", data, nil)
		if err != nil {
			return nil
		}
		var paths []string
		for _, u := range wf.Use {
			b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(u.Path), "go.mod"))
			if err != nil {
				return nil
			}
			if mp := modfile.ModulePath(b); mp != "" {
				paths = append(paths, mp)
			}
		}
		return nonRedundant(paths)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil {
		if mp := modfile.ModulePath(b); mp != "" {
			return []string{mp}
		}
	}
	return nil
}

func nonRedundant(paths []string) []string {
	paths = slices.Clone(paths)
	slices.SortStableFunc(paths, func(a, b string) int { return len(a) - len(b) })
	var out []string
	for _, p := range paths {
		if !slices.ContainsFunc(out, func(e string) bool { return p == e || strings.HasPrefix(p, e+"/") }) {
			out = append(out, p)
		}
	}
	return out
}

// ModFor returns the go.mod governing dir, as gofumpt finds it, or nil outside any module.
func (p *Project) ModFor(dir string) *GoMod {
	if v, ok := p.modByGo.Load(dir); ok {
		gm, _ := v.(*GoMod)
		return gm
	}
	gm, found := loadGoMod(dir)
	if !found {
		parent := filepath.Dir(dir)
		if parent != dir {
			gm = p.ModFor(parent)
		}
	}
	p.modByGo.Store(dir, gm)
	return gm
}

func loadGoMod(dir string) (*GoMod, bool) {
	path := filepath.Join(dir, "go.mod")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	mf, err := modfile.Parse(path, data, nil)
	if err != nil {
		return nil, true
	}
	lang := "go1.16"
	if mf.Go != nil {
		lang = "go" + mf.Go.Version
	}
	sum := sha256.Sum256(data)
	return &GoMod{Dir: dir, Path: modPath(mf), Lang: lang, Hash: hex.EncodeToString(sum[:])}, true
}

// ErrNotFound is returned when no module or vendored package holds an import path.
var ErrNotFound = errors.New("package not found")

// FindPackage returns the directory of importPath as goimports' module resolver finds it.
func (p *Project) FindPackage(importPath string) (string, error) {
	for _, m := range p.byPath() {
		if !strings.HasPrefix(importPath, m.Path) {
			continue
		}
		dir := filepath.Join(m.Dir, importPath[len(m.Path):])
		if m.Path != "" && p.nestedModule(dir, m) {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if p.matchFile(dir, e) {
				return dir, nil
			}
		}
	}
	return "", ErrNotFound
}

func (p *Project) byPath() []Module {
	mods := slices.Clone(p.Mains)
	if p.Vendor != "" {
		mods = append(mods, Module{Path: "", Dir: p.Vendor})
	} else {
		mods = append(mods, p.Mods...)
	}
	slices.SortStableFunc(mods, func(a, b Module) int {
		return strings.Count(b.Path, "/") - strings.Count(a.Path, "/")
	})
	return mods
}

func (p *Project) nestedModule(dir string, m Module) bool {
	if !strings.HasPrefix(dir, m.Dir) || p.Env.GOMODCACHE != "" && strings.HasPrefix(dir, p.Env.GOMODCACHE) {
		return false
	}
	gm := p.ModFor(dir)
	return gm != nil && gm.Dir != m.Dir
}

func (p *Project) matchFile(dir string, e fs.DirEntry) bool {
	ok, err := p.BuildContext().MatchFile(dir, e.Name())
	return err == nil && ok
}
