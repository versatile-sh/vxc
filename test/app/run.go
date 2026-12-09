package app

import (
	"bytes"
	"cmp"
	"context"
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
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/kit/proc"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/cover"
	"github.com/versatile-sh/vxc/test/gitdiff"
	"github.com/versatile-sh/vxc/test/resultcache"
	"github.com/versatile-sh/vxc/test/spawntrace"
	"github.com/versatile-sh/vxc/test/trace"
)

const maxLinkBatches = 3

type outcome struct {
	output      []byte
	profile     []byte
	summary     string
	failed      bool
	stored      bool
	quiet       bool
	buildFailed bool
}

var saltEnv = []string{"GOVERSION", "GOROOT", "GOOS", "GOARCH", "GOAMD64", "GOARM", "GOARM64", "GO386", "GOPPC64", "GOMIPS", "GOMIPS64", "GORISCV64", "GOWASM",
	"GOEXPERIMENT", "GOFLAGS", "CGO_ENABLED", "CC", "CXX", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_FFLAGS", "CGO_LDFLAGS"}

func cachedTest(ctx context.Context, dir string, o options, pkgs []*load.Package, ld loaded, stdout, stderr io.Writer) int {
	rf := flagsFrom(ld.env, o.goFlags)
	rf.workers = o.res.workers(rf.workers, rf.pSet)
	rf.env = o.res.env(rf.workers)
	rf.runs = o.runs
	rf.workDir, rf.goCache = absDir(dir), ld.env["GOCACHE"]
	rf.cmdline = cmdlineOf(ld)
	if msg := rf.check(pkgs, ld.env); msg != "" {
		fmt.Fprintln(stderr, msg)
		return 1
	}
	if msg := vetUsage(rf.vet); msg != "" {
		fmt.Fprint(stderr, msg)
		if o.usageErr != nil {
			*o.usageErr = true
		}
		return 2
	}
	if !rf.cacheable {
		fmt.Fprintln(stderr, "vxtest: warning: a go test flag the result cache does not support; running go test without it")
		return goTest(ctx, dir, o, importPaths(pkgs), stdout, stderr, "a go test flag the result cache does not support")
	}
	var merge *profileMerge
	if rf.coverprofile != "" {
		m, err := newProfileMerge(rf.coverprofilePath(), rf.coverMode(rf.race || raceIn(ld.env["GOFLAGS"])))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		merge = m
		defer merge.close(stderr)
	}
	tools := newCoverTools(ctx)
	mode := rf.coverMode(rf.race || raceIn(ld.env["GOFLAGS"]))
	if rf.cover && rf.coverpkg != "" {
		rf.coverSet = selectCoverPkgs(strings.Split(rf.coverpkg, ","), rf.workDir, mode, pkgs, ld.res.Packages)
		for _, p := range rf.coverSet.unused {
			fmt.Fprintf(stderr, "warning: no packages being tested depend on matches for pattern %s\n", p)
		}
		if len(rf.coverSet.selected) > 0 {
			rf.coverSet.prepare(ctx, tools, mode)
		}
		defer rf.coverSet.close()
	}
	store := o.results()
	keys, links := resultKeys(rf, ld, pkgs)
	spawners := spawnersOf(o, ld.res.Packages)
	spawns, sp := treeKeyed(ctx, dir, o, keys, ld, without(spawners, inertPackages(o, spawners, links)))
	pr := &printer{w: stdout, errw: stderr, merge: merge, rf: rf, pkgs: pkgs, outs: make([]outcome, len(pkgs)), ready: make([]bool, len(pkgs))}
	hits := make([]outcome, len(pkgs))
	found := make([]bool, len(pkgs))
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, p := range pkgs {
		if rf.cover && (rf.coverpkg == "" || rf.coverSet.has(p.ImportPath)) && p.Err == nil && len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 {
			wg.Go(func() {
				slots <- struct{}{}
				hits[i], found[i] = noTestCoverage(ctx, tools, p, mode, rf.coverprofile != "", rf.json), true
				<-slots
			})
			continue
		}
		if k, ok := keys[p.ImportPath]; ok && !rf.fresh && !spawns[p.ImportPath] && o.runs[p.ImportPath] == "" {
			wg.Go(func() {
				slots <- struct{}{}
				tk, traced := sp.keys[p.ImportPath]
				found[i] = traced && hit(store, tk, p, rf, &hits[i]) || hit(store, k, p, rf, &hits[i])
				<-slots
			})
		}
	}
	wg.Wait()
	ldflags := rf.linkArgs(ld.env["GOFLAGS"], rf.profile() != "")
	o.vetting = nativeVet(ctx, dir, o, rf, ldflags, pkgs, found, tools, stderr)
	at := map[*load.Package]int{}
	var missed []*load.Package
	var vetWait sync.WaitGroup
	for i, p := range pkgs {
		r := hits[i]
		switch {
		case p.Err != nil && len(p.GoFiles)+len(p.TestGoFiles)+len(p.XTestGoFiles) == 0:
			r = setupFailed(p.ImportPath, p.ImportPath, "# "+p.ImportPath+"\n"+p.Err.Error())
		case len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 && o.vetting != nil && p.Err == nil:
			if !found[i] {
				r = noTestFiles(p.ImportPath, rf.json)
			}
			vetWait.Go(func() {
				if blocks := o.vetting.verdict(p.ImportPath); len(blocks) > 0 {
					r = o.vetting.outcome(p.ImportPath, blocks, rf.json, stderr)
				}
				pr.done(i, r)
			})
			continue
		case len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 && !found[i]:
			r = noTestFiles(p.ImportPath, rf.json)
		case len(p.TestGoFiles)+len(p.XTestGoFiles) == 0:
		case found[i]:
			o.tr.Add(trace.Test, p.ImportPath, 0, 0, true)
		default:
			at[p] = i
			missed = append(missed, p)
			continue
		}
		pr.done(i, r)
	}
	if len(missed) > 0 {
		done := func(p *load.Package, r outcome) { pr.done(at[p], r) }
		if err := runMissed(ctx, test2jsonTool(ctx, o.cacheRoot(), ld.env), dir, o, ld, store, cost.Open(o.cache, store.Root), keys, recordKeys(rf, ld, missed), links, spawners, spawns, sp, missed, rf, ldflags, done, pr, stderr); err != nil {
			vetWait.Wait()
			o.vetting.finish()
			fmt.Fprintln(stderr, "vxtest:", err)
			return 2
		}
	}
	vetWait.Wait()
	o.vetting.finish()
	if pr.failed && !rf.json {
		fmt.Fprintln(stdout, "FAIL")
	}
	if pr.failed {
		return 1
	}
	return 0
}

type printer struct {
	mu     sync.Mutex
	w      io.Writer
	errw   io.Writer
	merge  *profileMerge
	rf     goFlags
	pkgs   []*load.Package
	outs   []outcome
	ready  []bool
	next   int
	failed bool
}

func (p *printer) done(i int, r outcome) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.outs[i], p.ready[i] = r, true
	for ; p.next < len(p.outs) && p.ready[p.next]; p.next++ {
		if r := p.outs[p.next]; r.summary != "" {
			p.merge.add(p.errw, p.pkgs[p.next].ImportPath, r.profile)
			p.failed = p.failed || r.failed
			report(p.w, r, p.rf)
		}
	}
}

