// Package configdiff runs golangci-lint and vxlint with the same config over the same corpus and records where they disagree.
package configdiff

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const capPerSide = 50

var (
	v2Version = regexp.MustCompile(`(?m)^version\s*[:=]\s*["']?2["']?\s*(#.*)?$`)
	pluginKey = regexp.MustCompile(`(?m)^\s*(custom|plugins)\s*:`)
)

type options struct {
	configs, corpora, vxlint, golangci, out string
	corpusNames                             []string
	jobs, limit                             int
	timeout                                 time.Duration
	summary                                 bool
}

type cell struct {
	Config            string         `json:"config"`
	Corpus            string         `json:"corpus"`
	Status            string         `json:"status"`
	Reason            string         `json:"reason,omitempty"`
	GolangciExit      int            `json:"golangci_exit"`
	VxlintExit        int            `json:"vxlint_exit"`
	GolangciCount     int            `json:"golangci_count"`
	VxlintCount       int            `json:"vxlint_count"`
	OnlyGolangci      []Issue        `json:"only_golangci,omitempty"`
	OnlyVxlint        []Issue        `json:"only_vxlint,omitempty"`
	OnlyGolangciTotal int            `json:"only_golangci_total"`
	OnlyVxlintTotal   int            `json:"only_vxlint_total"`
	GolangciByLinter  map[string]int `json:"only_golangci_by_linter,omitempty"`
	VxlintByLinter    map[string]int `json:"only_vxlint_by_linter,omitempty"`
	GolangciMs        int64          `json:"golangci_ms"`
	VxlintMs          int64          `json:"vxlint_ms"`
	WallMs            int64          `json:"wall_ms"`
	Error             string         `json:"error,omitempty"`
}

type job struct {
	name, cfgPath, corpus, root string
	plugins                     bool
}

// Main runs the differential over the configs and corpora, or prints the summary of an existing -out file.
func Main(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	o, err := parseOptions(args, stderr)
	if err != nil {
		return err
	}
	if o.summary {
		return summarize(o.out, stdout)
	}
	return run(ctx, o, stderr)
}

func parseOptions(args []string, stderr io.Writer) (options, error) {
	home, _ := os.UserHomeDir()
	var o options
	var corpus string
	fs := flag.NewFlagSet("configdiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&o.configs, "configs", "", "directory of the golangci config files to compare")
	fs.StringVar(&o.corpora, "corpora", filepath.Join(home, ".cache", "gvl-bench", "corpus"), "directory holding one checkout per corpus")
	fs.StringVar(&corpus, "corpus", "cobra,etcd,prometheus,hugo,kubernetes", "comma-separated corpus names")
	fs.StringVar(&o.vxlint, "vxlint", "vxlint", "vxlint binary")
	fs.StringVar(&o.golangci, "golangci", "golangci-lint", "golangci-lint binary")
	fs.StringVar(&o.out, "out", "", "JSON lines output file (one line per cell)")
	fs.IntVar(&o.jobs, "jobs", 1, "cells run in parallel")
	fs.IntVar(&o.limit, "limit", 0, "configs to process, 0 for all")
	fs.DurationVar(&o.timeout, "timeout", 20*time.Minute, "cap for one cell, both tools")
	fs.BoolVar(&o.summary, "summary", false, "print per-config and per-linter difference counts from -out and exit")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	o.corpusNames = strings.Split(corpus, ",")
	if o.out == "" {
		return o, errors.New("configdiff: -out is required")
	}
	if !o.summary && o.configs == "" {
		return o, errors.New("configdiff: -configs is required")
	}
	if o.jobs < 1 {
		o.jobs = 1
	}
	return o, nil
}

func run(ctx context.Context, o options, stderr io.Writer) error {
	jobs, skippedV1, err := plan(o)
	if err != nil {
		return err
	}
	scratch, err := os.MkdirTemp("", "configdiff-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	out, err := os.Create(o.out)
	if err != nil {
		return err
	}
	defer out.Close()
	fmt.Fprintf(stderr, "configdiff: %d cells, %d version 1 configs skipped\n", len(jobs), skippedV1)

	work := make(chan job)
	var mu sync.Mutex
	enc := json.NewEncoder(out)
	var wg sync.WaitGroup
	for range o.jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range work {
				c := runCell(ctx, o, scratch, j)
				mu.Lock()
				_ = enc.Encode(c)
				mu.Unlock()
				fmt.Fprintf(stderr, "configdiff: %s x %s %s\n", c.Config, c.Corpus, c.Status)
			}
		}()
	}
	for _, j := range jobs {
		work <- j
	}
	close(work)
	wg.Wait()
	return out.Sync()
}

