package app

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/kit/proc"
	"github.com/versatile-sh/vxc/test/build"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/cover"
	"github.com/versatile-sh/vxc/test/gitdiff"
	"github.com/versatile-sh/vxc/test/recovery"
	"github.com/versatile-sh/vxc/test/resultcache"
	"github.com/versatile-sh/vxc/test/spawntrace"
	"github.com/versatile-sh/vxc/test/telemetry"
	"github.com/versatile-sh/vxc/test/trace"
)

const maxLinkBatches = 3

var goBuild sync.Mutex

func runGoBuild(cmd *exec.Cmd) error {
	goBuild.Lock()
	defer goBuild.Unlock()
	var release func()
	if err := build.Below(cmd, func() (err error) {
		release, err = proc.Start(cmd)
		return err
	}); err != nil {
		return err
	}
	defer release()
	return cmd.Wait()
}

type outcome struct {
	output  []byte
	summary string
	failed  bool
	stored  bool
	quiet   bool
	cached  bool
	split   bool
	died    bool
	events  []byte
	exit    string

	cutFailed []string
}

var buildFormat = build.Format

var saltEnv = []string{"GOVERSION", "GOROOT", "GOOS", "GOARCH", "GOAMD64", "GOARM", "GOARM64", "GO386", "GOPPC64", "GOMIPS", "GOMIPS64", "GORISCV64", "GOWASM",
	"GOEXPERIMENT", "GOFLAGS", "GOFIPS140", "GOTOOLCHAIN", "GODEBUG", "GO_EXTLINK_ENABLED", "CGO_ENABLED", "CC", "CXX", "AR", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_FFLAGS", "CGO_LDFLAGS"}

func cachedTest(ctx context.Context, dir string, o options, pkgs []*load.Package, ld loaded, stdout, stderr io.Writer) (code int) {
	rf := flagsFrom(ld.env, o.goFlags)
	rf.workers = o.res.workers(rf.workers, rf.pSet)
	rf.env, rf.goroot = o.testEnv(rf.workers), ld.env["GOROOT"]
	rf.split = o.split
	rf.cmdPkgs = importPaths(ld.universe)
	rf.runs = o.runs
	rf.keepEvents = o.rep != nil
	rf.brief = o.briefReplay
	if !rf.cacheable {
		fmt.Fprintln(stderr, "vxtest: warning: a go test flag the result cache does not support; running go test without it")
		return goTest(ctx, dir, o, importPaths(pkgs), stdout, stderr)
	}
	if why := wrapped(envFrom(ctx), ld.env); why != "" {
		fmt.Fprintf(stderr, "vxtest: warning: %s starts the tests; running go test\n", why)
		return goTest(ctx, dir, o, importPaths(pkgs), stdout, stderr)
	}
	if rf.cover.on {
		if hasBare(pkgs) {
			fmt.Fprintln(stderr, "vxtest: warning: coverage of a package without test files is not native yet; running go test")
			return goTest(ctx, dir, o, importPaths(pkgs), stdout, stderr)
		}
		if len(rf.cover.patterns) > 0 {
			fmt.Fprintln(stderr, "vxtest: warning: -coverpkg counts over all packages of one go command; running go test")
			return goTest(ctx, dir, o, importPaths(pkgs), stdout, stderr)
		}
		cov, err := startCover(ctx, dir, &rf, ld, pkgs)
		if err != nil {
			fmt.Fprintln(stderr, "vxtest: warning:", err, "; running go test")
			return goTest(ctx, dir, o, importPaths(pkgs), stdout, stderr)
		}
		defer func() {
			if err := cov.close(); err != nil {
				fmt.Fprintln(stderr, "vxtest:", err)
			}
			if cov.failed.Load() && code == 0 {
				code = 1
			}
		}()
		rf.cover.run = cov
	}
	if rf.extra.fuzz != "" && len(pkgs) > 1 {
		fmt.Fprintln(stderr, "cannot use -fuzz flag with multiple packages")
		return 1
	}
	if len(rf.extra.profiles) > 0 {
		if len(pkgs) > 1 {
			fmt.Fprintf(stderr, "cannot use %s flag with multiple packages\n", profileFlag(rf.extra.profiles))
			return 1
		}
		rf.extra.cwd, rf.extra.outdir = dir, outputDir(dir, rf)
		rf.test = append(rf.test, "-test.outputdir="+rf.extra.outdir)
	}
	if rf.extra.fuzz != "" {
		if len(pkgs) == 0 || o.build == "go" {
			fmt.Fprintln(stderr, "vxtest: warning: -fuzz runs natively only for one package with -build native; running go test")
			return goTest(ctx, dir, o, importPaths(pkgs), stdout, stderr)
		}
		rf.test = append(rf.test, "-test.fuzzcachedir="+filepath.Join(ld.env["GOCACHE"], "fuzz", pkgs[0].ImportPath))
	}
	store := o.results(ld)
	if o.patch != nil {
		o.patch.Recent = lastEdits(ld.res.Packages)
	}
	if why := o.patch.Open(o.linksDir(ld.env["GOCACHE"])); why != "" {
		fmt.Fprintln(stderr, "vxtest: warning:", why)
	}
	store.Store = o.patch.Results(store.Store)
	store.Ignored = sync.OnceValues(func() (string, bool) {
		sum, ok, err := gitdiff.Ignored(ctx, o.root, ignoredLimit, o.cacheRoot(), o.cache, ld.env["GOCACHE"], ld.env["GOMODCACHE"])
		return sum, ok && err == nil
	})
	o.room = o.binaries(ld.env["GOCACHE"]).room(keptBytes)
	if links := o.linksDir(ld.env["GOCACHE"]); o.room != nil && links != "" {
		o.room.elsewhere = func() int64 { return build.SavedLinkBytes(links) }
	}
	defer o.room.end()
	keys, links := resultKeys(ctx, rf, ld, pkgs)
	ld.plain = maps.Clone(keys)
	if rf.split != 0 {
		rf.wholeKeys = make(map[string]cache.Key, len(keys))
		for p, k := range keys {
			rf.wholeKeys[p] = wholeKey(k)
		}
	}
	spawners := resultcache.Spawners(ld.res.Packages)
	spawns, sp := map[string]bool{}, tracing{keys: map[string]cache.Key{}, roots: traceRoots(o.root)}
	if !rf.fresh {
		spawns, sp = treeKeyed(ctx, dir, o, keys, ld, without(spawners, inertPackages(o, ld.env["GOCACHE"], spawners, links)))
	}
	var ui *tui
	if useTUI(o, rf, stdout, stderr, o.env.get, fileIsTTY) {
		ui = startTUI(stderr.(*os.File), o, len(pkgs), len(ld.universe), cost.Open(o.cache, o.root), importPaths(pkgs))
		defer ui.stop()
		stdout, stderr = ui.wrap(stdout), ui.wrap(stderr)
		o.ui = ui
	}
	pr := &printer{w: stdout, rf: rf, pkgs: pkgs, outs: make([]outcome, len(pkgs)), ready: make([]bool, len(pkgs)), order: printOrder(ld, pkgs), rec: o.rec, ui: ui, tel: o.rep}
	book := sync.OnceValue(o.costBook)
	hits := make([]outcome, len(pkgs))
	found := make([]bool, len(pkgs))
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, p := range pkgs {
		if k, ok := keys[p.ImportPath]; ok && !rf.fresh && !spawns[p.ImportPath] && o.runs[p.ImportPath] == "" {
			slots <- struct{}{}
			wg.Go(func() {
				defer recovery.Done(ctx, func() { <-slots })
				tk, traced := sp.keys[p.ImportPath]
				found[i] = traced && hit(store, tk, p, rf, &hits[i]) || sp.whole.hit(store, book, p, rf, &hits[i]) || hit(store, k, p, rf, &hits[i]) || rf.split != 0 && hit(store, splitKey(k), p, rf, &hits[i])
			})
		}
	}
	wg.Wait()
	at := map[*load.Package]int{}
	var missed []*load.Package
	var bare []int
	for i, p := range pkgs {
		if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 && ld.failure(p) == nil {
			bare = append(bare, i)
		}
	}
	o.goCache = ld.env["GOCACHE"]
	verdicts, mains := o.bareKeys(ctx, rf, ld, pkgs, bare)
	keep := func(clean []int) { keepBare(ctx, store, ld, pkgs, clean, verdicts, mains, stderr) }
	bare = slices.DeleteFunc(bare, func(i int) bool {
		k, ok := verdicts[pkgs[i].ImportPath]
		if !ok {
			return false
		}
		if _, err := store.Get(k, false); err != nil {
			return false
		}
		pr.done(i, noTestFiles(pkgs[i].ImportPath, rf.json))
		return true
	})
	o.slots = build.NewSlots(o.res.builders(rf.workers, rf.pSet))
	if o.build == "scheduled" && len(bare) > 0 {
		o.natShare = newNativeShare(ld)
		defer o.natShare.close()
		for _, i := range bare {
			o.natShare.addBare(pkgs[i])
		}
	}
	o.bare = o.bareBeside(pkgs, bare)
	bareFailed := make(chan bool, 1)
	bareFlags := rf
	bareStart := make(chan struct{})
	buildsDone := sync.OnceFunc(func() { close(bareStart) })
	defer buildsDone()
	bareResult := true
	go func() {
		defer recovery.Done(ctx, func() { bareFailed <- bareResult })
		var clean, left []int
		var checked map[string]bool
		if bareSeam != nil {
			bareSeam(nil)
		}
		if o.natShare != nil {
			checked = o.natShare.clean(ctx, dir, o, bareFlags, o.stripped(ld.env["GOFLAGS"]))
		}
		for _, i := range bare {
			if checked[pkgs[i].ImportPath] {
				clean = append(clean, i)
				pr.done(i, noTestFiles(pkgs[i].ImportPath, rf.json))
			} else {
				left = append(left, i)
			}
		}
		keep(clean)
		<-bareStart
		var byGo []int
		left = slices.DeleteFunc(left, func(i int) bool {
			if !o.bare.holds(pkgs[i].ImportPath) {
				return false
			}
			byGo = append(byGo, i)
			pr.done(i, noTestFiles(pkgs[i].ImportPath, rf.json))
			return true
		})
		keep(byGo)
		bareResult, byGo = runBare(ctx, dir, o, bareFlags, pkgs, left, pr, stderr)
		keep(byGo)
	}()
	for i, p := range pkgs {
		r := hits[i]
		switch {
		case len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 && ld.failure(p) != nil:
			r = setupFailed(dir, p, rf.json, stderr)
		case len(p.TestGoFiles)+len(p.XTestGoFiles) == 0:
			continue
		case found[i]:
			o.tr.Add(trace.Test, p.ImportPath, 0, 0, true)
		default:
			at[p] = i
			missed = append(missed, p)
			continue
		}
		pr.done(i, r)
	}
	failed := false
	if len(missed) == 0 {
		o.natShare.seal()
		buildsDone()
	}
	if len(missed) > 0 {
		rf.conv = pickConverter(ctx, o.cacheRoot(), ld.env)
		done := func(p *load.Package, r outcome) { pr.done(at[p], r) }
		buildFailed, err := runMissed(ctx, dir, o, ld, store, book(), keys, recordKeys(ctx, rf, ld, missed), links, spawners, spawns, sp, missed, rf, o.stripped(ld.env["GOFLAGS"]), done, buildsDone, pr, stderr)
		o.natShare.seal()
		if err != nil {
			fmt.Fprintln(stderr, "vxtest:", err)
			<-bareFailed
			return 2
		}
		failed = buildFailed
	}
	failed = <-bareFailed || failed
	if pr.failed && !failed && !rf.json && rf.extra.fuzz == "" {
		fmt.Fprintln(stdout, "FAIL")
	}
	if failed || pr.failed || pr.untold {
		return 1
	}
	return 0
}

type printer struct {
	mu     sync.Mutex
	w      io.Writer
	rf     goFlags
	pkgs   []*load.Package
	outs   []outcome
	ready  []bool
	order  []int
	next   int
	failed bool
	untold bool
	rec    *recorder
	ui     *tui
	tel    *telemetry.Collector
}

func printOrder(ld loaded, pkgs []*load.Package) []int {
	var loaded, rest []int
	for i, p := range pkgs {
		if ld.failure(p) != nil {
			loaded = append(loaded, i)
		} else {
			rest = append(rest, i)
		}
	}
	return append(loaded, rest...)
}

func (p *printer) done(i int, r outcome) {
	p.rec.outcome(r)
	p.ui.finish(p.pkgs[i].ImportPath, r)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.outs[i], p.ready[i] = r, true
	p.record(i, r)
	for ; p.next < len(p.order) && p.ready[p.order[p.next]]; p.next++ {
		r := p.outs[p.order[p.next]]
		if r.summary == "" {
			p.untold = p.untold || r.failed
			continue
		}
		p.failed = p.failed || r.failed
		report(p.w, r, p.rf)
	}
}

func (r outcome) stream() []byte {
	if len(r.output) > 0 {
		return r.output
	}
	return r.events
}

func (p *printer) record(i int, r outcome) {
	p.tel.AddResult(p.pkgs[i].ImportPath, r.stream(), r.failed, strings.HasPrefix(r.summary, "?   "), r.cached)
}

func (p *printer) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.w.Write(b)
}

