package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/resultcache"
	"github.com/versatile-sh/vxc/test/trace"
)

type outcome struct {
	output  []byte
	summary string
	failed  bool
	stored  bool
}

var saltEnv = []string{"GOVERSION", "GOROOT", "GOOS", "GOARCH", "GOAMD64", "GOARM", "GOARM64", "GO386", "GOPPC64", "GOMIPS", "GOMIPS64", "GORISCV64", "GOWASM",
	"GOEXPERIMENT", "GOFLAGS", "CGO_ENABLED", "CC", "CXX", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_FFLAGS", "CGO_LDFLAGS"}

func cachedTest(ctx context.Context, dir string, o options, pkgs []*load.Package, ld loaded, stdout, stderr io.Writer) int {
	rf := parseGoFlags(o.goFlags)
	rf.workers = o.res.workers(rf.workers, rf.pSet)
	rf.env = o.res.env(rf.workers)
	rf.runs = o.runs
	if !rf.cacheable {
		fmt.Fprintln(stderr, "vxtest: warning: a go test flag the result cache does not support; running go test without it")
		return goTest(ctx, dir, o, importPaths(pkgs), stdout, stderr)
	}
	store := o.results(ctx, dir)
	keys, links := resultKeys(rf, ld, pkgs)
	recs := recordKeys(rf, ld, pkgs)
	spawns := resultcache.Spawners(ld.res.Packages)
	results := make([]outcome, len(pkgs))
	var missed []*load.Package
	for i, p := range pkgs {
		switch k, ok := keys[p.ImportPath]; {
		case p.Err != nil && len(p.GoFiles)+len(p.TestGoFiles)+len(p.XTestGoFiles) == 0:
			results[i] = setupFailed(p)
		case len(p.TestGoFiles)+len(p.XTestGoFiles) == 0:
			results[i] = outcome{summary: "?   \t" + p.ImportPath + "\t[no test files]"}
		case ok && !rf.fresh && !spawns[p.ImportPath] && o.runs[p.ImportPath] == "" && hit(store, k, p, &results[i]):
			o.tr.Add(trace.Test, p.ImportPath, 0, 0, true)
		default:
			missed = append(missed, p)
		}
	}
	failed := false
	if len(missed) > 0 {
		ran, buildFailed, err := runMissed(ctx, dir, o, store, cost.Open(o.cache, store.Root), keys, recs, links, spawns, missed, rf, stripped(ld.env["GOFLAGS"]), stdout, stderr)
		if err != nil {
			fmt.Fprintln(stderr, "vxtest:", err)
			return 2
		}
		failed = buildFailed
		for i, p := range pkgs {
			if r, ok := ran[p.ImportPath]; ok {
				results[i] = r
			}
		}
	}
	for i, p := range pkgs {
		if results[i].summary == "" {
			continue
		}
		failed = failed || results[i].failed
		report(stdout, p.ImportPath, results[i], rf)
	}
	if failed {
		return 1
	}
	return 0
}

func resultKeys(rf goFlags, ld loaded, pkgs []*load.Package) (map[string]cache.Key, map[string]cache.Key) {
	return sourceKeys(rf, ld, pkgs, true)
}

func recordKeys(rf goFlags, ld loaded, pkgs []*load.Package) map[string]cache.Key {
	keys, _ := sourceKeys(rf, ld, pkgs, false)
	return keys
}

func sourceKeys(rf goFlags, ld loaded, pkgs []*load.Package, goMod bool) (map[string]cache.Key, map[string]cache.Key) {
	salt := rf.build()
	for _, k := range saltEnv {
		salt = append(salt, k+"="+ld.env[k])
	}
	if w := ld.env["GOWORK"]; w != "" && w != "off" {
		b, _ := os.ReadFile(w)
		salt = append(salt, "go.work="+string(b))
	}
	src := resultcache.Sources{ModCache: ld.env["GOMODCACHE"], Salt: salt, GoMod: goMod}
	links := src.Keys(testMains(ld.res.Packages, pkgs))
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

func hit(store resultcache.Results, k cache.Key, p *load.Package, out *outcome) bool {
	r, err := store.Get(k)
	if err != nil {
		return false
	}
	*out = outcome{output: r.Output, summary: "ok  \t" + p.ImportPath + "\t(cached)", stored: true}
	return true
}

func runMissed(ctx context.Context, dir string, o options, store resultcache.Results, book *cost.Book, keys, recs, links map[string]cache.Key, spawns map[string]bool, missed []*load.Package, rf goFlags, ldflags []string, stdout, stderr io.Writer) (map[string]outcome, bool, error) {
	kept := o.binaries()
	bins, err := kept.scratch()
	if err != nil {
		return nil, false, err
	}
	defer os.RemoveAll(bins)
	failed := false
	built := map[string]string{}
	var link []*load.Package
	for i, p := range missed {
		bin := filepath.Join(bins, "kept", strconv.Itoa(i), execName(p.ImportPath)+".test")
		if k, ok := links[p.ImportPath]; ok && kept.take(p.ImportPath, k, bin) {
			built[p.ImportPath] = bin
			o.tr.Add(trace.Link, p.ImportPath, 0, 0, true)
			continue
		}
		link = append(link, p)
	}
	for i, batch := range batches(link) {
		out := filepath.Join(bins, strconv.Itoa(i))
		graph := o.actionGraph()
		args := slices.Concat([]string{"test", "-c", "-o", out + string(filepath.Separator)}, graph.flag, rf.build(), ldflags, importPaths(batch))
		cmd := exec.CommandContext(ctx, "go", args...)
		cmd.Dir, cmd.Stderr, cmd.Env = dir, io.Discard, append(os.Environ(), o.cacheProgEnv()...)
		runErr := cmd.Run()
		graph.record(o.tr, cmd.ProcessState, trace.Go)
		if runErr != nil {
			failed = goTest(ctx, dir, o, importPaths(batch), stdout, stderr) != 0 || failed
			continue
		}
		for _, p := range batch {
			built[p.ImportPath] = filepath.Join(out, execName(p.ImportPath)+".test")
		}
	}
	var runnable []*load.Package
	for _, p := range missed {
		if _, ok := built[p.ImportPath]; ok {
			runnable = append(runnable, p)
		}
	}
	outs := make([]outcome, len(runnable))
	book.Schedule(importPaths(runnable), rf.workers, o.res.memBudgetKiB(), func(i int) {
		prf := rf
		prf.fresh = rf.fresh || spawns[runnable[i].ImportPath]
		outs[i] = runOne(ctx, store, book, o.tr, keys, recs, runnable[i], built[runnable[i].ImportPath], prf, stderr)
		if k, ok := links[runnable[i].ImportPath]; ok {
			if err := kept.keep(runnable[i].ImportPath, k, built[runnable[i].ImportPath]); err != nil {
				fmt.Fprintln(stderr, "vxtest: warning: test binary cache:", err)
			}
		}
	})
	if err := book.Save(); err != nil {
		fmt.Fprintln(stderr, "vxtest: warning: cost book:", err)
	}
	ran := map[string]outcome{}
	for i, p := range runnable {
		ran[p.ImportPath] = outs[i]
	}
	return ran, failed, nil
}

func runOne(ctx context.Context, store resultcache.Results, book *cost.Book, tr *trace.Trace, keys, recs map[string]cache.Key, p *load.Package, bin string, rf goFlags, stderr io.Writer) outcome {
	key, keyed := keys[p.ImportPath]
	if run, narrowed := rf.runs[p.ImportPath]; narrowed {
		rf.test = append(slices.Clone(rf.test), "-test.run="+run)
		keyed = false
	}
	rec, sourced := recs[p.ImportPath]
	sourced = sourced && keyed
	if !keyed && !rf.fresh {
		k, err := resultcache.BinaryKey(bin, rf.test)
		key, keyed = k, err == nil
		var cached outcome
		if keyed && hit(store, key, p, &cached) {
			return cached
		}
	}
	logf := bin + ".log"
	conv, err := test2json()
	if err != nil {
		return outcome{output: []byte(err.Error() + "\n"), summary: "FAIL\t" + p.ImportPath + "\t[test2json]", failed: true}
	}
	cmd := exec.CommandContext(ctx, bin, append(slices.Clone(rf.test), "-test.testlogfile="+logf)...)
	cmd.Dir = p.Dir
	if len(rf.env) > 0 {
		cmd.Env = append(os.Environ(), rf.env...)
	}
	var out bytes.Buffer
	start := time.Now()
	runErr := converted(exec.CommandContext(ctx, conv, "-t", "-p", p.ImportPath), cmd, p.ImportPath, &out)
	elapsed := time.Since(start).Seconds()
	if cmd.ProcessState != nil {
		book.Record(p.ImportPath, cost.Entry{Seconds: elapsed, RSSKiB: peakKiB(cmd.ProcessState)})
		tr.Add(trace.Test, p.ImportPath, elapsed, cpuSeconds(cmd.ProcessState), false)
		tr.Span(trace.Test, p.ImportPath, start, start.Add(time.Duration(elapsed*float64(time.Second))))
	}
	recordTests(book, tr, p.ImportPath, events(out.Bytes()))
	stream := out.Bytes()
	if runErr != nil {
		stream = failOpen(stream, p.ImportPath)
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
		return outcome{output: output, summary: fmt.Sprintf("FAIL\t%s\t%.3fs", p.ImportPath, elapsed), failed: true}
	}
	stored := false
	if keyed && logged && !rf.fresh {
		err := store.Put(key, ins, resultcache.Result{Package: p.ImportPath, Output: output, Elapsed: elapsed})
		if err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
		}
		stored = err == nil
	}
	return outcome{output: output, summary: fmt.Sprintf("ok  \t%s\t%.3fs", p.ImportPath, elapsed), stored: stored}
}

func converted(conv, cmd *exec.Cmd, pkg string, out *bytes.Buffer) error {
	in, err := conv.StdinPipe()
	if err != nil {
		return err
	}
	conv.Stdout, conv.Stderr = out, out
	if err := conv.Start(); err != nil {
		return err
	}
	t := &tail{w: in}
	cmd.Stdout, cmd.Stderr = t, t
	start := time.Now()
	runErr := cmd.Run()
	if runErr != nil {
		var exit *exec.ExitError
		switch {
		case errors.As(runErr, &exit) && (!exit.Exited() || t.n == 0):
			fmt.Fprintf(in, "%s\n", runErr)
		case t.n > 0 && t.last != '\n':
			fmt.Fprintln(in)
		}
		fmt.Fprintf(in, "\x16FAIL\t%s\t%.3fs\n", pkg, time.Since(start).Seconds())
	}
	in.Close()
	if err := conv.Wait(); err != nil && runErr == nil {
		return err
	}
	return runErr
}

type tail struct {
	w    io.Writer
	n    int64
	last byte
}

func (t *tail) Write(b []byte) (int, error) {
	if len(b) > 0 {
		t.n += int64(len(b))
		t.last = b[len(b)-1]
	}
	return t.w.Write(b)
}

func readLog(store resultcache.Results, logf string, p *load.Package) ([]resultcache.Input, bool) {
	log, err := os.ReadFile(logf)
	if err != nil {
		return nil, false
	}
	ins, err := store.ParseLog(log, p.Dir, literalFiles(p)...)
	return ins, err == nil
}

func report(w io.Writer, pkg string, r outcome, rf goFlags) {
	if rf.json && len(r.output) > 0 {
		fmt.Fprintf(w, "%s", r.output)
		return
	}
	if r.failed || rf.verbose {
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
	if dir := path.Dir(importPath); dir != "." && len(elem) > 1 && elem[0] == 'v' && strings.Trim(elem[1:], "0123456789") == "" {
		return path.Base(dir)
	}
	return elem
}

type event struct {
	Time    time.Time `json:"Time"`
	Action  string    `json:"Action"`
	Package string    `json:"Package"`
	Test    string    `json:"Test,omitempty"`
	Output  string    `json:"Output,omitempty"`
	Elapsed float64   `json:"Elapsed,omitempty"`
}

func finishJSON(stream []byte, pkg string, failed bool, elapsed float64) []byte {
	for line := range bytes.SplitSeq(stream, []byte("\n")) {
		var e event
		if json.Unmarshal(line, &e) == nil && e.Test == "" && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip") {
			return nil
		}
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

func failOpen(stream []byte, pkg string) []byte {
	var kept [][]byte
	var open []string
	for line := range bytes.SplitSeq(bytes.TrimSuffix(stream, []byte("\n")), []byte("\n")) {
		var e event
		if json.Unmarshal(line, &e) != nil {
			kept = append(kept, line)
			continue
		}
		switch {
		case e.Test == "" && e.Action == "pass":
			continue
		case e.Test != "" && e.Action == "run":
			open = append(open, e.Test)
		case e.Test != "" && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip"):
			open = slices.DeleteFunc(open, func(t string) bool { return t == e.Test })
		}
		kept = append(kept, line)
	}
	now := time.Now()
	for i := len(open) - 1; i >= 0; i-- {
		b, _ := json.Marshal(event{Time: now, Action: "fail", Package: pkg, Test: open[i]})
		kept = append(kept, b)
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

func setupFailed(p *load.Package) outcome {
	now := time.Now()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, e := range []any{
		map[string]string{"ImportPath": p.ImportPath, "Action": "build-output", "Output": "# " + p.ImportPath + "\n"},
		map[string]string{"ImportPath": p.ImportPath, "Action": "build-output", "Output": p.Err.Error() + "\n"},
		map[string]string{"ImportPath": p.ImportPath, "Action": "build-fail"},
		event{Time: now, Action: "start", Package: p.ImportPath},
		map[string]any{"Time": now, "Action": "output", "Package": p.ImportPath, "Output": "FAIL\t" + p.ImportPath + " [setup failed]\n", "OutputType": "frame"},
		map[string]any{"Time": now, "Action": "fail", "Package": p.ImportPath, "Elapsed": 0, "FailedBuild": p.ImportPath},
	} {
		_ = enc.Encode(e)
	}
	return outcome{output: b.Bytes(), summary: "FAIL\t" + p.ImportPath + " [setup failed]", failed: true}
}