func (p *printer) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.w.Write(b)
}

func spawnersOf(o options, pkgs []*load.Package) map[string]bool {
	if !o.strictSpawn {
		return map[string]bool{}
	}
	return resultcache.Spawners(pkgs)
}

func treeKeyed(ctx context.Context, dir string, o options, keys map[string]cache.Key, ld loaded, spawns map[string]bool) (map[string]bool, tracing) {
	traceOff := os.Getenv("VXTEST_SPAWNTRACE") == "off"
	sp := tracing{keys: map[string]cache.Key{}, roots: traceRoots(o.root)}
	if len(spawns) == 0 {
		return spawns, sp
	}
	tree, err := gitdiff.Snapshot(ctx, dir)
	if err != nil {
		return spawns, sp
	}
	ix := cover.New(tree, ld.res.Packages)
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
		keys[p] = resultcache.TreeKey(k, ix.Key(p))
	}
	return left, sp
}

func resultKeys(rf goFlags, ld loaded, pkgs []*load.Package) (map[string]cache.Key, map[string]cache.Key) {
	return sourceKeys(rf, ld, pkgs, true)
}

func recordKeys(rf goFlags, ld loaded, pkgs []*load.Package) map[string]cache.Key {
	keys, _ := sourceKeys(rf, ld, pkgs, false)
	return keys
}