func treeKeyed(ctx context.Context, dir string, o options, keys map[string]cache.Key, ld loaded, spawns map[string]bool) (map[string]bool, tracing) {
	traceOff := getenv(ctx, "VXTEST_SPAWNTRACE") == "off"
	sp := tracing{keys: map[string]cache.Key{}, roots: traceRoots(o.root)}
	if len(spawns) == 0 {
		return spawns, sp
	}
	outside := modulesOutside(o.root, ld.universe)
	if sp.roots = append(sp.roots, outside...); len(outside) > 0 {
		return tracedOnly(keys, o, spawns, sp, traceOff)
	}
	own := maps.Clone(keys)
	tree, err := gitdiff.Snapshot(ctx, dir)
	if err != nil {
		left, sp := tracedOnly(keys, o, spawns, sp, traceOff)
		sp.whole = newWholeTree(getenv(ctx, "VXTEST_SPAWNTRACE"), o, ld, own, sp.keys)
		return left, sp
	}
	ix := cover.New(tree, ld.res.Packages)
	sp.tree = map[string]bool{}
	left := map[string]bool{}
	for p := range spawns {
		k, ok := keys[p]
		if !ok || o.runs[p] != "" {
			left[p] = true
			continue
		}
		if !traceOff {
			sp.keys[p] = resultcache.TracedKey(k)
		}
		keys[p], sp.tree[p] = resultcache.TreeKey(k, ix.Key(p)), true
	}
	sp.whole = newWholeTree(getenv(ctx, "VXTEST_SPAWNTRACE"), o, ld, own, sp.keys)
	return left, sp
}

func tracedOnly(keys map[string]cache.Key, o options, spawns map[string]bool, sp tracing, traceOff bool) (map[string]bool, tracing) {
	if traceOff {
		return spawns, sp
	}
	left := map[string]bool{}
	nonce := rand.Text()
	for p := range spawns {
		k, ok := keys[p]
		if !ok || o.runs[p] != "" {
			left[p] = true
			continue
		}
		sp.keys[p] = resultcache.TracedKey(k)
		keys[p] = resultcache.TreeKey(k, "untracked-tree:"+nonce)
	}
	return left, sp
}

func resultKeys(ctx context.Context, rf goFlags, ld loaded, pkgs []*load.Package) (map[string]cache.Key, map[string]cache.Key) {
	return sourceKeys(ctx, rf, ld, pkgs, true)
}

func recordKeys(ctx context.Context, rf goFlags, ld loaded, pkgs []*load.Package) map[string]cache.Key {
	keys, _ := sourceKeys(ctx, rf, ld, pkgs, false)
	return keys
}

func compilerIdentity(cc, dir string, environ []string) string {
	e := environment{vars: environ, scoped: true}
	words := strings.Fields(cc)
	if len(words) == 0 {
		return "none"
	}
	var out []string
	for _, w := range words {
		target := w
		if strings.ContainsRune(w, filepath.Separator) && !filepath.IsAbs(w) {
			target = filepath.Join(dir, w)
		}
		path, err := e.lookPath(target)
		if err != nil {
			out = append(out, w)
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			out = append(out, w+" unreadable "+path)
			continue
		}
		out = append(out, fmt.Sprintf("%s %s %d %d", w, path, info.Size(), info.ModTime().UnixNano()))
	}
	return strings.Join(out, "; ")
}

var compilerDebugEnv = []string{"GOCLOBBERDEADHASH", "GOSSAFUNC", "GOSSADIR", "GOCOMPILEDEBUG"}

var cgoToolchainEnv = []string{"CPATH", "C_INCLUDE_PATH", "CPLUS_INCLUDE_PATH", "LIBRARY_PATH", "SDKROOT", "PKG_CONFIG", "PKG_CONFIG_PATH", "PKG_CONFIG_LIBDIR"}

func cgoToolchainSalt(env map[string]string, dir string, environ []string) []string {
	salt := []string{"cc=" + compilerIdentity(env["CC"], dir, environ), "cxx=" + compilerIdentity(env["CXX"], dir, environ)}
	for _, kv := range environ {
		if name, _, _ := strings.Cut(kv, "="); slices.Contains(cgoToolchainEnv, name) || strings.HasPrefix(name, "CGO_") || strings.HasPrefix(name, "PKG_CONFIG") {
			salt = append(salt, "env:"+kv)
		}
	}
	for _, name := range build.CgoSettings() {
		if v := env[name]; v != "" {
			salt = append(salt, name+"="+v)
		}
	}
	slices.Sort(salt[2:])
	return salt
}

func sourceKeys(ctx context.Context, rf goFlags, ld loaded, pkgs []*load.Package, verdicts bool) (map[string]cache.Key, map[string]cache.Key) {
	return mainKeys(ctx, rf, ld, testMains(ld.res.Packages, pkgs), verdicts)
}

var bareSeam func(clean []*load.Package)

func keepBare(ctx context.Context, store resultcache.Results, ld loaded, pkgs []*load.Package, clean []int, verdicts map[string]cache.Key, mains []*load.Package, stderr io.Writer) {
	if len(clean) == 0 {
		return
	}
	checked, now := make([]*load.Package, len(clean)), time.Now()
	for n, i := range clean {
		checked[n] = pkgs[i]
	}
	if bareSeam != nil {
		bareSeam(checked)
	}
	sources := newSteady(ld.hashes, []func([]*load.Package) []*load.Package{ld.hashes.Moved, ld.res.Moved}, mains, checked, now)
	sources.byGo.Store(true)
	sources.finish(ctx)
	for _, p := range checked {
		k, ok := verdicts[p.ImportPath]
		if !ok {
			continue
		}
		sources.hold(p, true, now).store(func() {
			if err := store.Put(k, nil, resultcache.Result{Package: p.ImportPath, NoTests: true}); err != nil {
				fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
			}
		})
	}
}

