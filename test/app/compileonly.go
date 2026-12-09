package app

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
)

const compileOnlyFallback = "-c with a flag or a package set the native compile-only build does not handle"

type testOutput struct {
	path      string
	dir, null bool
}

func compileArgs(flags []string) ([]string, string, bool) {
	var rest []string
	out := ""
	for i := 0; i < len(flags); i++ {
		f := flags[i]
		if !strings.HasPrefix(f, "-") {
			return nil, "", false
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(f, "-"), "=")
		name = testAlias(name)
		switch name {
		case "c":
			continue
		case "o":
			if !hasVal {
				if i+1 >= len(flags) {
					return nil, "", false
				}
				i++
				val = flags[i]
			}
			out = val
			continue
		}
		rule, known := goTestFlags[name]
		if !known {
			return nil, "", false
		}
		rest = append(rest, f)
		if rule.value && !hasVal {
			if i+1 >= len(flags) {
				return nil, "", false
			}
			i++
			val = flags[i]
			rest = append(rest, val)
		}
		var probe goFlags
		if !rule.apply(&probe, val) {
			return nil, "", false
		}
	}
	return rest, out, true
}

func outputOf(o, cwd string) testOutput {
	out := testOutput{path: o}
	switch {
	case o == "":
	case strings.HasSuffix(o, "/") || strings.HasSuffix(o, string(os.PathSeparator)):
		out.dir = true
	case o == os.DevNull:
		out.null = true
	default:
		if fi, err := os.Stat(absUnder(cwd, o)); err == nil && fi.IsDir() {
			out.dir = true
		}
	}
	return out
}

func absUnder(cwd, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(cwd, p)
}

func (t testOutput) target(cwd, name string) string {
	switch {
	case t.path == "":
		return filepath.Join(cwd, name)
	case t.dir:
		return filepath.Join(absUnder(cwd, t.path), name)
	case t.null:
		return ""
	}
	return absUnder(cwd, t.path)
}

func (t testOutput) refuse(pkgs []*load.Package) string {
	if len(pkgs) < 2 || t.path == os.DevNull {
		return ""
	}
	if t.path != "" && !t.dir {
		return fmt.Sprintf("with multiple packages, -o must refer to a directory or %s\n", os.DevNull)
	}
	byName := map[string][]string{}
	for _, p := range pkgs {
		name := execName(p.ImportPath) + ".test"
		byName[name] = append(byName[name], p.ImportPath)
	}
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		if paths := byName[name]; len(paths) > 1 {
			fmt.Fprintf(&b, "cannot write test binary %s for multiple packages:\n%s\n", name, strings.Join(paths, "\n"))
		}
	}
	return b.String()
}

type compiled struct {
	bin, msg string
	setup    bool
}

func compileOnlyRun(ctx context.Context, dir string, o options, stdout, stderr io.Writer) int {
	rest, out, ok := compileArgs(o.goFlags)
	if !ok {
		return goTest(ctx, dir, o, o.patterns, stdout, stderr, compileOnlyFallback)
	}
	if o.build != "native" {
		return goTest(ctx, dir, o, o.patterns, stdout, stderr, "-build "+o.build)
	}
	ld, err := loadPackages(ctx, dir, o)
	if err != nil {
		return loadFailed(err, stderr)
	}
	if ld.res == nil {
		return loadFailed(fmt.Errorf("no package list"), stderr)
	}
	rf := flagsFrom(ld.env, rest)
	if len(ld.universe) == 0 || rf.whole() || rf.outputdirSet {
		return goTest(ctx, dir, o, o.patterns, stdout, stderr, compileOnlyFallback)
	}
	rf.workers = o.res.workers(rf.workers, rf.pSet)
	rf.workDir, rf.goCache, rf.cmdline, rf.compileOnly = absDir(dir), ld.env["GOCACHE"], cmdlineOf(ld), true
	if msg := vetUsage(rf.vet); msg != "" {
		fmt.Fprint(stderr, msg)
		return 2
	}
	ldflags := rf.linkArgs(ld.env["GOFLAGS"], true)
	in, ok := nativeInstrument(rf, ldflags)
	if !ok {
		return goTest(ctx, dir, o, o.patterns, stdout, stderr, "a build flag the native build does not handle")
	}
	fmt.Fprint(stderr, ld.warn)
	pkgs := ld.universe
	dest := outputOf(out, rf.workDir)
	if msg := dest.refuse(pkgs); msg != "" {
		fmt.Fprint(stderr, msg)
		return 1
	}
	scratch, err := o.binaries().scratch()
	if err != nil {
		fmt.Fprintln(stderr, "vxtest:", err)
		return 2
	}
	defer os.RemoveAll(scratch)
	vetCtx, stopVet := context.WithCancel(ctx)
	defer stopVet()
	o.vetting = nativeVet(vetCtx, dir, o, rf, ldflags, pkgs, make([]bool, len(pkgs)), coverTools{}, stderr)
	tested := slices.DeleteFunc(slices.Clone(pkgs), func(p *load.Package) bool {
		return len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 && (p.Err == nil || len(p.GoFiles) == 0)
	})
	built, why := compileBatches(ctx, scratch, tested, in, rf, o)
	if len(why) > 0 {
		stopVet()
		o.vetting.builtByGo(pkgs)
		o.vetting.finish()
		return goTest(ctx, dir, o, o.patterns, stdout, stderr, why...)
	}
	code := o.reportCompiled(pkgs, built, dest, rf, stdout, stderr)
	o.vetting.finish()
	return code
}