func plan(o options) (jobs []job, skippedV1 int, err error) {
	entries, err := os.ReadDir(o.configs)
	if err != nil {
		return nil, 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(o.configs, e.Name()))
		if err != nil {
			return nil, 0, err
		}
		if !v2Version.Match(data) {
			skippedV1++
			continue
		}
		if o.limit > 0 && n >= o.limit {
			break
		}
		n++
		plugins := pluginKey.Match(data)
		cfgPath := filepath.Join(o.configs, e.Name())
		for _, c := range o.corpusNames {
			root := filepath.Join(o.corpora, c)
			if resolved, err := filepath.EvalSymlinks(root); err == nil {
				root = resolved
			}
			jobs = append(jobs, job{name: e.Name(), cfgPath: cfgPath, corpus: c, root: root, plugins: plugins})
		}
	}
	return jobs, skippedV1, nil
}

func runCell(ctx context.Context, o options, scratch string, j job) cell {
	c := cell{Config: j.name, Corpus: j.corpus, Status: "skipped"}
	if j.plugins {
		c.Reason = "needs plugins"
		return c
	}
	if _, err := os.Stat(j.root); err != nil {
		c.Status, c.Error = "error", "corpus missing: "+j.corpus
		return c
	}
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	cellDir, err := os.MkdirTemp(scratch, "cell-")
	if err != nil {
		c.Status, c.Error = "error", err.Error()
		return c
	}
	defer os.RemoveAll(cellDir)
	vxCfg := filepath.Join(cellDir, "cfg", ".golangci.yml")
	if err := os.MkdirAll(filepath.Dir(vxCfg), 0o700); err != nil {
		c.Status, c.Error = "error", err.Error()
		return c
	}
	if err := copyFile(j.cfgPath, vxCfg); err != nil {
		c.Status, c.Error = "error", err.Error()
		return c
	}
	lintCache := filepath.Join(cellDir, "golangci-cache")
	vxCache := filepath.Join(cellDir, "vxlint-cache")

	start := time.Now()
	gl := exec.CommandContext(ctx, o.golangci, "run", "-c", j.cfgPath, "--allow-parallel-runners", "--path-mode", "abs", "--output.json.path", "stdout", "--output.text.path", "stderr", "./...")
	gl.Dir = j.root
	gl.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+lintCache)
	glOut, glErr, glExit, glMs := execTool(gl)
	c.GolangciExit, c.GolangciMs = glExit, glMs

	vx := exec.CommandContext(ctx, o.vxlint, "-config", vxCfg, "-delegate=false", "-format", "json", "-cache-dir", vxCache, "./...")
	vx.Dir = j.root
	vxOut, vxErr, vxExit, vxMs := execTool(vx)
	c.VxlintExit, c.VxlintMs = vxExit, vxMs
	c.WallMs = time.Since(start).Milliseconds()

	if glExit > 1 || vxExit > 1 {
		c.Status, c.Error = "error", fmt.Sprintf("golangci: %s | vxlint: %s", tail(glErr), tail(vxErr))
		return c
	}
	golangci, err := parseGolangci(j.root, glOut)
	if err != nil {
		c.Status, c.Error = "error", "golangci output: "+err.Error()
		return c
	}
	vxlint, err := parseVxlint(j.root, vxOut)
	if err != nil {
		c.Status, c.Error = "error", "vxlint output: "+err.Error()
		return c
	}
	c.Status = "ok"
	c.GolangciCount, c.VxlintCount = len(golangci), len(vxlint)
	onlyG, onlyV := Diff(golangci, vxlint)
	c.OnlyGolangciTotal, c.OnlyVxlintTotal = len(onlyG), len(onlyV)
	c.GolangciByLinter, c.VxlintByLinter = byLinter(onlyG), byLinter(onlyV)
	c.OnlyGolangci, c.OnlyVxlint = capList(onlyG), capList(onlyV)
	return c
}