func (o options) bareKeys(ctx context.Context, rf goFlags, ld loaded, pkgs []*load.Package, bare []int) (map[string]cache.Key, []*load.Package) {
	if len(bare) == 0 {
		return nil, nil
	}
	mains := make([]*load.Package, len(bare))
	for n, i := range bare {
		mains[n] = &load.Package{ImportPath: pkgs[i].ImportPath + ".test", GoFiles: []string{"_testmain.go"}, Imported: []*load.Package{pkgs[i]}}
	}
	_, built := mainKeys(ctx, rf, ld, mains, true)
	for p, k := range built {
		built[p] = resultcache.ArgsKey(k, []string{"built and vetted, no test files", "engine=" + o.bareVetEngine(), "build=" + o.build})
	}
	return built, mains
}

func mainKeys(ctx context.Context, rf goFlags, ld loaded, mains []*load.Package, verdicts bool) (map[string]cache.Key, map[string]cache.Key) {
	salt := append(rf.build(), rf.coverSalt()...)
	salt = append(salt, "build-format="+buildFormat, "tool-tags="+ld.env[load.ToolTags])
	if ld.debug {
		salt = append(salt, "debug=1")
	}
	if verdicts {
		salt = append(salt, "vet="+ld.vet)
	}
	for _, k := range saltEnv {
		v := ld.env[k]
		if k == "GOFLAGS" {
			v = linkGoFlags(v)
		}
		salt = append(salt, k+"="+v)
	}
	for _, kv := range ld.environ {
		if name, _, _ := strings.Cut(kv, "="); slices.Contains(compilerDebugEnv, name) {
			salt = append(salt, "env:"+kv)
		}
	}
	if w := ld.env["GOWORK"]; w != "" && w != "off" {
		if ld.hashes != nil {
			ld.hashes.Note(w)
		}
		b, _ := os.ReadFile(w)
		salt = append(salt, "go.work="+string(b))
	}
	if slices.ContainsFunc(ld.res.Packages, func(p *load.Package) bool { return p.Cgo && !p.Standard }) {
		salt = append(salt, cgoToolchainSalt(ld.env, ld.dir, ld.environ)...)
	}
	var cc []string
	if slices.ContainsFunc(ld.res.Packages, ld.ownC) {
		cc = ld.compilers.versions(ctx, ld)
		salt = append(salt, cc...)
	}
	src := resultcache.Sources{ModCache: ld.env["GOMODCACHE"], Salt: salt, LDFlags: ld.env["CGO_LDFLAGS"], CFlags: cgoWords(ld, cc), GoMod: verdicts, Files: ld.hashes}
	shared, placed := src.KeysIn(mains)
	keys := map[string]cache.Key{}
	for p, k := range shared {
		keys[p] = resultcache.ArgsKey(k, rf.keyArgs())
	}
	if trimmed(ld.env["GOFLAGS"]) {
		return keys, shared
	}
	if verdicts {
		for p := range resultcache.TellsPlaceIn(mains, ld.hashes) {
			if k, ok := placed[p]; ok {
				keys[p] = resultcache.ArgsKey(k, rf.keyArgs())
			}
		}
	}
	return keys, placed
}

func trimmed(goflags string) bool {
	on := false
	for _, f := range strings.Fields(goflags) {
		if name, val, _ := strings.Cut(strings.TrimLeft(f, "-"), "="); name == "trimpath" {
			v, ok := boolValue(val)
			on = v && ok
		}
	}
	return on
}

func testMains(all, selected []*load.Package) []*load.Package {
	want := map[string]bool{}
	for _, p := range selected {
		want[p.ImportPath+".test"] = true
	}
	var out []*load.Package
	for _, p := range all {
		if want[p.ImportPath] {
			out = append(out, p)
		}
	}
	return out
}

func hit(store resultcache.Results, k cache.Key, p *load.Package, rf goFlags, out *outcome) bool {
	full := rf.json || rf.verbose
	covered := rf.cover.run != nil
	r, err := store.Get(k, full || rf.keepEvents || covered)
	if err != nil || covered && !rf.cover.run.replay(store, p, r) {
		return false
	}
	*out = outcome{summary: "ok  \t" + p.ImportPath + "\t(cached)", stored: true, cached: true}
	if covered {
		out.summary += coverageNote(r.Output)
	}
	if rf.keepEvents {
		out.events = r.Output
	}
	if r.NoTests {
		out.summary += noTestsNote
	}
	if full {
		out.output = cachedEvents(r.Output, p.ImportPath)
		if rf.brief && !rf.verbose && !rf.extra.bench {
			out.output = briefEvents(out.output)
		}
	}
	return true
}

var noRunEvent = []byte(`testing: warning: no tests to run\n"`)

const noTestsNote = " [no tests to run]"

func noRun(output []byte) string {
	if bytes.Contains(output, noRunEvent) {
		return noTestsNote
	}
	return ""
}

func briefEvents(events []byte) []byte {
	said, test := []byte(`"Action":"output"`), []byte(`"Test":"`)
	nameOf := func(line []byte) string {
		_, rest, ok := bytes.Cut(line, test)
		if !ok {
			return ""
		}
		name, _, _ := bytes.Cut(rest, []byte(`"`))
		return string(name)
	}
	skipped := map[string]bool{}
	for line := range bytes.Lines(events) {
		if bytes.Contains(line, []byte(`"Action":"skip"`)) {
			skipped[nameOf(line)] = true
		}
	}
	out := make([]byte, 0, len(events)/4)
	for line := range bytes.Lines(events) {
		if name := nameOf(line); name != "" && !skipped[name] && bytes.Contains(line, said) {
			continue
		}
		out = append(out, line...)
	}
	return out
}

func cachedEvents(output []byte, pkg string) []byte {
	head := []byte(`"Output":"ok  \t` + pkg + `\t`)
	i := bytes.Index(output, head)
	if i < 0 {
		return output
	}
	from := i + len(head)
	n := bytes.IndexAny(output[from:], " \\")
	if n < 0 {
		return output
	}
	return slices.Concat(output[:from], []byte("(cached)"), output[from+n:])
}

func settleBatch(ctx context.Context, dir string, o options, rf goFlags, ldflags []string, dst string, names map[string]*load.Package, at map[*load.Package]int, failedBuilds, shownOwners *sync.Map, runErr error, batchErr string, send func(*load.Package, string), handed func(*load.Package) bool, done func(*load.Package, outcome), stderr io.Writer) {
	var rest []*load.Package
	for _, p := range slices.SortedFunc(maps.Values(names), func(a, b *load.Package) int { return at[a] - at[b] }) {
		name := execName(p.ImportPath) + ".test"
		if v, bad := failedBuilds.Load(p.ImportPath); bad {
			done(p, buildFailure(dir, p, v.(error), shownOwners, rf.json, stderr))
			continue
		}
		if _, err := os.Stat(filepath.Join(dst, name)); runErr == nil || err == nil || handed(p) {
			send(p, dst)
			continue
		}
		rest = append(rest, p)
	}
	slices.SortFunc(rest, func(a, b *load.Package) int { return at[a] - at[b] })
	var unbuilt []*load.Package
	recovered := false
	known := parseBrokenBuild(batchErr)
	for _, p := range rest {
		if known.breaks(p) {
			if r, ok := known.outcome(p, rf.json, stderr); ok {
				done(p, r)
				continue
			}
			unbuilt = append(unbuilt, p)
			continue
		}
		one := filepath.Join(dst, "r"+strconv.Itoa(at[p]))
		if os.MkdirAll(one, 0o750) == nil {
			_, _ = compileTests(ctx, dir, o, rf, ldflags, one, []*load.Package{p}, nil, nil, false)
			if fileExists(filepath.Join(one, execName(p.ImportPath)+".test")) {
				send(p, one)
				recovered = true
				continue
			}
		}
		unbuilt = append(unbuilt, p)
	}
	if recovered && batchErr != "" {
		fmt.Fprintln(stderr, "vxtest: warning: go test -c:", batchErr)
	}
	if len(unbuilt) > 0 {
		for i, r := range goTestOutcomes(ctx, dir, o, unbuilt, rf.json, stderr) {
			done(unbuilt[i], r)
		}
	}
}

func linksUnlessFuzzing(rf goFlags, links map[string]cache.Key) map[string]cache.Key {
	if rf.extra.fuzz != "" {
		return nil
	}
	return links
}

func phaseAll(pkgs []*load.Package, what string) {
	for _, p := range pkgs {
		phase(p.ImportPath, what)
	}
}

func (o options) watchBuilt(kept binaries) {
	if o.patch != nil && kept != "" {
		o.patch.Built = func(pkg string) bool { return len(versions(kept.dir(pkg), "")) > 0 }
	}
}

func (o options) takeKept(kept binaries, p *load.Package, links map[string]cache.Key, b string) bool {
	k, ok := links[p.ImportPath]
	if !ok {
		return false
	}
	if !kept.take(p.ImportPath, k, b) && !o.takeUnproved(p.ImportPath, k, b) {
		return false
	}
	o.tr.Add(trace.Link, p.ImportPath, 0, 0, true)
	o.patch.Otherwise(p.ImportPath, "no link: the kept test binary is the right one")
	return true
}