func compileBatches(ctx context.Context, scratch string, pkgs []*load.Package, in build.Instrument, rf goFlags, o options) (map[*load.Package]compiled, []string) {
	e, _ := nativeEnvFlags(rf.envGoFlags)
	nr := nativeRun{gate: make(chan struct{}, max(1, rf.workers)), objs: o.objects(rf.goCache), env: o.cacheProgEnv(), cwd: rf.workDir, fails: &compileFails{}}
	built := map[*load.Package]compiled{}
	var why []string
	var mu sync.Mutex
	var wg sync.WaitGroup
	for n, batch := range batches(pkgs) {
		wg.Go(func() {
			dst := filepath.Join(scratch, strconv.Itoa(n))
			if err := os.MkdirAll(dst, 0o750); err != nil {
				mu.Lock()
				why = append(why, "native build error: "+err.Error())
				mu.Unlock()
				return
			}
			left, reasons, failed := nativeBuild(ctx, dst, batch, in, rf.pgoMode(e.pgo) == "auto", nr)
			mu.Lock()
			defer mu.Unlock()
			why = append(why, reasons...)
			for _, p := range batch {
				switch msg, bad := failed[p]; {
				case slices.Contains(left, p):
				case bad:
					built[p] = compiled{msg: msg, setup: nr.fails.setupFailed(p.ImportPath)}
				default:
					built[p] = compiled{bin: filepath.Join(dst, execName(p.ImportPath)+".test")}
				}
			}
		})
	}
	wg.Wait()
	slices.Sort(why)
	return built, why
}

func (o options) reportCompiled(pkgs []*load.Package, built map[*load.Package]compiled, dest testOutput, rf goFlags, stdout, stderr io.Writer) int {
	var setupOut, setupErr, rest, restErr strings.Builder
	failed, testFailed := false, false
	setup := func(r outcome, text string) {
		failed = true
		if rf.json {
			setupOut.Write(r.output)
			return
		}
		if text != "" {
			setupErr.WriteString(text + "\n")
		}
		setupOut.WriteString(r.summary + "\n")
	}
	buildOutput := func(blocks []failBlock) {
		failed, testFailed = true, true
		if rf.json {
			rest.Write(buildEvents(blocks))
			return
		}
		for _, b := range blocks {
			restErr.WriteString(b.text)
		}
	}
	for _, p := range pkgs {
		c, isTest := built[p]
		switch {
		case p.Err != nil && len(p.GoFiles)+len(p.TestGoFiles)+len(p.XTestGoFiles) == 0:
			text := "# " + p.ImportPath + "\n" + p.Err.Error()
			setup(setupFailed(p.ImportPath, p.ImportPath, jsonOnly(rf.json, text)), text)
		case !isTest:
			r := noTestFiles(p.ImportPath, rf.json)
			if blocks := o.vetting.verdict(p.ImportPath); len(blocks) > 0 {
				failed = true
				r = renderBuildFail(p.ImportPath, blocks, blocks[len(blocks)-1].desc)
				if !rf.json {
					for _, b := range blocks {
						restErr.WriteString(b.text)
					}
				}
			}
			if rf.json {
				rest.Write(r.output)
			} else {
				rest.WriteString(r.summary + "\n")
			}
		case c.setup:
			setup(setupFailed(p.ImportPath, p.ImportPath+".test", jsonOnly(rf.json, c.msg)), c.msg)
		case c.msg != "":
			buildOutput(blockList(c.msg))
		default:
			if blocks := o.vetting.verdict(p.ImportPath); len(blocks) > 0 {
				buildOutput(blocks)
				continue
			}
			if t := dest.target(rf.workDir, execName(p.ImportPath)+".test"); t != "" {
				if err := install(c.bin, t); err != nil {
					failed, testFailed = true, true
					restErr.WriteString("go: " + err.Error() + "\n")
				}
			}
		}
	}
	fmt.Fprint(stderr, setupErr.String(), restErr.String())
	fmt.Fprint(stdout, setupOut.String(), rest.String())
	if failed && !testFailed && !rf.json {
		fmt.Fprintln(stdout, "FAIL")
	}
	if failed {
		return 1
	}
	return 0
}

func jsonOnly(asJSON bool, text string) string {
	if asJSON {
		return text
	}
	return ""
}

func install(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if os.Rename(src, dst) == nil {
		return nil
	}
	return keepBinary(src, dst)
}
