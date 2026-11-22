package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

type runFlags struct {
	build, test   []string
	json, verbose bool
	workers       int
}

var testValueFlags = map[string]string{"run": "run", "skip": "skip", "timeout": "timeout", "parallel": "parallel", "cpu": "cpu", "shuffle": "shuffle"}

func splitFlags(flags []string) (runFlags, bool) {
	r := runFlags{workers: runtime.GOMAXPROCS(0)}
	timeout := "10m0s"
	for i := 0; i < len(flags); i++ {
		name, val, hasVal := strings.Cut(strings.TrimLeft(flags[i], "-"), "=")
		if !strings.HasPrefix(flags[i], "-") {
			return r, false
		}
		next := func() string {
			if hasVal {
				return val
			}
			i++
			if i < len(flags) {
				return flags[i]
			}
			return ""
		}
		switch name {
		case "tags":
			r.build = append(r.build, "-tags="+next())
		case "race":
			r.build = append(r.build, "-race")
		case "json":
			r.json = true
		case "v":
			r.verbose = true
		case "short":
			r.test = append(r.test, "-test.short")
		case "count":
			if v := next(); v != "1" {
				return r, false
			}
		case "p":
			n, err := strconv.Atoi(next())
			if err != nil || n < 1 {
				return r, false
			}
			r.workers = n
		case "timeout":
			timeout = next()
		default:
			f, ok := testValueFlags[name]
			if !ok {
				return r, false
			}
			r.test = append(r.test, "-test."+f+"="+next())
		}
	}
	r.test = append(r.test, "-test.paniconexit0", "-test.timeout="+timeout)
	switch {
	case r.json:
		r.test = append(r.test, "-test.v=test2json")
	case r.verbose:
		r.test = append(r.test, "-test.v=true")
	}
	return r, true
}

type outcome struct {
	output  []byte
	summary string
	failed  bool
}

func cachedTest(ctx context.Context, dir string, o options, pkgs, universe []*load.Package, stdout, stderr io.Writer) int {
	rf, ok := splitFlags(o.goFlags)
	if !ok {
		fmt.Fprintln(stderr, "vxtest: warning: a go test flag the result cache does not support; running go test without it")
		return goTest(ctx, dir, o.goFlags, importPaths(pkgs), stdout, stderr)
	}
	root := dir
	if top, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--show-toplevel").Output(); err == nil {
		root = strings.TrimSpace(string(top))
	}
	store := resultcache.Store{Dir: o.cache, Root: real(root), Ignore: resultcache.DefaultIgnore}
	bins, err := os.MkdirTemp("", "vxtest-bin-")
	if err != nil {
		fmt.Fprintln(stderr, "vxtest:", err)
		return 2
	}
	defer os.RemoveAll(bins)
	failed := false
	var tested []*load.Package
	for _, p := range pkgs {
		if len(p.TestGoFiles)+len(p.XTestGoFiles) > 0 {
			tested = append(tested, p)
		}
	}
	built := map[string]string{}
	for i, batch := range batches(tested) {
		out := filepath.Join(bins, strconv.Itoa(i))
		args := append(append([]string{"test", "-c", "-o", out + string(filepath.Separator)}, rf.build...), importPaths(batch)...)
		cmd := exec.CommandContext(ctx, "go", args...)
		cmd.Dir, cmd.Stderr = dir, io.Discard
		if cmd.Run() != nil {
			if goTest(ctx, dir, o.goFlags, importPaths(batch), stdout, stderr) != 0 {
				failed = true
			}
			continue
		}
		for _, p := range batch {
			built[p.ImportPath] = filepath.Join(out, execName(p.ImportPath)+".test")
		}
	}
	results := make([]chan outcome, len(pkgs))
	sem := make(chan struct{}, rf.workers)
	var wg sync.WaitGroup
	for i, p := range pkgs {
		results[i] = make(chan outcome, 1)
		bin, ok := built[p.ImportPath]
		if !ok {
			if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 {
				results[i] <- outcome{summary: "?   \t" + p.ImportPath + "\t[no test files]"}
			} else {
				results[i] <- outcome{}
			}
			continue
		}
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] <- runOne(ctx, store, p, bin, rf, stderr)
		})
	}
	for i, p := range pkgs {
		r := <-results[i]
		if r.summary == "" {
			continue
		}
		failed = failed || r.failed
		report(ctx, stdout, p.ImportPath, r, rf)
	}
	wg.Wait()
	if failed {
		return 1
	}
	return 0
}

func runOne(ctx context.Context, store resultcache.Store, p *load.Package, bin string, rf runFlags, stderr io.Writer) outcome {
	key, err := resultcache.BinaryKey(bin, rf.test)
	if err == nil {
		if r, err := store.Get(key); err == nil {
			return outcome{output: r.Output, summary: "ok  \t" + p.ImportPath + "\t(cached)"}
		}
	}
	logf := bin + ".log"
	cmd := exec.CommandContext(ctx, bin, append(append([]string{}, rf.test...), "-test.testlogfile="+logf)...)
	var out bytes.Buffer
	cmd.Dir, cmd.Stdout, cmd.Stderr = p.Dir, &out, &out
	start := time.Now()
	runErr := cmd.Run()
	elapsed := time.Since(start).Seconds()
	if runErr != nil {
		var exit *exec.ExitError
		if !errors.As(runErr, &exit) {
			fmt.Fprintf(&out, "%v\n", runErr)
		}
		return outcome{output: out.Bytes(), summary: fmt.Sprintf("FAIL\t%s\t%.3fs", p.ImportPath, elapsed), failed: true}
	}
	if key != "" {
		if log, err := os.ReadFile(logf); err == nil {
			if ins, err := store.ParseLog(log, p.Dir); err == nil {
				if err := store.Put(key, ins, resultcache.Result{Package: p.ImportPath, Output: out.Bytes(), Elapsed: elapsed}); err != nil {
					fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
				}
			}
		}
	}
	return outcome{output: out.Bytes(), summary: fmt.Sprintf("ok  \t%s\t%.3fs", p.ImportPath, elapsed)}
}

func report(ctx context.Context, w io.Writer, pkg string, r outcome, rf runFlags) {
	if rf.json {
		cmd := exec.CommandContext(ctx, "go", "tool", "test2json", "-t", "-p", pkg)
		cmd.Stdin = io.MultiReader(bytes.NewReader(r.output), strings.NewReader(r.summary+"\n"))
		cmd.Stdout, cmd.Stderr = w, w
		if cmd.Run() == nil {
			return
		}
	}
	if r.failed || rf.verbose {
		w.Write(r.output)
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
	if dir := path.Dir(importPath); dir != "." && len(elem) > 1 && elem[0] == 'v' && strings.Trim(elem[1:], "0123456789") == "" {
		return path.Base(dir)
	}
	return elem
}