func runMissed(ctx context.Context, dir string, o options, ld loaded, store resultcache.Results, book *cost.Book, keys, recs, links map[string]cache.Key, spawners, spawns map[string]bool, sp tracing, missed []*load.Package, rf goFlags, ldflags []string, done func(*load.Package, outcome), buildsDone func(), out io.Writer, stderr io.Writer) (bool, error) {
	defer buildsDone()
	links = linksUnlessFuzzing(rf, links)
	kept := o.binaries(ld.env["GOCACHE"])
	o.watchBuilt(kept)
	anchored := sync.OnceValue(func() anchors {
		return newAnchors(reachable(testMains(ld.res.Packages, missed)), openAnchorStore(ld.cacheDir, buildID()))
	})
	bins, drop, err := kept.scratch(o.env)
	if err != nil {
		return false, err
	}
	defer drop()
	bin := make([]string, len(missed))
	phaseAll(missed, "planned")
	ready := make(chan int, len(missed))
	at := map[*load.Package]int{}
	var link []*load.Package
	for i, p := range missed {
		b := filepath.Join(bins, "kept", strconv.Itoa(i), execName(p.ImportPath)+".test")
		if o.takeKept(kept, p, links, b) {
			bin[i] = b
			ready <- i
			continue
		}
		at[p] = i
		link = append(link, p)
	}
	vg := startGoVet(ctx, dir, o, rf, ldflags, link)
	if o.build != "go" {
		if o.natShare == nil {
			o.natShare = newNativeShare(ld)
			defer o.natShare.close()
		}
		o.natShare.add(link)
		o.natShare.seal()
	}
	spec := o.spec.claim(ld.universe, missed, link, rf, ldflags, vg.covers(link))
	sortLinks(link, book, o.res.builders(rf.workers, rf.pSet), o.build == "scheduled")
	o.slots.Rank(importPaths(link))
	sources := newSteady(ld.hashes, []func([]*load.Package) []*load.Package{ld.hashes.Moved, ld.res.Moved}, ld.res.Packages, link, time.Now())
	o.byGo = func() { sources.byGo.Store(true) }
	if spec != nil {
		o.byGo()
		sources.builtFrom(o.startAt)
	}
	vetFirst, linkFirst := vg.failedBefore(store, links, link, spec == nil)
	var failed atomic.Bool
	var failedBuilds, shownOwners sync.Map
	o.links = len(link)
	go func() {
		defer recovery.Done(ctx, func() { close(ready) })
		var wg sync.WaitGroup
		parts, atOnce := batches(linkFirst), maxLinkBatches
		if o.build == "scheduled" {
			atOnce = max(1, len(parts))
		}
		gate := make(chan struct{}, atOnce)
		start := func(n int, batch []*load.Package) {
			gate <- struct{}{}
			wg.Go(func() {
				defer recovery.Done(ctx, func() { <-gate })
				dst := spec.target(filepath.Join(bins, strconv.Itoa(n)))
				var mu sync.Mutex
				sent := map[int]bool{}
				var vetOn atomic.Bool
				vetOn.Store(vg.covers(batch))
				send := func(p *load.Package, dst string) {
					if vetOn.Load() && !vg.clean(p) {
						return
					}
					mu.Lock()
					defer mu.Unlock()
					if i := at[p]; !sent[i] {
						sent[i], bin[i] = true, filepath.Join(dst, execName(p.ImportPath)+".test")
						phase(p.ImportPath, "ready")
						ready <- i
					}
				}
				handed := func(p *load.Package) bool {
					mu.Lock()
					defer mu.Unlock()
					return sent[at[p]]
				}
				names := map[string]*load.Package{}
				for _, p := range batch {
					names[execName(p.ImportPath)+".test"] = p
				}
				stop := func() {}
				if os.MkdirAll(dst, 0o750) == nil {
					stop = watchDir(dst, func(name string) {
						if p, ok := names[name]; ok {
							send(p, dst)
						}
					})
				}
				batchErr, runErr := spec.build(func() (string, error) {
					beside := o.bare.take(batch, vetOn.Load())
					text, err := compileTests(ctx, dir, o, rf, ldflags, dst, batch, beside, &failedBuilds, vetOn.Load())
					if err == nil {
						o.bare.clean(beside)
					}
					return text, err
				})
				stop()
				if vetOn.Load() {
					if vg.broken(batch) {
						vetOn.Store(false)
						_ = os.RemoveAll(dst)
						_ = os.MkdirAll(dst, 0o750)
						batchErr, runErr = compileTests(ctx, dir, o, rf, ldflags, dst, batch, nil, &failedBuilds, false)
					} else {
						vg.report(batch, names, rf.json, stderr, done)
						vg.remember(store, links, batch)
					}
				}
				settleBatch(ctx, dir, o, rf, ldflags, dst, names, at, &failedBuilds, &shownOwners, runErr, batchErr, send, handed, done, stderr)
			})
		}
		for n, batch := range parts {
			start(n, batch)
		}
		wg.Wait()
		for n, batch := range batches(vg.reportFailed(vetFirst, rf.json, stderr, done)) {
			start(len(parts)+n, batch)
		}
		wg.Wait()
		sources.finish(ctx)
		buildsDone()
	}()
	holds := make([]*hold, len(missed))
	co := &concurrent{}
	ov := newOverlap(o, rf, importPaths(missed), recs, book)
	cut := planCut(ov, missed, rf, o.res.cpuCount(), !rf.pSet && o.res.procs == 0, passedWhole(store, rf))
	units, jobs, of, groups := splitUnits(ov.jobs, cut.splits, cut.share)
	readyUnits := make(chan int, len(units))
	go func() {
		defer recovery.Done(ctx, func() { close(readyUnits) })
		for i := range ready {
			for _, u := range of[i] {
				readyUnits <- u
			}
		}
	}()
	one := func(i int, group *splitGroup, crowded func() bool) bool {
		p := missed[i]
		_, fresh := at[p]
		h := sources.hold(p, fresh, time.Now())
		if e, ok := book.Get(p.ImportPath); ok {
			h.failedBefore = e.FailedKey
		}
		holds[i] = h
		sources.testBegins(p)
		phase(p.ImportPath, "test_start")
		o.ui.start(p.ImportPath)
		prf, ks, psp := rf, keys, sp
		k, linked := links[p.ImportPath]
		candidate := spawners[p.ImportPath] && linked
		inert := candidate && (kept.inert(p.ImportPath, k) || anchored().inert(bin[i]))
		var alt cache.Key
		switch {
		case inert:
			ks, psp = map[string]cache.Key{p.ImportPath: ld.plain[p.ImportPath]}, tracing{roots: sp.roots}
		case candidate:
			alt = resultcache.ArgsKey(k, rf.keyArgs())
			prf.fresh = rf.fresh || spawns[p.ImportPath]
		default:
			prf.fresh = rf.fresh || spawns[p.ImportPath]
		}
		var r outcome
		key, keyed := ks[p.ImportPath]
		_, traced := psp.keys[p.ImportPath]
		var bk cache.Key
		store := store
		store.Store = o.patch.ResultsOf(p.ImportPath, store.Store)
		byBinary := keyed && !traced && !prf.fresh && alt == (cache.Key{}) && o.runs[p.ImportPath] == ""
		byKept := byBinary && linked && kept != "" && o.remote == ""
		if byBinary = byBinary && !byKept; byBinary {
			bk, byBinary = binaryKey(bin[i], prf)
		}
		switch {
		case byKept && kept.replayEqual(o.patch, store, h, key, k, bin[i], p, prf, &r, stderr):
			o.tr.Add(trace.Test, p.ImportPath, 0, 0, true)
			nameResult(store, h, key, k, prf, stderr)
		case byBinary && replayBinary(store, h, key, bk, p, prf, &r, stderr):
			o.tr.Add(trace.Test, p.ImportPath, 0, 0, true)
		default:
			r = runOne(ctx, store, h, book, o.tr, co, ks, recs, psp, alt, p, bin[i], prf, group, stderr)
			if r.died && !fresh && ctx.Err() == nil {
				if made, ok := kept.replace(ctx, dir, o, rf, ldflags, p, k, bin[i]); ok {
					fmt.Fprintf(stderr, "vxtest: %s: its kept test binary was damaged; it was linked and run again\n", p.ImportPath)
					bin[i] = made
					r = runOne(ctx, store, h, book, o.tr, co, ks, recs, psp, alt, p, bin[i], prf, nil, stderr)
				}
			}
			if byBinary && r.stored && !r.split {
				h.store(func() { aliasResult(store, key, bk, stderr) })
			}
			if byKept && r.stored && !r.split {
				nameResult(store, h, key, k, prf, stderr)
			}
		}
		if ctx.Err() == nil && ov.again(i, crowded, r) {
			return true
		}
		r = ov.settle(i, r, stderr)
		dropped := linked && o.patch.Plain(p.ImportPath) && kept != "" && !kept.holds(p.ImportPath, k) && !o.room.reserve(sizeOf(bin[i]))
		if dropped {
			_ = os.Remove(bin[i])
		}
		if linked {
			h.store(func() {
				keepLinked(stderr, o, kept, p, k, bin[i], candidate && (inert || r.quiet), dropped)
			})
		}
		phase(p.ImportPath, "test_done")
		done(p, r)
		return false
	}
	began := time.Now()
	cost.Within(jobs, readyUnits, ov.limits, func(u int, turn *cost.Turn) bool {
		i := units[u].pkg
		g := groups[i]
		if g == nil || g.whole.Load() {
			return one(i, nil, turn.Crowded)
		}
		return g.occupy(units[u].part, turn, func() bool { return one(i, g, g.crowded) })
	})
	ov.note(stderr)
	cut.finish(time.Since(began), len(link) == 0 && ov.reruns == 0 && ctx.Err() == nil, book, o.splitReport, stderr)
	co.flush()
	for _, h := range holds {
		h.forgetFailure(book)
	}
	if len(link) > 0 {
		kept.sweep(time.Now())
	}
	if err := book.Save(); err != nil {
		fmt.Fprintln(stderr, "vxtest: warning: cost book:", err)
	}
	return failed.Load(), nil
}

