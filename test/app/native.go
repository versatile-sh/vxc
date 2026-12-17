package app

import (
	"cmp"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
	"github.com/versatile-sh/vxc/test/recovery"
)

func (o options) vetCache() string {
	return o.sharedCache("VXTEST_VET_CACHE", "vet")
}

func (o options) vetFactCache() string {
	return o.sharedCache("VXTEST_VETFACT_CACHE", "vetfacts")
}

func (o options) objects() *build.Objects {
	if o.cache == "" {
		return nil
	}
	objs := build.NewObjects(o.sharedCache("VXTEST_OBJECT_CACHE", "obj"), time.Now)
	objs.Storing = o.room.add
	return objs
}

func (o options) sharedCache(override, name string) string {
	if d := o.env.get(override); d != "" {
		return d
	}
	if o.cache != "" && o.goCache != "" && o.goCache != "off" {
		d := filepath.Join(o.goCache, "vxtest", name)
		if os.MkdirAll(d, 0o750) == nil {
			return d
		}
	}
	if o.cache == "" {
		return ""
	}
	return filepath.Join(o.cache, name)
}

type nativeShare struct {
	ld     loaded
	groups map[string][]build.Package
	bare   map[string][]build.Package
	mu     sync.Mutex
	runs   map[string]*shareRun
	sealed chan struct{}
	sealIt sync.Once
	plain  sync.Map
	broken map[string]bool
}

type shareRun struct {
	byGo  bool
	once  sync.Once
	batch *build.Batch
	err   error
}

func newNativeShare(ld loaded) *nativeShare {
	return &nativeShare{ld: ld, groups: map[string][]build.Package{}, bare: map[string][]build.Package{}, runs: map[string]*shareRun{}, sealed: make(chan struct{}), broken: brokenTests(ld)}
}

func brokenTests(ld loaded) map[string]bool {
	out := map[string]bool{}
	if ld.res == nil {
		return out
	}
	for _, p := range ld.res.Packages {
		if p.ForTest != "" && p.Err != nil {
			out[p.ForTest] = true
		}
	}
	return out
}

func (s *nativeShare) seal() {
	if s != nil {
		s.sealIt.Do(func() { close(s.sealed) })
	}
}

func (s *nativeShare) add(pkgs []*load.Package) {
	for _, p := range pkgs {
		if bp, ok := nativePackage(p); ok {
			s.groups[p.Module.Dir] = append(s.groups[p.Module.Dir], bp)
		}
	}
}

func (s *nativeShare) addBare(p *load.Package) {
	if bp, ok := nativePackage(p); ok && len(bp.CgoFiles)+len(bp.SysoFiles) == 0 && !fileExists(filepath.Join(p.Dir, "default.pgo")) {
		s.bare[p.Module.Dir] = append(s.bare[p.Module.Dir], bp)
	}
}

func (s *nativeShare) clean(ctx context.Context, dir string, o options, rf goFlags, ldflags []string) map[string]bool {
	<-s.sealed
	out := map[string]bool{}
	in, ok := nativeRequest(ctx, dir, o, rf, ldflags, rf.cmdPkgs)
	if !ok || in.Vet != nil && in.Vet.Dir == "" {
		return out
	}
	env, objs := environ(ctx), o.objects()
	var mu sync.Mutex
	var wg sync.WaitGroup
	for module, pkgs := range s.bare {
		wg.Go(func() {
			defer recovery.Catch(ctx)
			b, err := s.resolve(ctx, module, o, objs, env, in)
			if err != nil {
				return
			}
			for _, p := range pkgs {
				if s.leavesToGo(module, p) {
					continue
				}
				wg.Go(func() {
					defer recovery.Catch(ctx)
					err := build.Check(ctx, build.Request{Package: p, Env: env, Batch: b, Objects: objs, Instrument: in})
					if err != nil {
						if debug.Enabled() {
							debug.Event("test.build", p.ImportPath, err.Error())
						}
						return
					}
					mu.Lock()
					out[p.ImportPath] = true
					mu.Unlock()
				})
			}
		})
	}
	wg.Wait()
	return out
}

