package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
)

var nativeBuildFlags = []string{"-cover", "-covermode", "-coverpkg", "-fuzz", "-race", "-tags", "-vet", "-gcflags", "-asmflags", "-trimpath", "-pgo"}

var envPkgFlags = []string{"gcflags", "asmflags", "ldflags", "trimpath", "pgo"}

type envFlags struct {
	tags           []string
	race, trimpath bool
	gcflags, asm   []string
	pgo            string
}

func nativeEnvFlags(goflags string) (envFlags, bool) {
	var e envFlags
	if strings.ContainsAny(goflags, "'\"") {
		return e, false
	}
	for _, f := range strings.Fields(linkGoFlags(goflags)) {
		name, v, hasValue := strings.Cut(strings.TrimLeft(f, "-"), "=")
		switch name {
		case "tags":
			e.tags = strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' })
		case "race":
			e.race = !hasValue || v == "true"
		case "trimpath":
			b, err := strconv.ParseBool(v)
			if hasValue && err != nil {
				return e, false
			}
			e.trimpath = !hasValue || b
		case "gcflags":
			e.gcflags = append(e.gcflags, v)
		case "asmflags":
			e.asm = append(e.asm, v)
		case "pgo":
			e.pgo = v
		case "mod", "modcacherw", "buildvcs", "ldflags":
		default:
			return e, false
		}
	}
	return e, true
}

func nativeInstrument(rf goFlags, ldflags []string) (build.Instrument, bool) {
	for _, f := range rf.build() {
		if name, _, _ := strings.Cut(f, "="); !slices.Contains(nativeBuildFlags, name) {
			return build.Instrument{}, false
		}
	}
	keep := rf.profile() != ""
	e, ok := nativeEnvFlags(rf.envGoFlags)
	if !ok || !keep && ldflags == nil {
		return build.Instrument{}, false
	}
	in := build.Instrument{Tags: e.tags, Fuzz: rf.fuzz != "", Race: rf.race || e.race, KeepDebug: true, Trimpath: e.trimpath, Cwd: rf.workDir, Cmdline: rf.cmdline}
	if rf.trimpathSet {
		in.Trimpath = rf.trimpath
	}
	in.Gcflags = slices.Concat(e.gcflags, rf.gcflags)
	in.Asmflags = slices.Concat(e.asm, rf.asmflags)
	for _, l := range ldflags {
		v, ok := strings.CutPrefix(l, "-ldflags=")
		if !ok {
			return build.Instrument{}, false
		}
		in.Ldflags = append(in.Ldflags, v)
	}
	if in.Fuzz && len(in.Gcflags) > 0 {
		return build.Instrument{}, false
	}
	if pgo := rf.pgoFile(e.pgo); pgo != "" {
		in.PGO = pgo
	} else if rf.pgoMode(e.pgo) == "off" {
		in.PGO = "off"
	}
	if rf.hasTags {
		in.Tags = rf.tags
	}
	if rf.cover {
		in.Cover = &build.Cover{Mode: rf.coverMode(in.Race)}
		if rf.coverpkg != "" {
			in.Cover.Patterns = strings.Split(rf.coverpkg, ",")
			for _, p := range rf.coverSet.selected {
				in.Cover.Selected = append(in.Cover.Selected, p.ImportPath)
			}
		}
	}
	return in, true
}

func (g goFlags) pgoMode(envPGO string) string {
	switch {
	case g.pgo != "":
		return g.pgo
	case envPGO != "":
		return envPGO
	}
	return "auto"
}

func (g goFlags) pgoFile(envPGO string) string {
	switch m := g.pgoMode(envPGO); m {
	case "auto", "off":
		return ""
	default:
		if filepath.IsAbs(m) {
			return m
		}
		return filepath.Join(g.workDir, m)
	}
}