func execTool(cmd *exec.Cmd) (stdout []byte, stderr string, exit int, ms int64) {
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	start := time.Now()
	err := cmd.Run()
	ms = time.Since(start).Milliseconds()
	var ee *exec.ExitError
	switch {
	case err == nil:
		exit = 0
	case errors.As(err, &ee):
		exit = ee.ExitCode()
	default:
		exit = -1
		stderr = err.Error()
	}
	return out.Bytes(), stderr + errb.String(), exit, ms
}

func parseGolangci(root string, data []byte) ([]Issue, error) {
	var r struct {
		Issues []struct {
			FromLinter string
			Text       string
			Pos        struct {
				Filename string
				Line     int
			}
		}
	}
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&r); err != nil {
		return nil, err
	}
	issues := make([]Issue, 0, len(r.Issues))
	for _, i := range r.Issues {
		issues = append(issues, Normalize(root, i.Pos.Filename, i.Pos.Line, i.Text, i.FromLinter))
	}
	return issues, nil
}

func parseVxlint(root string, data []byte) ([]Issue, error) {
	var r []struct {
		File    string `json:"file"`
		Line    int    `json:"line"`
		Rule    string `json:"rule"`
		Message string `json:"message"`
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	issues := make([]Issue, 0, len(r))
	for _, i := range r {
		issues = append(issues, Normalize(root, i.File, i.Line, i.Message, i.Rule))
	}
	return issues, nil
}

func byLinter(issues []Issue) map[string]int {
	if len(issues) == 0 {
		return nil
	}
	m := map[string]int{}
	for _, i := range issues {
		m[i.Linter]++
	}
	return m
}

func capList(issues []Issue) []Issue {
	if len(issues) > capPerSide {
		return issues[:capPerSide]
	}
	return issues
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o600)
}

func tail(s string) string {
	const max = 600
	s = strings.TrimSpace(s)
	if len(s) > max {
		return "..." + s[len(s)-max:]
	}
	return s
}

func summarize(path string, stdout io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	type agg struct{ ok, skipped, errs, g, v int }
	perConfig := map[string]*agg{}
	perLinter := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<26)
	for sc.Scan() {
		var c cell
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return err
		}
		a := perConfig[c.Config]
		if a == nil {
			a = &agg{}
			perConfig[c.Config] = a
		}
		switch c.Status {
		case "ok":
			a.ok++
		case "skipped":
			a.skipped++
		default:
			a.errs++
		}
		a.g += c.OnlyGolangciTotal
		a.v += c.OnlyVxlintTotal
		for l, n := range c.GolangciByLinter {
			perLinter["golangci "+l] += n
		}
		for l, n := range c.VxlintByLinter {
			perLinter["vxlint "+l] += n
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	names := make([]string, 0, len(perConfig))
	for n := range perConfig {
		names = append(names, n)
	}
	sort.Strings(names)
	fmt.Fprintln(stdout, "config\tok\tskipped\terror\tonly_golangci\tonly_vxlint")
	for _, n := range names {
		a := perConfig[n]
		fmt.Fprintf(stdout, "%s\t%d\t%d\t%d\t%d\t%d\n", n, a.ok, a.skipped, a.errs, a.g, a.v)
	}
	keys := make([]string, 0, len(perLinter))
	for k := range perLinter {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(x, y string) int {
		if perLinter[x] != perLinter[y] {
			return perLinter[y] - perLinter[x]
		}
		return strings.Compare(x, y)
	})
	fmt.Fprintln(stdout, "\nside linter\tcount")
	for _, k := range keys {
		fmt.Fprintf(stdout, "%s\t%d\n", k, perLinter[k])
	}
	return nil
}