func goTestOutcomes(ctx context.Context, dir string, o options, pkgs []*load.Package, asJSON bool, stderr io.Writer) []outcome {
	var buf bytes.Buffer
	code := goTest(ctx, dir, o, importPaths(pkgs), &buf, stderr)
	out := make([]outcome, len(pkgs))
	if asJSON {
		out[0] = outcome{output: buf.Bytes(), failed: code != 0}
		if buf.Len() > 0 {
			out[0].summary = "FAIL\t" + pkgs[0].ImportPath
		}
		return out
	}
	text := buf.String()
	if code != 0 {
		text = strings.TrimSuffix(text, "FAIL\n")
	}
	var chunk strings.Builder
	next := 0
	for line := range strings.Lines(text) {
		chunk.WriteString(line)
		if next >= len(pkgs) || !resultFor(line, pkgs[next].ImportPath) {
			continue
		}
		out[next] = outcome{summary: strings.TrimSuffix(chunk.String(), "\n"), failed: strings.HasPrefix(line, "FAIL")}
		chunk.Reset()
		next++
	}
	if rest := chunk.String(); rest != "" {
		last := max(next-1, 0)
		out[last].summary = strings.TrimSuffix(strings.TrimPrefix(out[last].summary+"\n"+rest, "\n"), "\n")
		out[last].failed = out[last].failed || code != 0
	}
	if code != 0 && !slices.ContainsFunc(out, func(r outcome) bool { return r.failed }) {
		out[len(out)-1].failed = true
	}
	return out
}

func resultFor(line, pkg string) bool {
	for _, lead := range []string{"ok  \t", "FAIL\t", "?   \t"} {
		if rest, ok := strings.CutPrefix(line, lead); ok {
			return rest == pkg || strings.HasPrefix(rest, pkg+"\t") || strings.HasPrefix(rest, pkg+" ")
		}
	}
	return false
}

func compileTests(ctx context.Context, dir string, o options, rf goFlags, ldflags []string, dst string, pkgs []*load.Package, beside []string, failed *sync.Map, vetOff bool) (string, error) {
	if o.build != "go" {
		cmdline := rf.cmdPkgs
		if cmdline == nil {
			cmdline = importPaths(pkgs)
		}
		if in, ok := nativeRequest(ctx, dir, o, rf, ldflags, cmdline); ok {
			if in.Vet != nil && in.Vet.Dir == "" {
				in.Vet.Dir = filepath.Join(dst, ".vet")
			}
			whole := rf.cover.run != nil && len(rf.cover.patterns) > 0
			native, byGo := pkgs, []*load.Package(nil)
			if !whole {
				native, byGo = leftToGo(pkgs, o, in)
			}
			var wg recovery.Group
			var text string
			var goErr error
			left, failures := nativeBuild(ctx, dst, native, o, o.res.builders(rf.workers, rf.pSet), in, func() {
				if len(byGo) > 0 {
					wg.Spawn(func() {
						text, goErr = goCompile(ctx, dir, o, rf, ldflags, dst, byGo, nil, vetOff)
					})
				}
			})
			wg.Wait()
			if rf.cover.run != nil || failed == nil {
				for _, p := range native {
					if _, bad := failures[p.ImportPath]; bad {
						left = append(left, p)
					}
				}
			} else {
				for path, err := range failures {
					failed.Store(path, err)
				}
			}
			if len(left) == 0 {
				return text, goErr
			}
			if !whole {
				pkgs = left
			}
			more, err := goCompile(ctx, dir, o, rf, ldflags, dst, pkgs, nil, vetOff)
			return strings.TrimSpace(text + "\n" + more), errors.Join(goErr, err)
		}
		for _, p := range pkgs {
			o.patch.Otherwise(p.ImportPath, "go test -c: flags or settings that the native build does not cover")
			o.share.Otherwise(p.ImportPath, "go test -c: flags or settings that the native build does not cover")
		}
	}
	return goCompile(ctx, dir, o, rf, ldflags, dst, pkgs, beside, vetOff)
}

func goCompile(ctx context.Context, dir string, o options, rf goFlags, ldflags []string, dst string, pkgs []*load.Package, beside []string, vetOff bool) (string, error) {
	o.listedByGo()
	graph := o.actionGraph()
	args := slices.Concat([]string{"test", "-c", "-o", dst + string(filepath.Separator)}, testBuildArgs(graph.flag, rf, ldflags, vetOff), importPaths(pkgs), beside)
	var stderr bytes.Buffer
	cmd := command(ctx, dir, "go", args...)
	cmd.Stderr, cmd.Env = &stderr, append(cmd.Environ(), o.cacheProgEnv()...)
	err := runGoBuild(cmd)
	graph.record(o.tr, cmd.ProcessState, trace.Go)
	return strings.TrimSpace(stderr.String()), err
}