func (s *nativeShare) resolve(ctx context.Context, dir string, o options, objs *build.Objects, env []string, in build.Instrument) (*build.Batch, error) {
	s.mu.Lock()
	r, ok := s.runs[dir]
	if !ok {
		r = &shareRun{}
		s.runs[dir] = r
	}
	s.mu.Unlock()
	r.once.Do(func() {
		if members, bare := s.groups[dir], s.bare[dir]; len(members)+len(bare) > 0 {
			asked := o
			asked.byGo = func() { r.byGo = true }
			r.batch, r.err = asked.resolveBatch(ctx, objs, env, in, members, bare, s.source(dir, o, in))
		}
	})
	if r.byGo {
		o.listedByGo()
	}
	return r.batch, r.err
}

func (s *nativeShare) source(dir string, o options, in build.Instrument) *build.Source {
	listed := &build.Source{Holds: o.holds.get()}
	if o.build != "scheduled" || s.ld.res == nil || !slices.Equal(in.Tags, s.ld.cfg.Tags) || o.env.get("VXTEST_LOAD_GRAPH") == "off" {
		return listed
	}
	src, err := build.SourceFromLoad(s.ld.res, s.ld.env, s.ld.cfg.Tags, dir)
	if err != nil {
		if debug.Enabled() {
			debug.Event("test.build", "load graph", err.Error())
		}
		return listed
	}
	s.plain.Store(dir, true)
	src.Holds = listed.Holds
	return src
}

func (s *nativeShare) leavesToGo(module string, p build.Package) bool {
	if s != nil {
		if s.broken[p.ImportPath] {
			return true
		}
		if _, ok := s.plain.Load(module); ok {
			return false
		}
	}
	return slices.ContainsFunc(slices.Concat(p.GoFiles, p.TestGoFiles, p.XTestGoFiles), func(f string) bool {
		src, err := os.ReadFile(filepath.Clean(filepath.Join(p.Dir, f)))
		return err == nil && build.HasGoDebug(src)
	})
}

func (s *nativeShare) close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.runs {
		if n := r.batch.FromGo(); n > 0 {
			phase("-", "archives-from-go "+strconv.Itoa(n))
		}
		r.batch.Close()
		if facts, clean := r.batch.VetFromGo(); facts+clean > 0 {
			phase("-", "vets-from-go "+strconv.Itoa(facts)+" "+strconv.Itoa(clean))
		}
	}
}

var errGoChecks = errors.New("its tests have a go:debug line or an import that only go checks")

func leftToGo(pkgs []*load.Package, o options, in build.Instrument) (native, byGo []*load.Package) {
	for _, p := range pkgs {
		bp, ok := nativePackage(p)
		why := errors.New("it is in no module")
		if ok {
			why = in.Refuses(bp)
		}
		if why == nil {
			native = append(native, p)
			continue
		}
		o.patch.Otherwise(p.ImportPath, "go test -c: "+why.Error())
		o.share.Otherwise(p.ImportPath, "go test -c: "+why.Error())
		byGo = append(byGo, p)
	}
	return native, byGo
}

