package corpus

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Config locates everything a run needs; every directory is private to the run.
type Config struct {
	Work, Bin, Tools          string
	Manifest, Results         string
	From, To                  int
	ModCacheMax, GoCacheMax   int64
	WipeEvery                 int
	TypedMaxZip               int64
	WipeModCache, WipeGoCache func() error
}

type runner struct {
	cfg      Config
	self     string
	log      io.Writer
	env      []string
	fmtLimit time.Duration
}

func sanitize(s string) string { return regexp.MustCompile(`[^A-Za-z0-9._-]`).ReplaceAllString(s, "_") }

// sub runs a command in its own process group under a deadline and reports whether the deadline killed it.
func subRun(parent context.Context, limit time.Duration, dir string, env []string, name string, args ...string) (stdout, stderr []byte, code int, timedOut bool) {
	ctx, cancel := context.WithTimeout(parent, limit)
	defer cancel()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = dir, append(os.Environ(), env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Start(); err != nil {
		return nil, []byte(err.Error()), -1, false
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		err = <-done
		timedOut = true
	}
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	return out.Bytes(), errb.Bytes(), code, timedOut
}

func dirSize(path string) int64 {
	var n int64
	_ = filepath.WalkDir(path, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// Run walks the manifest from From to To, one module at a time, and appends a Result per tool and peer to Results.
func Run(ctx context.Context, cfg Config, log io.Writer) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	r := &runner{cfg: cfg, self: self, log: log}
	r.env = []string{"GOMODCACHE=" + filepath.Join(cfg.Work, "modcache"), "GOCACHE=" + filepath.Join(cfg.Work, "gocache"),
		"GOTMPDIR=" + filepath.Join(cfg.Work, "gotmp"), "GOMAXPROCS=2", "GOTOOLCHAIN=local", "GOWORK=off", "GOSUMDB=off", "GOFLAGS=-modcacherw",
		"PATH=" + cfg.Tools + ":" + os.Getenv("PATH")}
	f, err := os.Open(cfg.Manifest)
	if err != nil {
		return err
	}
	defer f.Close()
	var entries []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var e Entry
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			entries = append(entries, e)
		}
	}
	done := map[string]bool{}
	if old, err := os.ReadFile(cfg.Results); err == nil {
		for _, l := range strings.Split(string(old), "\n") {
			var x Result
			if json.Unmarshal([]byte(l), &x) == nil {
				done[x.Module+"@"+x.Version] = true
			}
		}
	}
	out, err := os.OpenFile(cfg.Results, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	n := 0
	for i, e := range entries {
		if i < cfg.From || (cfg.To > 0 && i >= cfg.To) || done[e.Key()] {
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		for _, res := range r.module(ctx, e) {
			res.Module, res.Version = e.Module, e.Version
			if err := enc.Encode(res); err != nil {
				return err
			}
		}
		n++
		fmt.Fprintf(log, "%d/%d %s done\n", i+1, len(entries), e.Key())
		r.hygiene(n)
	}
	return nil
}

func (r *runner) hygiene(n int) {
	mod, gc := filepath.Join(r.cfg.Work, "modcache"), filepath.Join(r.cfg.Work, "gocache")
	if n%r.cfg.WipeEvery == 0 || dirSize(gc) > r.cfg.GoCacheMax {
		_ = exec.Command("go", "clean", "-cache").Run()
		_ = os.RemoveAll(gc)
	}
	if dirSize(mod) > r.cfg.ModCacheMax {
		_ = os.RemoveAll(mod)
	}
}

func (r *runner) module(ctx context.Context, e Entry) []Result {
	mods := filepath.Join(r.cfg.Work, "mods")
	dir := filepath.Join(mods, sanitize(e.Key()))
	defer os.RemoveAll(dir)
	fail := func(detail string) []Result {
		return []Result{{Tool: "fetch", Peer: "proxy", Status: Crash, Detail: detail}}
	}
	if part, ok := strings.CutPrefix(e.Module, "go.dev/goroot/"); ok {
		return r.goroot(ctx, dir, e, part)
	}
	net := []string{"GOPROXY=https://proxy.golang.org"}
	out, errb, code, to := subRun(ctx, 5*time.Minute, r.cfg.Work, net, "go", "mod", "download", "-json", e.Key())
	var dl struct{ Dir, GoMod string }
	if code != 0 || to || json.Unmarshal(out, &dl) != nil || dl.Dir == "" {
		return fail(fmt.Sprintf("go mod download: %.200s", errb))
	}
	_ = os.RemoveAll(dir)
	if _, e2, c, _ := subRun(ctx, 5*time.Minute, r.cfg.Work, nil, "cp", "-r", dl.Dir, dir); c != 0 {
		return fail("copy: " + string(e2))
	}
	_ = exec.Command("chmod", "-R", "u+w", dir).Run()
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		if b, err := os.ReadFile(dl.GoMod); err == nil {
			_ = os.WriteFile(filepath.Join(dir, "go.mod"), b, 0o644)
		}
	}
	subRun(ctx, 6*time.Minute, dir, append(net, "GOFLAGS=-mod=mod -modcacherw"), "go", "mod", "download")
	_ = os.RemoveAll(filepath.Join(dir, ".git"))

	r.keepSeeds(dir, e)

	offline := []string{"GOPROXY=off", "GOFLAGS=-mod=mod -modcacherw"}
	var res []Result
	stage := func(tool, peer string, limit time.Duration, extra ...string) Result {
		start := time.Now()
		o, eb, c, to := subRun(ctx, limit, dir, append(slicesConcat(offline, extra), "VXTEST_BIN="+filepath.Join(r.cfg.Bin, "vxtest")), r.self, "stage", tool, dir)
		x := Result{Tool: tool, Peer: peer}
		switch {
		case to:
			x.Status = Timeout
		case c != 0 || json.Unmarshal(o, &x) != nil:
			x.Status, x.Detail = Crash, fmt.Sprintf("exit %d: %.300s", c, eb)
		}
		x.Tool, x.Peer, x.Secs = tool, peer, time.Since(start).Seconds()
		return finish(x)
	}
	res = append(res, stage("parse", "go/parser", 10*time.Minute), stage("load", "go-list", 10*time.Minute))
	listClean := res[1].Status == Pass && strings.Contains(res[1].Detail, "go list clean")
	res = append(res, r.fmtStage(ctx, dir, e)...)
	res = append(res, r.lintStage(ctx, dir, listClean && e.ZipBytes <= r.cfg.TypedMaxZip)...)
	st := stage("select", "reverse-import closure", 10*time.Minute)
	res = append(res, st, stage("exec", "go-test", 8*time.Minute))
	if mutateModule(dir, e) > 0 {
		for _, m := range r.lintStage(ctx, dir, false)[:2] {
			m.Tool += " on mutated files"
			res = append(res, m)
		}
	}
	return res
}

func slicesConcat(a, b []string) []string { return append(append([]string{}, a...), b...) }

// finish sets Status from the counts a stage reported.
func finish(x Result) Result {
	if x.Status != "" && x.Status != Pass {
		return x
	}
	switch {
	case x.Crashes > 0:
		x.Status = Crash
	case x.Divergent > 0:
		x.Status = Diff
	case x.Detail != "" && x.Files == 0 && x.Equal == 0 && strings.Contains(x.Detail, "packages with tests"):
		x.Status = Skip
	default:
		x.Status = Pass
	}
	return x
}

var fmtPeers = map[string]string{"gofmt": "gofmt -s", "gofumpt": "gofumpt", "goimports": "goimports", "gci": "gci", "all": "chain gofmt+gofumpt+goimports+gci", "golines": "golines", "all-golines": "chain + golines"}

func (r *runner) fmtStage(ctx context.Context, dir string, e Entry) []Result {
	name := filepath.Base(dir)
	work := filepath.Join(r.cfg.Work, "fmtwork")
	_ = os.RemoveAll(work)
	defer os.RemoveAll(work)
	_ = os.MkdirAll(work, 0o755)
	start := time.Now()
	bin := filepath.Join(r.cfg.Bin, "fmtparity.test")
	tdir := filepath.Join(r.cfg.Work, "wt", "fmt", "internal", "paritytest")
	env := []string{"VX_FMT_CORPUS=" + filepath.Dir(dir), "VX_FMT_CORPORA=" + name, "VX_FMT_TOOLS=" + r.cfg.Tools, "VX_FMT_WORK=" + work, "VX_FMT_INPUTS=original", "GOPROXY=off"}
	limit := max(r.fmtLimit, 10*time.Minute)
	_, _, _, to := subRun(ctx, limit, tdir, env, bin, "-test.run", "TestDifferential/^"+regexp.QuoteMeta(name)+"$/", "-test.timeout", (limit - time.Minute).String())
	var rows []struct {
		Profile                 string
		Files, Diffs, Divergent int
		First                   string `json:"first_diff"`
	}
	data, _ := os.ReadFile(filepath.Join(work, "parity.json"))
	_ = json.Unmarshal(data, &rows)
	var out []Result
	secs := time.Since(start).Seconds()
	for p, peer := range fmtPeers {
		x := Result{Tool: "vxfmt", Peer: peer, Secs: secs}
		found := false
		for _, row := range rows {
			if row.Profile != p {
				continue
			}
			found = true
			x.Files, x.Equal, x.Divergent = row.Files, row.Files-row.Diffs-row.Divergent, row.Diffs
			if row.Diffs > 0 {
				x.Diffs = []string{"first differing file: " + row.First}
			}
			if row.Divergent > 0 {
				x.Detail = fmt.Sprintf("%d files differ by the listed gci stdlib-section divergence", row.Divergent)
			}
		}
		switch {
		case !found && to:
			x.Status = Timeout
		case !found:
			x.Status, x.Detail = Crash, "no result row"
		default:
			x = finish(x)
		}
		out = append(out, x)
	}
	return out
}

var subtest = regexp.MustCompile(`^(\s*)--- (PASS|FAIL|SKIP): (\S+)`)

// lintStage runs the lint parity tests; the typed ones only when go list sees the module whole.
func (r *runner) lintStage(ctx context.Context, dir string, typed bool) []Result {
	groups := []struct{ test, tool, peer string }{
		{"TestGolangciRulesMatchGolangciLint", "vxlint", "golangci-lint"},
		{"TestDocCommentMatchesGolangciRevive", "vxlint doc-comment", "golangci-lint revive"},
		{"TestDocCommentMatchesRevive", "vxlint doc-comment", "revive"},
	}
	if typed {
		groups = append(groups,
			struct{ test, tool, peer string }{"TestTypedGovetMatchesGolangciLint", "vxlint -typed govet", "golangci-lint govet"},
			struct{ test, tool, peer string }{"TestTypedGoVetAnalyzersMatchGoVet", "vxlint -typed govet", "go vet"},
			struct{ test, tool, peer string }{"TestTypedStaticcheckMatchesStaticcheckAndGolangciLint", "vxlint -typed staticcheck", "staticcheck + golangci-lint"})
	}
	bin := filepath.Join(r.cfg.Bin, "lintparity.test")
	tdir := filepath.Join(r.cfg.Work, "wt", "lint", "internal", "paritytest")
	var out []Result
	for _, g := range groups {
		start := time.Now()
		o, eb, c, to := subRun(ctx, 6*time.Minute, tdir, []string{"VX_PARITY_DIR=" + dir, "VX_PARITY_SEED=0", "GOPROXY=off", "GOFLAGS=-mod=mod -modcacherw"}, bin, "-test.run", "^"+g.test+"$", "-test.v", "-test.timeout", "5m30s")
		x := Result{Tool: g.tool, Peer: g.peer, Secs: time.Since(start).Seconds()}
		text := string(o) + string(eb)
		var failed, passed int
		var detail []string
		for _, l := range strings.Split(text, "\n") {
			if m := subtest.FindStringSubmatch(l); m != nil && (m[1] != "" || !strings.HasPrefix(m[3], g.test+"/") && m[3] == g.test && !hasSubtests(text, g.test)) {
				if m[2] == "PASS" {
					passed++
				} else if m[2] == "FAIL" {
					failed++
					detail = append(detail, strings.TrimSpace(l))
				}
			}
		}
		x.Files, x.Equal, x.Divergent = passed+failed, passed, failed
		switch {
		case to:
			x.Status = Timeout
		case strings.Contains(text, "without a finding vxlint could compare"):
			x.Status, x.Detail = Skip, "the peer's findings are outside the comparable subset"
		case c != 0 && failed == 0:
			x.Status, x.Detail = Crash, firstLines(text, 6)
		case failed > 0:
			x.Status = Diff
			x.Diffs = append(detail, firstLines(failText(text), 8))
		case c == 0 && passed == 0:
			x.Status, x.Detail = Skip, "no subtests ran"
		default:
			x.Status = Pass
		}
		if x.Status == Diff && strings.Contains(text, "did not finish") {
			x.Status = Crash
		}
		out = append(out, x)
	}
	return out
}

func hasSubtests(text, test string) bool { return strings.Contains(text, "    --- ") }

func failText(s string) string {
	var keep []string
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, "    ") && !strings.HasPrefix(l, "    ---") && !strings.HasPrefix(l, "    === ") && len(keep) < 40 {
			keep = append(keep, strings.TrimSpace(l))
		}
	}
	return strings.Join(keep, "\n")
}