func nativeRequest(ctx context.Context, dir string, o options, rf goFlags, ldflags, cmdline []string) (build.Instrument, bool) {
	in, ok := nativeInstrument(rf.envFlags, o.goFlags, dir, cmdline, ldflags != nil)
	if !ok || resolveVet(ctx, dir, in.Vet) != nil {
		return in, false
	}
	if rf.cover.run != nil {
		in.Cover = rf.cover.run.instrument(rf.cover.patterns)
	}
	in.Fuzz, in.Slots = rf.extra.fuzz != "", o.slots
	if in.Vet != nil {
		in.Vet.Engine, in.Vet.Vxlint = o.vetEngine, o.vxlintExe
		in.Vet.Facts, in.Vet.Remote = o.vetFactCache(), o.remote
		in.Vet.Dir, in.Vet.Now, in.Vet.Storing = o.vetCache(), time.Now, o.room.add
	}
	return in, true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func killNoteOf(quit *atomic.Bool, rf goFlags, err error) string {
	switch {
	case !quit.Load() && errors.Is(err, exec.ErrWaitDelay):
		return fmt.Sprintf("*** Test I/O incomplete %v after exiting.\n", waitDelay(rf.timeout()))
	case !quit.Load():
		return ""
	case errors.Is(err, exec.ErrWaitDelay) || isKilled(err):
		return fmt.Sprintf("*** Test killed: ran too long (%v).\n", quitAfter(rf.timeout()))
	}
	return fmt.Sprintf("*** Test killed with quit: ran too long (%v).\n", quitAfter(rf.timeout()))
}

func noteSplit(stderr io.Writer, p *load.Package, group *splitGroup, prior cost.Entry) {
	if group != nil {
		fmt.Fprintf(stderr, "vxtest: %s: split across %d processes, recorded %.1fs wall and %.1fs CPU (-split=0 turns it off)\n", p.ImportPath, len(group.parts), prior.Seconds, prior.CPUSeconds)
	}
}

func openCover(rf goFlags, p *load.Package, stderr io.Writer) (coverSession, bool) {
	if rf.cover.run == nil {
		return coverSession{}, false
	}
	sess, err := rf.cover.run.session(p)
	if err != nil {
		fmt.Fprintln(stderr, "vxtest: coverage:", err)
		rf.cover.run.failed.Store(true)
		return sess, false
	}
	return sess, true
}

func keepBuilt(rf goFlags, bin string, p *load.Package, stderr io.Writer) {
	if rf.extra.outdir == "" || !rf.extra.keep {
		return
	}
	if err := keepTestBinary(bin, rf.extra.cwd, p.ImportPath); err != nil {
		fmt.Fprintln(stderr, "vxtest:", err)
	}
}

func passedWhole(store resultcache.Results, rf goFlags) func(p *load.Package) bool {
	return func(p *load.Package) bool {
		k, ok := rf.wholeKeys[p.ImportPath]
		if !ok {
			return false
		}
		_, err := store.Get(k, false)
		return err == nil
	}
}

func cutFailures(split *splitResult, cut bool, runErr error) []string {
	if split == nil || cut || runErr != nil || split.slow {
		return nil
	}
	if len(split.failed) == 0 {
		return []string{"the package"}
	}
	return split.failed
}

func recordRun(ctx context.Context, book *cost.Book, tr *trace.Trace, sp tracing, recs map[string]cache.Key, p *load.Package, prior cost.Entry, cmd *exec.Cmd, start time.Time, elapsed float64, split *splitResult, group *splitGroup, cut bool, cutFailed []string, skipTrace, traced bool, spawned spawntrace.Trace, runErr error) {
	if cut || cmd != nil && cmd.ProcessState != nil {
		var entry cost.Entry
		if cut {
			entry = split.entry(prior.Seconds, group.parts)
		} else {
			entry = cost.Entry{Seconds: elapsed, CPUSeconds: cpuSeconds(cmd.ProcessState), RSSKiB: peakKiB(cmd.ProcessState)}
		}
		entry.SplitFailed = !cut && runErr != nil && (split != nil || prior.SplitFailed)
		entry.NoCut = prior.NoCut || len(cutFailed) > 0
		entry.CrowdedKey, entry.Privileged, entry.Rewrites = prior.CrowdedKey, prior.Privileged, prior.Rewrites
		switch {
		case traced || spawned.Privileged:
			entry.Privileged = spawned.Privileged
		case skipTrace:
			entry.Untraced = prior.Untraced + 1
		}
		var seen *spawntrace.Trace
		if traced && spawned.Complete {
			seen = &spawned
		}
		sp.whole.record(p.ImportPath, prior, &entry, seen, runErr == nil)
		if traced && !spawned.Complete {
			entry.Unread = ""
		}
		if k, ok := recs[p.ImportPath]; ok && runErr != nil && ctx.Err() == nil {
			entry.FailedKey = k.String()
		}
		if ctx.Err() == nil {
			book.Record(p.ImportPath, entry)
		}
		tr.Add(trace.Test, p.ImportPath, elapsed, entry.CPUSeconds, false)
		tr.Span(trace.Test, p.ImportPath, start, start.Add(time.Duration(elapsed*float64(time.Second))))
	}
}

func narrowRuns(rf goFlags, p *load.Package, keyed bool) (goFlags, bool) {
	if run, narrowed := rf.runs[p.ImportPath]; narrowed {
		rf.test = append(slices.Clone(rf.test), "-test.run="+run)
		return rf, false
	}
	return rf, keyed
}

func keyByBinary(store resultcache.Results, p *load.Package, rf goFlags, bin string) (cache.Key, bool, outcome, bool) {
	key, err := resultcache.BinaryKey(bin, rf.keyArgs())
	var cached outcome
	return key, err == nil, cached, err == nil && hit(store, key, p, rf, &cached)
}

func runOne(ctx context.Context, store resultcache.Results, h *hold, book *cost.Book, tr *trace.Trace, co *concurrent, keys, recs map[string]cache.Key, sp tracing, alt cache.Key, p *load.Package, bin string, rf goFlags, group *splitGroup, stderr io.Writer) outcome {
	self, finish := co.begin()
	defer finish()
	key, keyed := keys[p.ImportPath]
	rf, keyed = narrowRuns(rf, p, keyed)
	rec, sourced := recs[p.ImportPath]
	sourced = sourced && keyed
	if !keyed && !rf.fresh {
		var cached outcome
		var served bool
		if key, keyed, cached, served = keyByBinary(store, p, rf, bin); served {
			return cached
		}
	}
	logf := bin + ".log"
	var quit atomic.Bool
	killNote := func(err error) string { return killNoteOf(&quit, rf, err) }
	var stops []context.CancelFunc
	var stopsMu sync.Mutex
	defer func() {
		for _, stop := range stops {
			stop()
		}
	}()
	prior, _ := book.Get(p.ImportPath)
	noteSplit(stderr, p, group, prior)
	sess, covering := openCover(rf, p, stderr)
	defer func() { sess.remove() }()
	newCmdWith := func(log string, only []string) *exec.Cmd {
		args := append(slices.Clone(rf.test), "-test.testlogfile="+log)
		extra := rf.env
		if covering {
			args = append(args, sess.args()...)
			extra = append(slices.Clone(rf.env), "GOCOVERDIR="+sess.dir)
		}
		args = append(args, only...)
		cmd, stop := guarded(ctx, rf.deadline(), &quit, bin, args)
		grouped(ctx, cmd)
		stopsMu.Lock()
		stops = append(stops, stop)
		stopsMu.Unlock()
		cmd.Dir = p.Dir
		cmd.Env = append(goTestEnv(environ(ctx), rf.goroot, p.Dir), extra...)
		return cmd
	}
	newCmd := func() *exec.Cmd { return newCmdWith(logf, nil) }
	tk, canTrace := sp.keys[p.ImportPath]
	skipTrace := prior.Privileged && prior.Untraced < privilegedUntraced
	canTrace = canTrace && keyed && !rf.fresh && group == nil && !skipTrace
	whole := canTrace && sp.whole.serves(p.ImportPath, prior)
	canTrace = canTrace && !whole
	if whole {
		phase(p.ImportPath, "untraced_after_edit")
	}
	var out bytes.Buffer
	var spawned spawntrace.Trace
	traced := false
	exactTrace := prior.Privileged
	var quiet bool
	untraced := func() {
		if sp.tree[p.ImportPath] && !rf.fresh {
			store.Ignored()
		}
	}
	plain := observe(&quiet)
	run := plain
	if canTrace {
		run = func(c *exec.Cmd) error {
			onStart, onExit := func(int) { started(c) }, func(pid int) {
				if n, ok := waitedChildren(pid); ok {
					quiet = n == 0
				}
			}
			var t spawntrace.Trace
			var err error
			if exactTrace {
				t, err = spawntrace.RunDescendants(c, sp.roots, onStart, onExit)
			} else {
				t, err = spawntrace.RunStarted(c, sp.roots, false, onStart, onExit)
			}
			forget(c)
			var tracerPanic *spawntrace.PanicError
			if errors.As(err, &tracerPanic) {
				recovery.Record(ctx, tracerPanic.Panic)
			}
			if errors.Is(err, spawntrace.ErrUnsupported) {
				untraced()
				return errUntraced
			}
			spawned, traced = t, true
			return err
		}
	}
	var start time.Time
	var began resultcache.Start
	begin := func() {
		if !canTrace && !whole {
			untraced()
		}
		if keyed && !rf.fresh || rf.split != 0 {
			began = store.Holding(store.Begin(p.Dir, time.Now()), prior.Rewrites)
		}
		start = time.Now()
	}
	var cmd *exec.Cmd
	var runErr error
	logs := []string{logf}
	var split *splitResult
	if group != nil {
		names, _ := testNames(p)
		begin()
		split = group.execute(rf.conv, p.ImportPath, logf, names, rf.timeout(), newCmdWith, killNote, &out)
		start = split.begun
	}
	cut := split != nil && split.err == nil
	for !cut {
		out.Reset()
		begin()
		cmd, runErr = converted(rf.conv, newCmd, p.ImportPath, &out, run, plain, killNote)
		if runErr == nil || !traced || spawned.Complete || exactTrace && spawned.Privileged {
			break
		}
		if spawned.Privileged {
			exactTrace, traced = true, false
			continue
		}
		traced, canTrace, run = false, false, plain
	}
	elapsed := time.Since(start).Seconds()
	if cut {
		elapsed, logs = split.elapsed, split.logs()
	} else if split != nil && ctx.Err() == nil {
		fmt.Fprintln(stderr, splitNote(p.ImportPath, split, runErr))
	}
	cutFailed := cutFailures(split, cut, runErr)
	keepBuilt(rf, bin, p, stderr)
	var profile []byte
	if covering {
		var err error
		if profile, err = rf.cover.run.merge(p, sess); err != nil {
			fmt.Fprintln(stderr, "vxtest:", err)
		}
	}
	recordRun(ctx, book, tr, sp, recs, p, prior, cmd, start, elapsed, split, group, cut, cutFailed, skipTrace, traced, spawned, runErr)
	logRead := make(chan logResult, 1)
	var readOut logResult
	go func() {
		defer recovery.Done(ctx, func() { logRead <- readOut })
		ins, logged := readLogs(store, logs, p)
		readOut = logResult{ins, logged}
	}()
	recordTests(book, tr, p.ImportPath, testOutcomes(out.Bytes()))
	stream := out.Bytes()
	if runErr != nil {
		stream = dropPass(stream)
	}
	var exit *exec.ExitError
	output := append(stream, finishJSON(stream, p.ImportPath, runErr != nil, elapsed)...)
	read := <-logRead
	ins, logged := read.inputs, read.ok
	if sourced && logged {
		h.store(func() {
			if err := store.Record(rec, ins); err != nil {
				fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
			}
		})
	}
	if runErr != nil {
		if !errors.As(runErr, &exit) {
			output = append(output, outputEvent(p.ImportPath, runErr.Error()+"\n")...)
		}
		o := outcome{output: output, summary: fmt.Sprintf("FAIL\t%s\t%.3fs", p.ImportPath, elapsed), failed: true}
		o.died = !quit.Load() && !errors.Is(runErr, exec.ErrWaitDelay) && (exit == nil || !exit.Exited())
		if rf.streams() && exit != nil {
			o.exit = exit.Error()
		}
		return o
	}
	stored := false
	note := noRun(output)
	result := resultcache.Result{Package: p.ImportPath, Output: output, Elapsed: elapsed, NoTests: note != "", Profile: profile}
	if !cut && logged && elapsed >= autoSplitMinSeconds {
		storeWhole(store, h, co, self, stderr, book, rf, p, ins, elapsed, prior, began)
	}
	switch {
	case whole && logged:
		in := resultcache.Normalize(append(slices.Clone(ins), toolInputs(environ(ctx))...))
		co.later(func() { h.store(func() { sp.whole.keep(store, book, p.ImportPath, in, result, began, stderr) }) })
	case whole:
	case keyed && logged && !rf.fresh:
		k, in := key, ins
		if traced && spawned.Complete {
			all, wrote := tracedInputs(store, ins, spawned, environ(ctx))
			k, in, began = tk, all, began.Wrote(wrote, start.Add(time.Duration(elapsed*float64(time.Second))))
		} else if sp.tree[p.ImportPath] {
			in = append(slices.Clone(ins), resultcache.IgnoredFiles())
		}
		if cut {
			k = splitKey(k)
		}
		stored = put(store, h, co, self, stderr, k, in, result, began)
		if !stored {
			noteRewrites(book, p.ImportPath, store.Rewritten(in, began))
		}
	}
	if quiet && logged && !rf.fresh && alt != (cache.Key{}) {
		put(store, h, co, self, stderr, alt, ins, result, began)
	}
	return outcome{output: output, summary: fmt.Sprintf("ok  \t%s\t%.3fs%s%s", p.ImportPath, elapsed, coverageNote(output), note), stored: stored, quiet: quiet, split: cut, cutFailed: cutFailed}
}

func writtenPaths(store resultcache.Results, ins []resultcache.Input, known []string, began resultcache.Start) []string {
	all := slices.Clone(ins)
	for _, name := range known {
		all = append(all, resultcache.Input{Op: "stat", Name: name})
	}
	return store.Rewritten(all, store.Holding(began, nil))
}

func storeWhole(store resultcache.Results, h *hold, co *concurrent, self *running, stderr io.Writer, book *cost.Book, rf goFlags, p *load.Package, ins []resultcache.Input, elapsed float64, prior cost.Entry, began resultcache.Start) {
	k, ok := rf.wholeKeys[p.ImportPath]
	if !ok {
		return
	}
	put(store, h, co, self, stderr, k, ins, resultcache.Result{Package: p.ImportPath, Elapsed: elapsed}, began)
	if rf.fresh {
		setRewrites(book, p.ImportPath, writtenPaths(store, ins, prior.Rewrites, began))
	}
}

func noteRewrites(book *cost.Book, pkg string, names []string) {
	if len(names) > 0 {
		setRewrites(book, pkg, names)
	}
}

func setRewrites(book *cost.Book, pkg string, names []string) {
	if e, ok := book.Get(pkg); ok {
		e.Rewrites = names
		book.Record(pkg, e)
	}
}

const ignoredLimit = 5000

func put(store resultcache.Results, h *hold, co *concurrent, self *running, stderr io.Writer, k cache.Key, ins []resultcache.Input, r resultcache.Result, began resultcache.Start) bool {
	write := func() bool {
		warn := func(err error) {
			if err != nil && !errors.Is(err, resultcache.ErrUnkeyed) {
				fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
			}
		}
		write, changed, err := store.CheckUnchanged(k, ins, r, began)
		if warn(err); err != nil {
			return false
		}
		if changed == "" {
			h.store(func() { warn(write()) })
			return true
		}
		if debug.Enabled() {
			debug.Event("test.result", "not stored", changed+" changed while "+r.Package+" ran")
		}
		return false
	}
	ok := write()
	if !ok || !co.overlapped(self) {
		return ok
	}
	if then, err := store.View(ins); err == nil {
		co.later(func() {
			if now, err := store.View(ins); err == nil && then.OnlyScratchGone(now, co.began()) {
				write()
			}
		})
	}
	return ok
}

const privilegedUntraced = 8

var errUntraced = errors.New("spawn tracing unavailable")

var plainRun = observe(nil)

func observe(quiet *bool) func(*exec.Cmd) error {
	return func(cmd *exec.Cmd) error {
		release, err := proc.Start(cmd)
		if err != nil {
			forget(cmd)
			return err
		}
		started(cmd)
		if n, ok := waitedChildren(cmd.Process.Pid); ok && quiet != nil {
			*quiet = n == 0
		}
		err = cmd.Wait()
		release()
		return err
	}
}

func converted(conv converter, newCmd func() *exec.Cmd, pkg string, out *bytes.Buffer, run, plain func(*exec.Cmd) error, killNote func(error) string) (*exec.Cmd, error) {
	in, finish, err := conv(pkg, out)
	if err != nil {
		return nil, err
	}
	t := &tail{w: in}
	start := time.Now()
	var cmd *exec.Cmd
	var runErr error
	for cmd == nil || errors.Is(runErr, syscall.ETXTBSY) || errors.Is(runErr, errUntraced) {
		if errors.Is(runErr, errUntraced) {
			run = plain
		}
		cmd = newCmd()
		cmd.Stdout, cmd.Stderr = t, t
		runErr = run(cmd)
	}
	if runErr != nil {
		var exit *exec.ExitError
		switch {
		case errors.As(runErr, &exit) && (!exit.Exited() || t.n == 0):
			fmt.Fprintf(in, "%s\n", runErr)
		case t.n > 0 && t.last != '\n':
			fmt.Fprintln(in)
		}
		fmt.Fprint(in, killNote(runErr))
		fmt.Fprintf(in, "\x16FAIL\t%s\t%.3fs\n", pkg, time.Since(start).Seconds())
	}
	if runErr == nil {
		if t.n > 0 && t.last != '\n' {
			fmt.Fprintln(in)
		}
		fmt.Fprintf(in, "ok  \t%s\t%.3fs%s%s\n", pkg, time.Since(start).Seconds(), t.coverage(), t.norun())
	}
	if err := finish(); err != nil && runErr == nil {
		return cmd, err
	}
	return cmd, runErr
}

type tail struct {
	w     io.Writer
	n     int64
	last  byte
	ended []byte
	none  bool
	line  []byte
	cover string
}

var (
	coverMark  = []byte("coverage: ")
	coverEvent = []byte(`"Output":"coverage: `)
)

func (t *tail) scan(b []byte) {
	for len(b) > 0 && t.cover == "" {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			if len(t.line) < 1024 {
				t.line = append(t.line, b...)
			}
			return
		}
		t.line = append(t.line, b[:i]...)
		if rest, ok := bytes.CutPrefix(t.line, coverMark); ok {
			t.cover = string(rest)
		}
		t.line, b = t.line[:0], b[i+1:]
	}
}