func nativeBuild(ctx context.Context, dst string, pkgs []*load.Package, o options, workers int, in build.Instrument, resolvedAll func()) ([]*load.Package, map[string]error) {
	native := make([]*build.Package, len(pkgs))
	groups := map[string][]build.Package{}
	for i, p := range pkgs {
		if bp, ok := nativePackage(p); ok {
			native[i] = &bp
			groups[p.Module.Dir] = append(groups[p.Module.Dir], bp)
		}
	}
	env := environ(ctx)
	objs := o.objects()
	resolved := map[string]*build.Batch{}
	failed := map[string]error{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	if in.Slots == nil {
		in.Slots = build.NewSlots(workers)
	}
	phase("-", "resolve_start")
	for dir, members := range groups {
		wg.Go(func() {
			defer recovery.Catch(ctx)
			var b *build.Batch
			var err error
			if o.natShare != nil {
				b, err = o.natShare.resolve(ctx, dir, o, objs, env, in)
			} else {
				b, err = o.resolveBatch(ctx, objs, env, in, members, nil, nil)
			}
			mu.Lock()
			resolved[dir], failed[dir] = b, err
			mu.Unlock()
		})
	}
	wg.Wait()
	phase("-", "resolve_end")
	resolvedAll()
	for _, b := range resolved {
		o.share.Prepare(b, o.links)
	}
	for _, b := range resolved {
		o.share.Prepare(b, o.links)
	}
	errs := make([]error, len(pkgs))
	built := make([]bool, len(pkgs))
	for i, p := range pkgs {
		if native[i] == nil || failed[p.Module.Dir] != nil {
			continue
		}
		if o.natShare.leavesToGo(p.Module.Dir, *native[i]) {
			errs[i] = errGoChecks
			continue
		}
		leave := func() {}
		wg.Go(func() {
			defer recovery.Done(ctx, func() { leave() })
			resolved[p.Module.Dir].Await(ctx, p.ImportPath)
			leave = in.Slots.Link(p.ImportPath)
			errs[i] = buildNative(ctx, dst, *native[i], env, resolved[p.Module.Dir], objs, in, o.patch, o.share, leave)
			built[i] = errs[i] == nil
		})
	}
	wg.Wait()
	if o.natShare == nil {
		for _, b := range resolved {
			b.Close()
		}
	}
	var left []*load.Package
	failures := map[string]error{}
	for i, p := range pkgs {
		switch {
		case built[i]:
		case reportable(errs[i]):
			failures[p.ImportPath] = errs[i]
		default:
			left = append(left, p)
			why := errors.New("it is in no module")
			if native[i] != nil {
				why = cmp.Or(errs[i], failed[p.Module.Dir], why)
			}
			o.patch.Otherwise(p.ImportPath, "go test -c: "+why.Error())
			o.share.Otherwise(p.ImportPath, "go test -c: "+why.Error())
		}
	}
	return left, failures
}

func reportable(err error) bool {
	if ce, ok := errors.AsType[*build.CompileError](err); ok {
		return ce.Tool == "compile" || ce.Tool == "parse"
	}
	return false
}

func (o options) resolveBatch(ctx context.Context, objs *build.Objects, env []string, in build.Instrument, members, bare []build.Package, src *build.Source) (*build.Batch, error) {
	if src == nil || src.Graph == nil {
		o.listedByGo()
	}
	if o.build == "scheduled" {
		all := slices.Concat(members, bare)
		b, err := build.ResolveScheduledFrom(ctx, all[0].Dir, env, in, all, objs, src)
		if err == nil || !errors.Is(err, build.ErrUnsupported) || len(members) == 0 {
			return b, err
		}
		if debug.Enabled() {
			debug.Event("test.build", "scheduled", err.Error())
		}
	}
	o.listedByGo()
	return build.Resolve(ctx, members[0].Dir, env, in, members)
}

func (o options) listedByGo() {
	if o.byGo != nil {
		o.byGo()
	}
}

func nativePackage(p *load.Package) (build.Package, bool) {
	if p.Module == nil || p.Err != nil {
		return build.Package{}, false
	}
	return build.Package{
		ImportPath: p.ImportPath, Dir: p.Dir, ModulePath: p.Module.Path, GoVersion: cmp.Or(p.Module.GoVersion, "1.16"), ModuleVersion: p.Module.Version,
		GoFiles: p.GoFiles, TestGoFiles: p.TestGoFiles, XTestGoFiles: p.XTestGoFiles,
		SFiles: p.SFiles, SysoFiles: p.SysoFiles, CgoFiles: p.CgoFiles,
	}, true
}

func buildNative(ctx context.Context, dst string, p build.Package, env []string, b *build.Batch, objs *build.Objects, in build.Instrument, patch *build.PatchLinks, share *build.SharedLinks, linked func()) error {
	work, err := os.MkdirTemp(dst, ".native-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	bin := filepath.Join(work, execName(p.ImportPath)+".test")
	req := build.Request{Package: p, Binary: bin, Work: filepath.Join(work, "w"), Env: env, Batch: b, Objects: objs, Instrument: in, Patch: patch, Share: share, Linked: linked}
	phase(p.ImportPath, "build_start")
	if err := build.Build(ctx, req); err != nil {
		return err
	}
	phase(p.ImportPath, "build_end")
	return os.Rename(bin, filepath.Join(dst, execName(p.ImportPath)+".test"))
}