func firstLines(s string, n int) string {
	l := strings.SplitN(s, "\n", n+1)
	return strings.Join(l[:min(n, len(l))], "\n")
}

// keepSeeds copies a few small Go files of the module aside; the fuzzers mutate them after the module is gone.
func (r *runner) keepSeeds(dir string, e Entry) {
	files, _ := goFilesOf(dir)
	h := fnv.New64a()
	h.Write([]byte(e.Key()))
	rng := rand.New(rand.NewPCG(h.Sum64(), 5))
	rng.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
	dst := filepath.Join(r.cfg.Work, "seeds", sanitize(e.Key()))
	n := 0
	for _, f := range files {
		if n == 6 {
			break
		}
		info, err := os.Stat(f)
		data, err2 := os.ReadFile(f)
		if err != nil || err2 != nil || info.Size() > 40<<10 || info.Size() < 200 {
			continue
		}
		_ = os.MkdirAll(dst, 0o755)
		_ = os.WriteFile(filepath.Join(dst, fmt.Sprintf("s%d.go", n)), data, 0o644)
		n++
	}
}

var safeMutators = []string{"crlf", "bom", "long-line", "trailing-space"}

// mutateModule applies compile-safe mutations to a handful of files in place and returns how many it changed.
func mutateModule(dir string, e Entry) int {
	files, _ := goFilesOf(dir)
	h := fnv.New64a()
	h.Write([]byte(e.Key() + "lint"))
	rng := rand.New(rand.NewPCG(h.Sum64(), 9))
	rng.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
	n := 0
	for _, f := range files {
		if n == 10 {
			break
		}
		src, err := os.ReadFile(f)
		if err != nil || len(src) > 200<<10 || strings.Contains(f, "testdata") {
			continue
		}
		name := safeMutators[rng.IntN(len(safeMutators))]
		m := mutators[slices.IndexFunc(mutators, func(m mutator) bool { return m.name == name })]
		if os.WriteFile(f, m.fn(rng, src), 0o644) == nil {
			n++
		}
	}
	return n
}