func (t *tail) coverage() string {
	if t.cover == "" {
		return ""
	}
	return "\tcoverage: " + t.cover
}

func coverageNote(output []byte) string {
	i := bytes.Index(output, coverEvent)
	if i < 0 {
		return ""
	}
	rest := output[i+len(coverEvent):]
	end := bytes.Index(rest, []byte(`\n`))
	if end < 0 || bytes.ContainsAny(rest[:end], `"\`) {
		return ""
	}
	return "\tcoverage: " + string(rest[:end])
}

var noTestsWarning = []byte("\ntesting: warning: no tests to run\n")

func (t *tail) Write(b []byte) (int, error) {
	if len(b) > 0 {
		t.scan(b)
		t.n += int64(len(b))
		t.last = b[len(b)-1]
		if !t.none {
			if t.n == int64(len(b)) {
				t.ended = append(t.ended, '\n')
			}
			t.ended = append(t.ended, b...)
			t.none = bytes.Contains(t.ended, noTestsWarning)
			t.ended = t.ended[max(0, len(t.ended)-len(noTestsWarning)):]
		}
	}
	return t.w.Write(b)
}

func (t *tail) norun() string {
	if t.none {
		return " [no tests to run]"
	}
	return ""
}

type logResult struct {
	inputs []resultcache.Input
	ok     bool
}

func readLogs(store resultcache.Results, logs []string, p *load.Package) ([]resultcache.Input, bool) {
	var all []resultcache.Input
	for _, f := range logs {
		log, err := os.ReadFile(filepath.Clean(f))
		if err != nil {
			return nil, false
		}
		ins, err := store.ParseLog(log, p.Dir, literalFiles(p)...)
		if err != nil {
			return nil, false
		}
		all = append(all, ins...)
	}
	if len(logs) == 1 {
		return all, true
	}
	return resultcache.Normalize(all), true
}

func report(w io.Writer, r outcome, rf goFlags) {
	if rf.json && len(r.output) > 0 {
		fmt.Fprintf(w, "%s", r.output)
		return
	}
	if r.failed || rf.verbose || rf.extra.bench {
		fmt.Fprintf(w, "%s", text(events(r.output), rf.verbose, rf.extra.bench))
	}
	if r.exit != "" {
		fmt.Fprintln(w, r.exit)
	}
	fmt.Fprintln(w, r.summary)
}

func importPaths(pkgs []*load.Package) []string {
	out := make([]string, len(pkgs))
	for i, p := range pkgs {
		out[i] = p.ImportPath
	}
	return out
}

func batches(pkgs []*load.Package) [][]*load.Package {
	var out [][]*load.Package
	var seen []map[string]bool
	for _, p := range pkgs {
		base := execName(p.ImportPath)
		i := 0
		for i < len(out) && seen[i][base] {
			i++
		}
		if i == len(out) {
			out = append(out, nil)
			seen = append(seen, map[string]bool{})
		}
		out[i] = append(out[i], p)
		seen[i][base] = true
	}
	return out
}

func execName(importPath string) string {
	elem := path.Base(importPath)
	if dir := path.Dir(importPath); dir != "." && versionElement(elem) {
		return path.Base(dir)
	}
	return elem
}

func versionElement(s string) bool {
	return len(s) > 1 && s[0] == 'v' && s[1] != '0' && s != "v1" && strings.Trim(s[1:], "0123456789") == ""
}

type event struct {
	Time    time.Time `json:"Time"`
	Action  string    `json:"Action"`
	Package string    `json:"Package"`
	Test    string    `json:"Test,omitempty"`
	Output  string    `json:"Output,omitempty"`
	Elapsed float64   `json:"Elapsed,omitempty"`

	ImportPath string `json:"ImportPath,omitempty"`
}

func hasPackageResult(stream []byte) bool {
	for rest := stream; ; {
		i := bytes.LastIndexByte(rest, '\n')
		line := rest[i+1:]
		var e event
		if json.Unmarshal(line, &e) == nil && e.Test == "" && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip") {
			return true
		}
		if i < 0 {
			return false
		}
		rest = rest[:i]
	}
}

func finishJSON(stream []byte, pkg string, failed bool, elapsed float64) []byte {
	if hasPackageResult(stream) {
		return nil
	}
	action, frame := "pass", fmt.Sprintf("ok  \t%s\t%.3fs\n", pkg, elapsed)
	if failed {
		action, frame = "fail", fmt.Sprintf("FAIL\t%s\t%.3fs\n", pkg, elapsed)
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	now := time.Now()
	_ = enc.Encode(event{Time: now, Action: "output", Package: pkg, Output: frame})
	_ = enc.Encode(event{Time: now, Action: action, Package: pkg, Elapsed: elapsed})
	return b.Bytes()
}

func dropPass(stream []byte) []byte {
	var kept [][]byte
	for line := range bytes.SplitSeq(bytes.TrimSuffix(stream, []byte("\n")), []byte("\n")) {
		var e event
		if json.Unmarshal(line, &e) == nil && e.Test == "" && e.Action == "pass" {
			continue
		}
		kept = append(kept, line)
	}
	if len(kept) == 0 {
		return nil
	}
	return append(bytes.Join(kept, []byte("\n")), '\n')
}

func outputEvent(pkg, line string) []byte {
	b, _ := json.Marshal(event{Time: time.Now(), Action: "output", Package: pkg, Output: line})
	return append(b, '\n')
}

func runBare(ctx context.Context, dir string, o options, rf goFlags, pkgs []*load.Package, bare []int, pr *printer, stderr io.Writer) (lost bool, clean []int) {
	vetted, unvetted := o.splitBare(ctx, dir, rf, pkgs, bare)
	output, failed := map[string]string{}, map[string]string{}
	for _, part := range []struct {
		bare  []int
		flags []string
	}{{vetted, []string{"-vet=off"}}, {unvetted, nil}} {
		if len(part.bare) > 0 && !o.buildBare(ctx, dir, slices.Concat(rf.atOnce(), rf.build(), part.flags), pkgs, part.bare, output, failed, stderr) {
			lost = true
		}
	}
	shown := map[string]bool{}
	for _, i := range bare {
		p := pkgs[i]
		owner, bad := failed[p.ImportPath]
		if !bad {
			clean = append(clean, i)
			pr.done(i, noTestFiles(p.ImportPath, rf.json))
			continue
		}
		text := ""
		if !shown[owner] {
			shown[owner], text = true, output[owner]
		}
		pr.done(i, printedFailure(p.ImportPath, owner, text, "build failed", rf.json, stderr))
	}
	if lost {
		return true, nil
	}
	return false, clean
}

func (o options) splitBare(ctx context.Context, dir string, rf goFlags, pkgs []*load.Package, bare []int) (vetted, unvetted []int) {
	left := make([]*load.Package, len(bare))
	for n, i := range bare {
		left[n] = pkgs[i]
	}
	vg := startBareVet(ctx, dir, o, rf, left)
	for _, i := range bare {
		if vg.covers([]*load.Package{pkgs[i]}) && vg.clean(pkgs[i]) {
			vetted = append(vetted, i)
		} else {
			unvetted = append(unvetted, i)
		}
	}
	return vetted, unvetted
}

func (o options) buildBare(ctx context.Context, dir string, flags []string, pkgs []*load.Package, bare []int, output, failed map[string]string, stderr io.Writer) bool {
	paths := make([]string, len(bare))
	for n, i := range bare {
		paths[n] = pkgs[i].ImportPath
	}
	graph := o.actionGraph()
	args := slices.Concat([]string{"test", "-c", "-json", "-o", os.DevNull}, graph.flag, flags, paths)
	var out bytes.Buffer
	cmd := command(ctx, dir, "go", args...)
	cmd.Stdout, cmd.Stderr, cmd.Env = &out, stderr, append(cmd.Environ(), o.cacheProgEnv()...)
	err := runGoBuild(cmd)
	graph.record(o.tr, cmd.ProcessState, trace.Compile)
	reported := false
	for line := range bytes.Lines(out.Bytes()) {
		var e struct{ Action, Package, ImportPath, Output, FailedBuild string }
		if json.Unmarshal(line, &e) != nil {
			continue
		}
		switch e.Action {
		case "build-output":
			output[e.ImportPath] += strings.TrimPrefix(e.Output, "# "+e.ImportPath+"\n")
		case "fail":
			failed[e.Package], reported = cmp.Or(e.FailedBuild, e.Package), true
		}
	}
	return err == nil || reported
}

func brokenDependency(p *load.Package, broken map[string]string) *load.Package {
	seen := map[*load.Package]bool{}
	var walk func(q *load.Package) *load.Package
	walk = func(q *load.Package) *load.Package {
		if seen[q] {
			return nil
		}
		seen[q] = true
		if _, ok := broken[q.ImportPath]; ok {
			return q
		}
		for _, d := range q.Imported {
			if f := walk(d); f != nil {
				return f
			}
		}
		return nil
	}
	return walk(p)
}

func failedOutcome(pkg, owner, text, label string) outcome {
	var chunks []string
	if text != "" {
		chunks = []string{"# " + owner + "\n", strings.TrimSuffix(text, "\n") + "\n"}
	}
	return failedChunks(pkg, owner, chunks, label)
}

type buildEvent struct {
	ImportPath string
	Action     string
	Output     string `json:",omitempty"`
}

type frameEvent struct {
	Time       time.Time
	Action     string
	Package    string
	Output     string
	OutputType string
}

type failEvent struct {
	Time        time.Time
	Action      string
	Package     string
	Elapsed     float64
	FailedBuild string
}

func failedChunks(pkg, owner string, chunks []string, label string) outcome {
	now := time.Now()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	var evs []any
	for _, c := range chunks {
		evs = append(evs, buildEvent{ImportPath: owner, Action: "build-output", Output: c})
	}
	if len(chunks) > 0 {
		evs = append(evs, buildEvent{ImportPath: owner, Action: "build-fail"})
	}
	summary := "FAIL\t" + pkg + " [" + label + "]"
	evs = append(evs,
		event{Time: now, Action: "start", Package: pkg},
		frameEvent{now, "output", pkg, summary + "\n", "frame"},
		failEvent{now, "fail", pkg, 0, owner})
	for _, e := range evs {
		_ = enc.Encode(e)
	}
	return outcome{output: b.Bytes(), summary: summary, failed: true}
}

func noTestFiles(pkg string, asJSON bool) outcome {
	r := outcome{summary: "?   \t" + pkg + "\t[no test files]"}
	if asJSON {
		now := time.Now()
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		for _, e := range []any{
			event{Time: now, Action: "start", Package: pkg},
			event{Time: now, Action: "output", Package: pkg, Output: r.summary + "\n"},
			struct {
				Time    time.Time
				Action  string
				Package string
				Elapsed float64
			}{now, "skip", pkg, 0},
		} {
			_ = enc.Encode(e)
		}
		r.output = b.Bytes()
	}
	return r
}

func setupFailed(dir string, p *load.Package, asJSON bool, stderr io.Writer) outcome {
	cause := loadFailure(p)
	return printedFailure(p.ImportPath, p.ImportPath, positioned(dir, cause.owner, cause.err), "setup failed", asJSON, stderr)
}

func printedFailure(pkg, owner, text, label string, asJSON bool, stderr io.Writer) outcome {
	r := failedOutcome(pkg, owner, text, label)
	if !asJSON {
		r.output, r.events = nil, r.output
		if text != "" {
			fmt.Fprint(stderr, "# "+owner+"\n"+strings.TrimSuffix(text, "\n")+"\n")
		}
	}
	return r
}

type failure struct {
	owner *load.Package
	err   error
}

func (ld loaded) failure(p *load.Package) *failure {
	if ld.sound {
		return nil
	}
	return loadFailure(p)
}

func loadFailure(p *load.Package) *failure {
	seen := map[*load.Package]bool{}
	var walk func(q *load.Package) *failure
	walk = func(q *load.Package) *failure {
		if seen[q] {
			return nil
		}
		seen[q] = true
		if q.Err != nil {
			return &failure{q, q.Err}
		}
		for _, d := range q.Imported {
			if f := walk(d); f != nil {
				return f
			}
		}
		return nil
	}
	return walk(p)
}

func positioned(dir string, p *load.Package, err error) string {
	text := err.Error()
	rest, ok := strings.CutPrefix(text, "pattern ")
	if !ok {
		return text
	}
	pattern, _, ok := strings.Cut(rest, ": ")
	if !ok {
		return text
	}
	for _, name := range slices.Concat(p.GoFiles, p.CgoFiles) {
		file := filepath.Join(p.Dir, name)
		src, readErr := os.ReadFile(filepath.Clean(file))
		if readErr != nil {
			continue
		}
		for n, line := range strings.Split(string(src), "\n") {
			args, found := strings.CutPrefix(line, "//go:embed")
			if !found {
				continue
			}
			i := strings.Index(args, pattern)
			if i < 0 {
				continue
			}
			col := len("//go:embed") + i + 1
			if i > 0 && strings.ContainsAny(args[i-1:i], "\"`") {
				col--
			}
			rel, relErr := filepath.Rel(dir, file)
			if relErr != nil {
				rel = file
			}
			return fmt.Sprintf("%s:%d:%d: %s", filepath.ToSlash(rel), n+1, col, text)
		}
	}
	return text
}