func (g goFlags) pgoSum() string {
	e, _ := nativeEnvFlags(g.envGoFlags)
	f := g.pgoFile(e.pgo)
	if f == "" {
		return ""
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return "unreadable"
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func defaultPGOSum(p *load.Package) string {
	if p.Name != "main" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(p.Dir, "default.pgo"))
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func listEnv(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, kv := range environ {
		v, ok := strings.CutPrefix(kv, "GOFLAGS=")
		if !ok {
			out = append(out, kv)
			continue
		}
		kept := slices.DeleteFunc(strings.Fields(v), func(f string) bool {
			name, _, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
			return slices.Contains(envPkgFlags, name)
		})
		out = append(out, "GOFLAGS="+strings.Join(kept, " "))
	}
	return out
}

type nativeRun struct {
	gate     chan struct{}
	objs     *build.Objects
	env      []string
	cwd      string
	fails    *compileFails
	exported *exportGate

	scheduled bool
}

type compileFails struct {
	mu    sync.Mutex
	msg   map[string]string
	setup map[string]bool
}

func (f *compileFails) setupFailed(pkg string) bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.setup[pkg]
}

func (f *compileFails) get(pkg string) (string, bool) {
	if f == nil {
		return "", false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.msg[pkg]
	return m, ok
}

func (f *compileFails) put(pkg, msg string, setup bool) {
	if f == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.msg == nil {
		f.msg, f.setup = map[string]string{}, map[string]bool{}
	}
	f.msg[pkg], f.setup[pkg] = msg, setup
}

func (o options) objects(goCache string) *build.Objects {
	if o.cache == "" {
		return nil
	}
	if goCache == "" || goCache == "off" || !filepath.IsAbs(goCache) {
		return build.NewObjects(filepath.Join(o.cache, "obj"), time.Now)
	}
	return build.NewObjects(filepath.Join(goCache, "vxtest-obj"), time.Now)
}

func nativeBuild(ctx context.Context, dst string, pkgs []*load.Package, in build.Instrument, autoPGO bool, nr nativeRun) ([]*load.Package, []string, map[*load.Package]string) {
	native := make([]*build.Package, len(pkgs))
	group := make([]string, len(pkgs))
	groups := map[string][]build.Package{}
	ins := map[string]build.Instrument{}
	failedHere := map[*load.Package]string{}
	for i, p := range pkgs {
		if msg, ok := nr.fails.get(p.ImportPath); ok {
			failedHere[p] = msg
			continue
		}
		if bp, ok := nativePackage(p); ok {
			gin := in
			if f := filepath.Join(p.Dir, "default.pgo"); autoPGO && p.Name == "main" && fileExists(f) {
				gin.PGO = f
			}
			native[i], group[i] = &bp, p.Module.Dir+"\x00"+gin.PGO
			groups[group[i]] = append(groups[group[i]], bp)
			ins[group[i]] = gin
		}
	}
	env := append(listEnv(os.Environ()), nr.env...)
	resolved := map[string]*build.Batch{}
	failed := map[string]error{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for key, members := range groups {
		wg.Go(func() {
			b, in, err := resolveBatch(ctx, env, ins[key], members, nr)
			mu.Lock()
			resolved[key], failed[key], ins[key] = b, err, in
			mu.Unlock()
		})
	}
	wg.Wait()
	nr.exported.open()
	errs := make([]error, len(pkgs))
	for i, p := range pkgs {
		if _, done := failedHere[p]; done {
			continue
		}
		switch {
		case native[i] == nil:
			errs[i] = errNotNative
			continue
		case failed[group[i]] != nil:
			errs[i] = failed[group[i]]
			continue
		}
		nr.gate <- struct{}{}
		wg.Go(func() {
			defer func() { <-nr.gate }()
			errs[i] = buildNative(ctx, dst, *native[i], env, ins[group[i]], resolved[group[i]], nr.objs)
		})
	}
	wg.Wait()
	for _, b := range resolved {
		b.Close()
	}
	var left []*load.Package
	var why []string
	for i, p := range pkgs {
		if _, done := failedHere[p]; done || errs[i] == nil {
			continue
		}
		if ce, ok := errors.AsType[*build.CompileError](errs[i]); ok && ce.Desc != "" && strings.TrimSpace(ce.Output) != "" {
			msg := goCompileMessage(ce, p.Dir, nr.cwd)
			nr.fails.put(p.ImportPath, msg, false)
			failedHere[p] = msg
			continue
		}
		if te, ok := errors.AsType[*build.TestFileError](errs[i]); ok && nr.fails != nil {
			pos := te.Pos
			pos.Filename = shortPath(nr.cwd, pos.Filename)
			msg := "# " + p.ImportPath + "\n" + pos.String() + ": " + te.Msg
			nr.fails.put(p.ImportPath, msg, true)
			failedHere[p] = msg
			continue
		}
		left, why = append(left, p), append(why, p.ImportPath+": "+fallbackReason(errs[i]))
	}
	return left, why, failedHere
}

func resolveBatch(ctx context.Context, env []string, in build.Instrument, members []build.Package, nr nativeRun) (*build.Batch, build.Instrument, error) {
	if nr.scheduled {
		b, err := build.ResolveScheduled(ctx, members[0].Dir, env, in, members, nr.objs)
		if err == nil {
			in.NoDWARF = len(in.Ldflags) > 0
			return b, in, nil
		}
		if !errors.Is(err, build.ErrUnsupported) {
			return nil, in, err
		}
		debug.Event("test.build", "scheduled", err.Error())
	}
	b, err := build.Resolve(ctx, members[0].Dir, env, in, members)
	return b, in, err
}

func goCompileMessage(ce *build.CompileError, pkgDir, cwd string) string {
	out := ce.Output
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	if ce.Work != "" {
		out = replacePrefix(out, ce.Work, "$WORK")
	}
	for dir := pkgDir; ; {
		if rel := shortPath(cwd, dir); rel != dir {
			out = replacePrefix(out, dir, rel)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "# " + ce.Desc + "\n" + strings.TrimSuffix(out, "\n")
}

func replacePrefix(s, old, repl string) string {
	if !strings.Contains(s, old) {
		return s
	}
	s = strings.ReplaceAll(s, " "+old, " "+repl)
	s = strings.ReplaceAll(s, "\n"+old, "\n"+repl)
	s = strings.ReplaceAll(s, "\n\t"+old, "\n\t"+repl)
	if strings.HasPrefix(s, old) {
		s = repl + s[len(old):]
	}
	return s
}

func shortPath(cwd, path string) string {
	if rel, err := filepath.Rel(cwd, path); err == nil && len(rel) < len(path) && sameFile(filepath.Join(cwd, rel), path) {
		return rel
	}
	return path
}

func sameFile(a, b string) bool {
	fa, errA := os.Stat(a)
	fb, errB := os.Stat(b)
	if errA != nil || errB != nil {
		return os.IsNotExist(errA) && os.IsNotExist(errB)
	}
	return os.SameFile(fa, fb)
}

var errNotNative = errors.New("not a module package that loaded cleanly")

func fallbackReason(err error) string {
	var ce *build.CompileError
	switch {
	case errors.Is(err, build.ErrUnsupported) || errors.Is(err, errNotNative):
		return err.Error()
	case errors.As(err, &ce):
		return "compile error: " + err.Error()
	}
	return "native build error: " + err.Error()
}

func nativePackage(p *load.Package) (build.Package, bool) {
	if p.Module == nil || p.Err != nil {
		return build.Package{}, false
	}
	return build.Package{
		ImportPath: p.ImportPath, Dir: p.Dir, ModulePath: p.Module.Path, GoVersion: p.Module.GoVersion, ModuleVersion: p.Module.Version,
		GoFiles: p.GoFiles, TestGoFiles: p.TestGoFiles, XTestGoFiles: p.XTestGoFiles,
		SFiles: p.SFiles, SysoFiles: p.SysoFiles, CgoFiles: p.CgoFiles,
	}, true
}

func buildNative(ctx context.Context, dst string, p build.Package, env []string, in build.Instrument, b *build.Batch, objs *build.Objects) error {
	work, err := os.MkdirTemp(dst, ".native-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	bin := filepath.Join(work, execName(p.ImportPath)+".test")
	req := build.Request{Package: p, Binary: bin, Work: filepath.Join(work, "w"), Env: env, Instrument: in, Batch: b, Objects: objs}
	if err := build.Build(ctx, req); err != nil {
		return err
	}
	return os.Rename(bin, filepath.Join(dst, execName(p.ImportPath)+".test"))
}