// goroot checks a copy of Go's own src or test tree: parser, formatters and, for src, the loader.
func (r *runner) goroot(ctx context.Context, dir string, e Entry, sub string) []Result {
	root := runtime.GOROOT()
	if _, e2, c, _ := subRun(ctx, 10*time.Minute, r.cfg.Work, nil, "cp", "-r", filepath.Join(root, sub), dir); c != 0 {
		return []Result{{Tool: "fetch", Peer: "GOROOT", Status: Crash, Detail: "copy: " + string(e2)}}
	}
	_ = exec.Command("chmod", "-R", "u+w", dir).Run()
	var res []Result
	for _, tool := range []string{"parse"} {
		start := time.Now()
		o, eb, c, to := subRun(ctx, 40*time.Minute, dir, []string{"GOPROXY=off"}, r.self, "stage", tool, dir)
		x := Result{Tool: tool, Peer: "go/parser"}
		switch {
		case to:
			x.Status = Timeout
		case c != 0 || json.Unmarshal(o, &x) != nil:
			x.Status, x.Detail = Crash, fmt.Sprintf("exit %d: %.300s", c, eb)
		}
		x.Tool, x.Peer, x.Secs = tool, "go/parser", time.Since(start).Seconds()
		res = append(res, finish(x))
	}
	r.fmtLimit = 40 * time.Minute
	return append(res, r.fmtStage(ctx, dir, e)...)
}