func inertPackages(o options, goCache string, spawners map[string]bool, links map[string]cache.Key) map[string]bool {
	kept := o.binaries(goCache)
	out := map[string]bool{}
	for p := range spawners {
		if k, ok := links[p]; ok && kept.inert(p, k) {
			out[p] = true
		}
	}
	return out
}

func without(set, drop map[string]bool) map[string]bool {
	out := map[string]bool{}
	for p := range set {
		if !drop[p] {
			out[p] = true
		}
	}
	return out
}

func buildFailure(cwd string, p *load.Package, err error, shown *sync.Map, asJSON bool, stderr io.Writer) outcome {
	owner, text := p.ImportPath, err.Error()
	if ce, ok := errors.AsType[*build.CompileError](err); ok {
		owner, text = ce.Header(), ce.Shown(cwd)
	} else if ve, ok := errors.AsType[*build.VetError](err); ok {
		owner, text = ve.Package, ve.Shown(cwd)
	}
	if _, again := shown.LoadOrStore(owner, true); again {
		text = ""
	}
	r := failedOutcome(p.ImportPath, owner, text, "build failed")
	if !asJSON {
		r.output = nil
		if text != "" {
			fmt.Fprint(stderr, "# "+owner+"\n"+strings.TrimSuffix(text, "\n")+"\n")
		}
	}
	return r
}

func keepLinked(stderr io.Writer, o options, proven binaries, p *load.Package, k cache.Key, bin string, quiet, dropped bool) {
	kept, size := proven.forLink(o.patch, p.ImportPath, k, bin), o.room
	if kept != proven {
		size = nil
	}
	warn := func(err error) {
		if err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: test binary cache:", err)
		}
	}
	switch {
	case dropped || o.patch != nil && kept == proven && kept != "" && !kept.holds(p.ImportPath, k) && !size.reserve(sizeOf(bin)):
		_ = os.Remove(bin)
		if quiet {
			warn(kept.markOnly(p.ImportPath, k))
		}
	case kept == "":
		return
	default:
		warn(kept.store(size, p.ImportPath, k, bin, quiet))
	}
	if quiet && kept != proven {
		if _, err := os.Stat(filepath.Join(proven.dir(p.ImportPath), k.String())); err == nil {
			warn(mark(proven.dir(p.ImportPath), k.String(), true))
		}
	}
}