func cmdlineOf(ld loaded) []string {
	var out []string
	if ld.res == nil {
		return nil
	}
	for _, p := range ld.res.Packages {
		if !p.DepOnly && p.ForTest == "" && !strings.HasSuffix(p.ImportPath, ".test") {
			out = append(out, p.ImportPath)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func sourceKeys(rf goFlags, ld loaded, pkgs []*load.Package, goMod bool) (map[string]cache.Key, map[string]cache.Key) {
	rf.cmdline = cmdlineOf(ld)
	if rf.workDir == "" {
		rf.workDir = ld.dir
	}
	salt := slices.Concat(rf.build(), rf.ldflags, rf.flagScope())
	if sum := rf.pgoSum(); sum != "" {
		salt = append(salt, "pgo="+sum)
	}
	if rf.profile() != "" {
		salt = append(salt, "debug-info")
	}
	if rf.coverSet != nil && rf.coverSet.key != "" {
		salt = append(salt, rf.coverSet.key)
	}
	for _, k := range saltEnv {
		v := ld.env[k]
		if k == "GOFLAGS" {
			v = linkGoFlags(v)
		}
		salt = append(salt, k+"="+v)
	}
	if w := ld.env["GOWORK"]; w != "" && w != "off" {
		b, _ := os.ReadFile(w)
		salt = append(salt, "go.work="+string(b))
	}
	src := resultcache.Sources{ModCache: ld.env["GOMODCACHE"], Salt: salt, GoMod: goMod, Files: ld.hashes}
	links := src.Keys(testMains(ld.res.Packages, pkgs))
	if e, _ := nativeEnvFlags(rf.envGoFlags); rf.pgoMode(e.pgo) == "auto" {
		for _, p := range pkgs {
			if sum := defaultPGOSum(p); sum != "" {
				if k, ok := links[p.ImportPath]; ok {
					links[p.ImportPath] = resultcache.ArgsKey(k, []string{"default.pgo=" + sum})
				}
			}
		}
	}
	keys := map[string]cache.Key{}
	for p, k := range links {
		keys[p] = resultcache.ArgsKey(k, rf.test)
	}
	return keys, links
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
	r, err := store.Get(k, full)
	if err != nil || rf.coverprofile != "" && !r.HasProfile {
		return false
	}
	*out = outcome{summary: "ok  \t" + p.ImportPath + "\t(cached)" + r.Coverage, profile: r.Profile, stored: true}
	if r.NoTests {
		out.summary += noTestsNote
	}
	if full {
		out.output = cachedEvents(r.Output, p.ImportPath)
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

func runMissed(ctx context.Context, conv func() (string, error), dir string, o options, ld loaded, store resultcache.Results, book *cost.Book, keys, recs, links map[string]cache.Key, spawners, spawns map[string]bool, sp tracing, missed []*load.Package, rf goFlags, ldflags []string, done func(*load.Package, outcome), out, stderr io.Writer) error {
	go func() { _, _ = conv() }()
	kept := o.binaries()
	anchored := sync.OnceValue(func() anchors { return newAnchors(reachable(testMains(ld.res.Packages, missed))) })
	bins, err := kept.scratch()
	if err != nil {
		return err
	}
	defer os.RemoveAll(bins)
	bin := make([]string, len(missed))
	ready := make(chan int, len(missed))
	at := map[*load.Package]int{}
	var link []*load.Package
	for i, p := range missed {
		b := filepath.Join(bins, "kept", strconv.Itoa(i), execName(p.ImportPath)+".test")
		if k, ok := links[p.ImportPath]; ok && kept.take(p.ImportPath, k, b) {
			bin[i] = b
			o.tr.Add(trace.Link, p.ImportPath, 0, 0, true)
			ready <- i
			continue
		}
		at[p] = i
		link = append(link, p)
	}
	slices.SortStableFunc(link, func(a, b *load.Package) int {
		x, _ := book.Get(a.ImportPath)
		y, _ := book.Get(b.ImportPath)
		return cmp.Compare(y.Seconds, x.Seconds)
	})
	nr := nativeRun{gate: make(chan struct{}, max(1, rf.workers)), objs: o.objects(rf.goCache), env: o.cacheProgEnv(), cwd: rf.workDir, fails: &compileFails{}}
	go func() {
		defer close(ready)
		var wg sync.WaitGroup
		gate := make(chan struct{}, maxLinkBatches)
		for n, batch := range batches(link) {
			gate <- struct{}{}
			wg.Go(func() {
				defer func() { <-gate }()
				dst := filepath.Join(bins, strconv.Itoa(n))
				var mu sync.Mutex
				sent := map[int]bool{}
				send := func(p *load.Package, dst string) {
					mu.Lock()
					defer mu.Unlock()
					if i := at[p]; !sent[i] {
						sent[i], bin[i] = true, filepath.Join(dst, execName(p.ImportPath)+".test")
						ready <- i
					}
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
				batchErr, runErr := compileTests(ctx, dir, o, rf, ldflags, dst, batch, nr)
				stop()
				var rest []*load.Package
				for name, p := range names {
					if _, err := os.Stat(filepath.Join(dst, name)); runErr == nil || err == nil {
						send(p, dst)
						continue
					}
					rest = append(rest, p)
				}
				slices.SortFunc(rest, func(a, b *load.Package) int { return at[a] - at[b] })
				var unbuilt []*load.Package
				msgs := map[*load.Package]string{}
				recovered := false
				for _, p := range rest {
					one := filepath.Join(dst, "r"+strconv.Itoa(at[p]))
					if os.MkdirAll(one, 0o750) == nil {
						msgs[p], _ = compileTests(ctx, dir, o, rf, ldflags, one, []*load.Package{p}, nr)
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
				for _, p := range unbuilt {
					broken := loadFailure(ld, p)
					if broken != "" || nr.fails.setupFailed(p.ImportPath) {
						text := msgs[p]
						if !rf.json {
							fmt.Fprintln(stderr, text)
							text = ""
						}
						if broken == "" {
							broken = p.ImportPath + ".test"
						}
						done(p, setupFailed(p.ImportPath, broken, strings.TrimSuffix(text, "\n")))
						continue
					}
					if !rf.json && msgs[p] != "" {
						fmt.Fprintln(stderr, msgs[p])
					}
					done(p, buildFailed(p.ImportPath, msgs[p]))
				}
			})
		}
		wg.Wait()
	}()
	runIdx := func(i int) {
		p := missed[i]
		if blocks := o.vetting.verdict(p.ImportPath); len(blocks) > 0 {
			done(p, o.vetting.outcome(p.ImportPath, blocks, rf.json, stderr))
			return
		}
		if rf.keepsBinary() {
			if err := keepBinary(bin[i], filepath.Join(rf.workDir, execName(p.ImportPath)+".test")); err != nil {
				fmt.Fprintln(stderr, "vxtest:", err)
			}
		}
		if rf.streams() && !rf.json {
			done(p, rawRun(ctx, p, bin[i], rf, out))
			return
		}
		prf, ks, psp := rf, keys, sp
		k, linked := links[p.ImportPath]
		static := spawners[p.ImportPath] && anchored().inert(bin[i])
		candidate := spawners[p.ImportPath] && linked
		inert := candidate && (kept.inert(p.ImportPath, k) || static)
		var alt cache.Key
		switch {
		case inert:
			ks, psp = map[string]cache.Key{p.ImportPath: resultcache.ArgsKey(k, rf.test)}, tracing{roots: sp.roots, quietOnly: !static}
		case candidate:
			alt = resultcache.ArgsKey(k, rf.test)
			prf.fresh = rf.fresh || spawns[p.ImportPath]
		default:
			prf.fresh = rf.fresh || spawns[p.ImportPath]
		}
		r := runOne(ctx, conv, store, book, o.tr, ks, recs, psp, alt, !spawners[p.ImportPath] || static, p, bin[i], prf, stderr)
		if linked {
			if err := kept.keep(p.ImportPath, k, bin[i], candidate && (static || r.quiet)); err != nil {
				fmt.Fprintln(stderr, "vxtest: warning: test binary cache:", err)
			}
		}
		done(p, r)
	}
	if rf.streams() {
		var got []int
		for i := range ready {
			got = append(got, i)
		}
		slices.Sort(got)
		for _, i := range got {
			runIdx(i)
		}
	} else {
		book.Stream(importPaths(missed), ready, rf.workers, o.res.memBudgetKiB(), runIdx)
	}
	if err := book.Save(); err != nil {
		fmt.Fprintln(stderr, "vxtest: warning: cost book:", err)
	}
	return nil
}

func compileTests(ctx context.Context, dir string, o options, rf goFlags, ldflags []string, dst string, pkgs []*load.Package, nr nativeRun) (string, error) {
	in, ok := nativeInstrument(rf, ldflags)
	var failed map[*load.Package]string
	switch {
	case o.build != "native":
		noteGoTest(ctx, "-build "+o.build)
	case !ok:
		noteGoTest(ctx, "a build flag the native build does not handle")
	default:
		e, _ := nativeEnvFlags(rf.envGoFlags)
		var why []string
		if pkgs, why, failed = nativeBuild(ctx, dst, pkgs, in, rf.pgoMode(e.pgo) == "auto", nr); len(pkgs) == 0 {
			return failedMessages(failed)
		}
		noteGoTest(ctx, why...)
	}
	o.vetting.builtByGo(pkgs)
	graph := o.actionGraph()
	args := slices.Concat([]string{"test", "-c", "-o", dst + string(filepath.Separator)}, graph.flag, rf.goBuild(), ldflags, importPaths(slices.Concat(pkgs, rf.coverSet.anchors(pkgs))))
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir, cmd.Stderr, cmd.Env = dir, &stderr, append(os.Environ(), o.cacheProgEnv()...)
	err := proc.Run(cmd)
	graph.record(o.tr, cmd.ProcessState, trace.Go)
	if err == nil && len(failed) > 0 {
		err = errCompileFailed
	}
	return strings.TrimSpace(stderr.String()), err
}

var errCompileFailed = errors.New("native compile failed")

func failedMessages(failed map[*load.Package]string) (string, error) {
	if len(failed) == 0 {
		return "", nil
	}
	pkgs := slices.SortedFunc(maps.Keys(failed), func(a, b *load.Package) int { return strings.Compare(a.ImportPath, b.ImportPath) })
	msgs := make([]string, 0, len(pkgs))
	for _, p := range pkgs {
		msgs = append(msgs, failed[p])
	}
	return strings.Join(msgs, "\n"), errCompileFailed
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func runOne(ctx context.Context, conv func() (string, error), store resultcache.Results, book *cost.Book, tr *trace.Trace, keys, recs map[string]cache.Key, sp tracing, alt cache.Key, cutoff bool, p *load.Package, bin string, rf goFlags, stderr io.Writer) outcome {
	key, keyed := keys[p.ImportPath]
	if run, narrowed := rf.runs[p.ImportPath]; narrowed {
		rf.test = append(slices.Clone(rf.test), "-test.run="+run)
		keyed = false
	}
	rec, sourced := recs[p.ImportPath]
	sourced = sourced && keyed
	var linkedKey cache.Key
	if !rf.fresh && (!keyed || cutoff) {
		k, err := resultcache.BinaryKey(bin, rf.test)
		var cached outcome
		if err == nil && hit(store, k, p, rf, &cached) {
			if keyed {
				if err := promote(store, k, key); err != nil {
					fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
				}
			}
			return cached
		}
		switch {
		case err == nil && !keyed:
			key, keyed = k, true
		case err == nil:
			linkedKey = k
		}
	}
	logf := bin + ".log"
	convPath, err := conv()
	if err != nil {
		return outcome{output: []byte(err.Error() + "\n"), summary: "FAIL\t" + p.ImportPath + "\t[test2json]", failed: true}
	}
	var quit atomic.Bool
	killNote := func(err error) string {
		switch {
		case !quit.Load():
			return ""
		case errors.Is(err, exec.ErrWaitDelay) || isKilled(err):
			return fmt.Sprintf("*** Test killed: ran too long (%v).\n", rf.timeout()+quitGrace)
		}
		return fmt.Sprintf("*** Test killed with quit: ran too long (%v).\n", rf.timeout()+quitGrace)
	}
	coverArgs, coverEnv, profile := rf.coverRun(bin)
	var stops []context.CancelFunc
	defer func() {
		for _, stop := range stops {
			stop()
		}
	}()
	newCmd := func() *exec.Cmd {
		kill := rf.timeout()
		if rf.streams() {
			kill = 0
		}
		cmd, stop := guarded(ctx, kill, &quit, bin, slices.Concat(rf.test, rf.runArgs(p.ImportPath), coverArgs, []string{"-test.testlogfile=" + logf}))
		stops = append(stops, stop)
		cmd.Dir = p.Dir
		cmd.Env = commandEnv(rf.env, coverEnv)
		return cmd
	}
	tk, canTrace := sp.keys[p.ImportPath]
	canTrace = canTrace && keyed && !rf.fresh
	var out bytes.Buffer
	var spawned spawntrace.Trace
	traced := false
	var quiet bool
	plain := observe(&quiet)
	run := plain
	if canTrace {
		run = func(c *exec.Cmd) error {
			t, err := spawntrace.RunObserved(c, sp.roots, func(pid int) {
				if n, ok := waitedChildren(pid); ok {
					quiet = n == 0
				}
			})
			if errors.Is(err, spawntrace.ErrUnsupported) {
				return errUntraced
			}
			spawned, traced = t, true
			return err
		}
	}
	var start time.Time
	var cmd *exec.Cmd
	var runErr error
	for {
		out.Reset()
		start = time.Now()
		cmd, runErr = converted(exec.CommandContext(ctx, convPath, "-t", "-p", p.ImportPath), newCmd, p.ImportPath, rf.cover, rf.streams(), &out, run, plain, killNote)
		if runErr == nil || !traced || spawned.Complete {
			break
		}
		traced, run = false, plain
	}
	elapsed := time.Since(start).Seconds()
	if cmd != nil && cmd.ProcessState != nil {
		entry := cost.Entry{Seconds: elapsed, RSSKiB: peakKiB(cmd.ProcessState)}
		if k, ok := recs[p.ImportPath]; ok && runErr != nil && ctx.Err() == nil {
			entry.FailedKey = k.String()
		}
		book.Record(p.ImportPath, entry)
		tr.Add(trace.Test, p.ImportPath, elapsed, cpuSeconds(cmd.ProcessState), false)
		tr.Span(trace.Test, p.ImportPath, start, start.Add(time.Duration(elapsed*float64(time.Second))))
	}
	recordTests(book, tr, p.ImportPath, events(out.Bytes()))
	stream := out.Bytes()
	if runErr != nil {
		stream = dropPass(stream)
	}
	output := append(stream, finishJSON(stream, p.ImportPath, runErr != nil, elapsed)...)
	ins, logged := readLog(store, logf, p)
	if sourced && logged {
		if err := store.Record(rec, ins); err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
		}
	}
	if runErr != nil {
		var exit *exec.ExitError
		if !errors.As(runErr, &exit) {
			output = append(output, outputEvent(p.ImportPath, runErr.Error()+"\n")...)
		}
		return outcome{output: output, profile: readProfile(profile), summary: fmt.Sprintf("FAIL\t%s\t%.3fs", p.ImportPath, elapsed), failed: true}
	}
	stored := false
	note := noRun(output)
	coverage := ""
	if rf.cover {
		coverage = coverageOf(stream)
	}
	frag := readProfile(profile)
	result := resultcache.Result{Package: p.ImportPath, Output: output, Elapsed: elapsed, NoTests: note != "", Coverage: coverage, Profile: frag, HasProfile: profile != ""}
	if keyed && logged && !rf.fresh && (quiet || !sp.quietOnly) {
		k, in := key, ins
		if traced && spawned.Complete {
			k, in = tk, tracedInputs(store, ins, spawned, sp.roots, os.Environ())
		}
		err := store.Put(k, in, result)
		if err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
		}
		stored = err == nil
		if linkedKey != (cache.Key{}) {
			if err := store.Put(linkedKey, in, result); err != nil {
				fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
			}
		}
	}
	if quiet && logged && !rf.fresh && alt != (cache.Key{}) {
		if err := store.Put(alt, ins, result); err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
		}
	}
	return outcome{output: output, profile: frag, summary: fmt.Sprintf("ok  \t%s\t%.3fs%s%s", p.ImportPath, elapsed, coverage, note), stored: stored, quiet: quiet}
}

var errUntraced = errors.New("spawn tracing unavailable")

func promote(store resultcache.Results, from, to cache.Key) error {
	ins, ok := store.Inputs(from)
	if !ok {
		return nil
	}
	r, err := store.Get(from, true)
	if err != nil {
		return err
	}
	return store.Put(to, ins, r)
}

var plainRun = observe(nil)

func observe(quiet *bool) func(*exec.Cmd) error {
	return func(cmd *exec.Cmd) error {
		release, err := proc.Start(cmd)
		if err != nil {
			return err
		}
		if n, ok := waitedChildren(cmd.Process.Pid); ok && quiet != nil {
			*quiet = n == 0
		}
		err = cmd.Wait()
		release()
		return err
	}
}

func converted(conv *exec.Cmd, newCmd func() *exec.Cmd, pkg string, cover, streamed bool, out *bytes.Buffer, run, plain func(*exec.Cmd) error, killNote func(error) string) (*exec.Cmd, error) {
	in, err := conv.StdinPipe()
	if err != nil {
		return nil, err
	}
	conv.Stdout, conv.Stderr = out, out
	if err := conv.Start(); err != nil {
		return nil, err
	}
	t := &tail{w: in}
	if cover {
		t.cov = &coverScan{}
	}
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
		case errors.As(runErr, &exit) && (!exit.Exited() || t.n == 0 || streamed):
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
	in.Close()
	if err := conv.Wait(); err != nil && runErr == nil {
		return cmd, err
	}
	return cmd, runErr
}

type tail struct {
	w     io.Writer
	cov   *coverScan
	n     int64
	last  byte
	ended []byte
	none  bool
}

var noTestsWarning = []byte("\ntesting: warning: no tests to run\n")

func (t *tail) Write(b []byte) (int, error) {
	if t.cov != nil {
		_, _ = t.cov.Write(b)
	}
	if len(b) > 0 {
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

func (t *tail) coverage() string {
	if t.cov == nil {
		return ""
	}
	return t.cov.suffix()
}

func (t *tail) norun() string {
	if t.none {
		return " [no tests to run]"
	}
	return ""
}

func readLog(store resultcache.Results, logf string, p *load.Package) ([]resultcache.Input, bool) {
	log, err := os.ReadFile(logf)
	if err != nil {
		return nil, false
	}
	ins, err := store.ParseLog(log, p.Dir, literalFiles(p)...)
	return ins, err == nil
}

func report(w io.Writer, r outcome, rf goFlags) {
	if rf.json && len(r.output) > 0 {
		fmt.Fprintf(w, "%s", r.output)
		return
	}
	if (r.failed || rf.verbose) && !r.buildFailed {
		fmt.Fprintf(w, "%s", text(events(r.output), rf.verbose))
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
}

type buildEvent struct {
	ImportPath string `json:"ImportPath"`
	Action     string `json:"Action"`
	Output     string `json:"Output,omitempty"`
}

type frameEvent struct {
	Time        time.Time `json:"Time"`
	Action      string    `json:"Action"`
	Package     string    `json:"Package"`
	Elapsed     *float64  `json:"Elapsed,omitempty"`
	Output      string    `json:"Output,omitempty"`
	FailedBuild string    `json:"FailedBuild,omitempty"`
	OutputType  string    `json:"OutputType,omitempty"`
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

type failBlock struct {
	desc, text string
}

func buildFailed(pkg, msg string) outcome {
	var blocks []failBlock
	for line := range strings.Lines(msg) {
		if strings.HasPrefix(line, "# ") {
			blocks = append(blocks, failBlock{desc: strings.TrimSuffix(line[2:], "\n")})
		}
		if len(blocks) == 0 {
			blocks = append(blocks, failBlock{})
		}
		blocks[len(blocks)-1].text += strings.TrimSuffix(line, "\n") + "\n"
	}
	first := ""
	if len(blocks) > 0 {
		first = blocks[0].desc
	}
	return renderBuildFail(pkg, blocks, first)
}

func renderBuildFail(pkg string, blocks []failBlock, failedBuild string) outcome {
	now := time.Now()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for i, blk := range blocks {
		for line := range strings.Lines(blk.text) {
			_ = enc.Encode(buildEvent{ImportPath: blk.desc, Action: "build-output", Output: line})
		}
		if blk.desc != "" || i == len(blocks)-1 {
			_ = enc.Encode(buildEvent{ImportPath: blk.desc, Action: "build-fail"})
		}
	}
	summary := "FAIL\t" + pkg + " [build failed]"
	for _, e := range []any{
		event{Time: now, Action: "start", Package: pkg},
		frameEvent{Time: now, Action: "output", Package: pkg, Output: summary + "\n", OutputType: "frame"},
		frameEvent{Time: now, Action: "fail", Package: pkg, Elapsed: new(float64), FailedBuild: failedBuild},
	} {
		_ = enc.Encode(e)
	}
	return outcome{output: b.Bytes(), summary: summary, failed: true, buildFailed: true}
}

func loadFailure(ld loaded, p *load.Package) string {
	if ld.res == nil {
		return ""
	}
	queue := []*load.Package{p}
	for _, q := range ld.res.Packages {
		if q.ForTest == p.ImportPath {
			queue = append(queue, q)
		}
	}
	seen := map[*load.Package]bool{}
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		if seen[q] {
			continue
		}
		seen[q] = true
		if q.Err != nil {
			return q.ImportPath
		}
		queue = append(queue, q.Imported...)
	}
	return ""
}

func setupFailed(pkg, desc, text string) outcome {
	now := time.Now()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	if text != "" {
		for line := range strings.Lines(text + "\n") {
			_ = enc.Encode(buildEvent{ImportPath: desc, Action: "build-output", Output: line})
		}
	}
	for _, e := range []any{
		buildEvent{ImportPath: desc, Action: "build-fail"},
		event{Time: now, Action: "start", Package: pkg},
		frameEvent{Time: now, Action: "output", Package: pkg, Output: "FAIL\t" + pkg + " [setup failed]\n", OutputType: "frame"},
		frameEvent{Time: now, Action: "fail", Package: pkg, Elapsed: new(float64), FailedBuild: desc},
	} {
		_ = enc.Encode(e)
	}
	return outcome{output: b.Bytes(), summary: "FAIL\t" + pkg + " [setup failed]", failed: true}
}

func inertPackages(o options, spawners map[string]bool, links map[string]cache.Key) map[string]bool {
	kept := o.binaries()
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
