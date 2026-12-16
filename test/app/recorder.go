package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const runVersion = 1

type recorder struct {
	agent    bool
	cwd      string
	root     string
	cache    string
	start    time.Time
	patterns []string
	mu       sync.Mutex
	stream   bytes.Buffer
	failed   []event
	captured bool
	outside  []string
	plan     *Plan
	ld       loaded
}

func newRecorder(o options, dir string, start time.Time) *recorder {
	return &recorder{agent: o.format == "agent" && !o.dry, cwd: resolveLinks(dir), root: o.root, cache: o.cache, start: start, patterns: o.patterns}
}

func (r *recorder) Write(b []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stream.Write(b)
}

func (r *recorder) setPlan(p Plan) {
	if r != nil {
		r.plan = &p
	}
}

func (r *recorder) setLoaded(ld loaded) {
	if r != nil {
		r.ld = ld
	}
}

func (r *recorder) outcome(o outcome) {
	if r == nil || r.agent {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.captured = true
	if o.failed {
		r.failed = append(r.failed, events(o.stream())...)
	}
}

type lineTap struct {
	w io.Writer
	r *recorder
}

func (t lineTap) Write(b []byte) (int, error) {
	for l := range strings.SplitSeq(string(b), "\n") {
		if strings.HasPrefix(l, "vxtest: FAIL ") {
			t.r.mu.Lock()
			t.r.outside = append(t.r.outside, strings.TrimPrefix(l, "vxtest: FAIL "))
			t.r.mu.Unlock()
		}
	}
	return t.w.Write(b)
}

func (r *recorder) stderr(w io.Writer) io.Writer {
	if r.agent {
		return lineTap{w: w, r: r}
	}
	return w
}

func (r *recorder) context() RunContext {
	dirs := map[string]string{}
	for _, p := range r.ld.universe {
		dirs[p.ImportPath] = p.Dir
	}
	return RunContext{Root: r.root, Cwd: r.cwd, Dirs: dirs}
}

func (r *recorder) selected() ([]string, bool) {
	switch {
	case r.plan != nil && !r.plan.Result.All:
		out := make([]string, 0, len(r.plan.Result.Selected))
		for _, s := range r.plan.Result.Selected {
			out = append(out, s.Package)
		}
		return out, false
	case r.ld.universe != nil:
		return importPaths(r.ld.universe), true
	}
	return slices.Clone(r.patterns), true
}

func (r *recorder) build(code int) Run {
	run := Run{Schema: RunSchema, Version: runVersion, Exit: code, Wall: time.Since(r.start).Seconds(), Failures: []Failure{}}
	run.Selected, run.All = r.selected()
	if r.agent {
		counts, failures, text := FailuresOf(r.stream.Bytes(), r.context())
		run.Counts, run.Failures, run.Text = &counts, append(run.Failures, failures...), text
	} else {
		var stream bytes.Buffer
		enc := json.NewEncoder(&stream)
		for _, e := range r.failed {
			_ = enc.Encode(e)
		}
		_, failures, text := FailuresOf(stream.Bytes(), r.context())
		run.Failures, run.Text = append(run.Failures, failures...), text
		if code != 0 && !r.captured {
			run.Note = "go test ran without the result cache: its failures were printed, not kept"
		}
	}
	for _, l := range r.outside {
		pkg, _, _ := strings.Cut(l, ":")
		run.Failures = append(run.Failures, Failure{Kind: "outside", Package: pkg, Message: strings.TrimSpace(strings.TrimPrefix(l, pkg+":")), Rerun: "vxtest " + r.context().pkgArg(pkg)})
	}
	return run
}

func (r *recorder) finish(code int, stdout io.Writer) int {
	if r == nil {
		return code
	}
	run := r.build(code)
	if r.agent {
		if err := RenderAgent(stdout, run); err != nil {
			return 2
		}
	}
	if r.cache != "" {
		_ = saveRun(lastRunPath(r.cache, r.root), run)
	}
	return code
}

func lastRunPath(cacheDir, root string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(cacheDir, "last", hex.EncodeToString(sum[:])+".json")
}

func saveRun(path string, run Run) error {
	raw, err := json.Marshal(run)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".last-")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(raw)
	if err := errors.Join(werr, tmp.Close()); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func loadRun(path string) (Run, error) {
	var run Run
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return run, err
	}
	if err := json.Unmarshal(raw, &run); err != nil {
		return run, err
	}
	if run.Schema == "" {
		run.Schema = RunSchema
	}
	return run, nil
}

// LastCmd runs vxtest last in dir: it reprints the failures of the last run from what that run stored, and runs nothing.
func LastCmd(ctx context.Context, dir string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vxtest last", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "text", "agent, json or text")
	cacheDir := fs.String("cache", defaultCache(envFrom(ctx)), "directory of the result cache")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if v, ok := configValue(dir, "cache"); ok && getenv(ctx, envOf["cache"]) == "" && !isSet(fs, "cache") {
		*cacheDir = v
	}
	if !slices.Contains([]string{"agent", "json", "text"}, *format) {
		fmt.Fprintf(stderr, "vxtest last: unknown format %q: agent, json or text\n", *format)
		return 2
	}
	run, err := loadRun(lastRunPath(*cacheDir, repoRoot(ctx, dir)))
	if err != nil {
		fmt.Fprintln(stderr, "vxtest last: no recorded run:", err)
		return 2
	}
	switch *format {
	case "agent":
		if RenderAgent(stdout, run) != nil {
			return 2
		}
	case "json":
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", " ")
		if enc.Encode(run) != nil {
			return 2
		}
	default:
		renderText(stdout, run)
	}
	return 0
}

func renderText(w io.Writer, run Run) {
	if run.Text != "" {
		fmt.Fprint(w, run.Text)
	}
	for _, f := range run.Failures {
		if f.Kind == "outside" {
			fmt.Fprintf(w, "FAIL\t%s\t%s\n", f.Package, f.Message)
		}
	}
	switch {
	case run.Note != "":
		fmt.Fprintln(w, run.Note)
	case len(run.Failures) == 0:
		fmt.Fprintf(w, "no failures in the last run (exit %d)\n", run.Exit)
	}
}
