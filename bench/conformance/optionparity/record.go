package optionparity

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/bench/conformance"
)

// RecordedFile is the archive member holding golangci-lint's observation; the gate strips it before it runs vxlint.
const RecordedFile = "@recorded"

// Module is the module path of every fixture.
const Module = "example.com/m"

// Statuses of a covered point.
const (
	Live    = "live"
	Default = "default"
)

// Status is how the recorder covered a point and the scenario that shows it.
type Status struct {
	Status   string `json:"status"`
	Scenario string `json:"scenario"`
}

// Coverage maps a linter, then a point ID, to its status; a point it does not list is uncovered.
type Coverage map[string]map[string]Status

// Uncovered is a point no probe made live, with why.
type Uncovered struct {
	Linter, Point, Reason string
}

// Recorder runs golangci-lint on each linter's fixtures, once per probe, and writes the live points as scenarios.
type Recorder struct {
	Root     string
	ModCache string
	Dir      string
	Workers  int
	Log      io.Writer
	Env      []string

	mu    sync.Mutex
	cache map[string]conformance.Observation
}

type fixture struct {
	units map[string]map[string]string
}

func (f fixture) add(unit, rel, content string) {
	if f.units[unit] == nil {
		f.units[unit] = map[string]string{}
	}
	f.units[unit][unit+"/"+rel] = content
}

func (f fixture) addArchive(path string) error {
	a, err := txtar.ParseFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, file := range a.Files {
		unit, rel, ok := strings.Cut(file.Name, "/")
		if !ok {
			return fmt.Errorf("%s: %s is not in a package folder", path, file.Name)
		}
		f.add("x-"+unit, rel, string(file.Data))
	}
	return nil
}

func (f fixture) names() []string {
	names := make([]string, 0, len(f.units))
	for u := range f.units {
		names = append(names, u)
	}
	slices.Sort(names)
	return names
}

func (f fixture) size(unit string) int {
	n := 0
	for _, c := range f.units[unit] {
		n += len(c)
	}
	return n
}

// Record records every point of the linters named, replaces their scenarios under Dir/scenarios and returns their
// coverage and the points left uncovered.
func (r *Recorder) Record(ctx context.Context, inv Inventory, names []string) (Coverage, []Uncovered, error) {
	r.cache = map[string]conformance.Observation{}
	cov := Coverage{}
	var uncovered []Uncovered
	for _, name := range names {
		l, ok := inv.Find(name)
		if !ok {
			return nil, nil, fmt.Errorf("%s is not in the inventory", name)
		}
		t := Probes[name]
		if len(l.Points) == 0 {
			cov[name] = map[string]Status{}
			continue
		}
		fx, err := r.fixture(name, t)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		fx, err = r.dropBroken(ctx, l, fx)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		fmt.Fprintf(r.Log, "%s: %d fixture packages, %d points\n", name, len(fx.units), len(l.Points))
		dir := filepath.Join(r.Dir, "scenarios", name)
		if err := os.RemoveAll(dir); err != nil {
			return nil, nil, err
		}
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, nil, err
		}
		got, miss, err := r.linter(ctx, l, t, fx)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		cov[name] = got
		uncovered = append(uncovered, miss...)
		if err := r.cases(ctx, l, t); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return cov, uncovered, nil
}

func (r *Recorder) cases(ctx context.Context, l Linter, t Table) error {
	fx := fixture{units: map[string]map[string]string{}}
	if err := fx.addArchive(filepath.Join(r.Dir, "testdata", "cases", l.Name+".txtar")); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(t.Cases)) {
		c := t.Cases[name]
		units := []string{"x-" + c.Unit}
		if _, ok := fx.units[units[0]]; !ok {
			return fmt.Errorf("case %s: no package %s in testdata/cases/%s.txtar", name, c.Unit, l.Name)
		}
		o, err := r.observe(ctx, l, c.Settings, fx, units)
		if err != nil {
			return err
		}
		a := archive(l, fmt.Sprintf("%s case %s", l.Name, name), c.Settings, fx, units, o)
		if c.Native {
			a.Comment = append(a.Comment, "args: -delegate=false\n"...)
		}
		scenario := l.Name + "/case-" + name
		if err := os.WriteFile(filepath.Join(r.Dir, "scenarios", filepath.FromSlash(scenario)+".txtar"), txtar.Format(a), 0o600); err != nil {
			return err
		}
		fmt.Fprintf(r.Log, "  case %s (%s) -> %s\n", name, o.Class, scenario)
	}
	return nil
}

type outcome struct {
	point   Point
	status  string
	reason  string
	archive *txtar.Archive
}

func (r *Recorder) linter(ctx context.Context, l Linter, t Table, fx fixture) (map[string]Status, []Uncovered, error) {
	pkgs := fx.names()
	results := make([]outcome, len(l.Points))
	errs := make([]error, len(l.Points))
	sem := make(chan struct{}, max(1, r.Workers))
	var wg sync.WaitGroup
	for i, p := range l.Points {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			results[i], errs[i] = r.point(ctx, l, t, fx, pkgs, p)
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, nil, err
	}
	got := map[string]Status{}
	var miss []Uncovered
	written := map[string]string{}
	for _, o := range results {
		if o.status == "" {
			miss = append(miss, Uncovered{Linter: l.Name, Point: o.point.ID, Reason: o.reason})
			fmt.Fprintf(r.Log, "  uncovered %s: %s\n", o.point.ID, o.reason)
			continue
		}
		key := fingerprint(o.archive)
		name, dup := written[key]
		if !dup {
			name = l.Name + "/" + Slug(o.point.ID)
			if err := os.WriteFile(filepath.Join(r.Dir, "scenarios", filepath.FromSlash(name)+".txtar"), txtar.Format(o.archive), 0o600); err != nil {
				return nil, nil, err
			}
			written[key] = name
		}
		got[o.point.ID] = Status{Status: o.status, Scenario: name}
		fmt.Fprintf(r.Log, "  %s %s -> %s\n", o.status, o.point.ID, name)
	}
	return got, miss, nil
}

// Slug is the file name of a point's scenario: "[]" becomes "_", "*" becomes "~".
func Slug(id string) string {
	return strings.NewReplacer("[]", "_", "*", "~", "/", "%").Replace(id)
}

func fingerprint(a *txtar.Archive) string {
	h := sha256.New()
	for _, f := range a.Files {
		if f.Name == RecordedFile {
			continue
		}
		fmt.Fprintf(h, "%s\n%d\n", f.Name, len(f.Data))
		h.Write(f.Data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func isDefault(p Point) bool {
	if p.Value == nil {
		return false
	}
	if *p.Value == "" {
		return true
	}
	v, _ := json.Marshal(*p.Value)
	return bytes.Equal(v, p.Default)
}

func (r *Recorder) point(ctx context.Context, l Linter, t Table, fx fixture, pkgs []string, p Point) (outcome, error) {
	probes := t.Probes(p, pkgs)
	all := fx.names()
	ambiguous := false
	for _, pr := range probes {
		base, err := r.loose(ctx, l, pr.Base, fx, all)
		if err != nil {
			return outcome{}, err
		}
		variant, err := r.loose(ctx, l, pr.Variant, fx, all)
		if err != nil {
			return outcome{}, err
		}
		if same(base, variant) {
			continue
		}
		for _, units := range r.candidates(fx, base, variant) {
			b, v, amb, err := r.pair(ctx, l, pr, fx, units)
			if err != nil {
				return outcome{}, err
			}
			ambiguous = ambiguous || amb
			if !amb && !same(b, v) {
				return outcome{point: p, status: Live, archive: archive(l, pointSummary(l, p, Live), pr.Variant, fx, units, v)}, nil
			}
		}
	}
	if isDefault(p) && len(probes) > 0 {
		base, err := r.loose(ctx, l, nil, fx, all)
		if err != nil {
			return outcome{}, err
		}
		for _, units := range withFindings(fx, base) {
			_, v, amb, err := r.pair(ctx, l, Probe{Variant: probes[0].Variant}, fx, units)
			if err != nil {
				return outcome{}, err
			}
			if !amb {
				return outcome{point: p, status: Default, archive: archive(l, pointSummary(l, p, Default), probes[0].Variant, fx, units, v)}, nil
			}
		}
	}
	if ambiguous {
		return outcome{point: p, reason: "golangci-lint's output is not deterministic on every fixture that shows it: two issues on one line, of which uniq-by-line keeps either"}, nil
	}
	if len(probes) == 0 {
		return outcome{point: p, reason: "no probe value: add one to Probes"}, nil
	}
	return outcome{point: p, reason: "no fixture changes golangci-lint's output"}, nil
}

func same(a, b conformance.Observation) bool {
	return a.Class == b.Class && slices.Equal(a.Lines, b.Lines)
}

var issueHead = regexp.MustCompile(`^([^\s:]+\.go):\d+(:\d+)?: `)

func byUnit(o conformance.Observation) map[string][]string {
	out := map[string][]string{}
	unit := ""
	for _, l := range o.Lines {
		if m := issueHead.FindStringSubmatch(l); m != nil {
			unit, _, _ = strings.Cut(m[1], "/")
		} else if summaryLine.MatchString(l) {
			unit = ""
			continue
		}
		if unit != "" {
			out[unit] = append(out[unit], l)
		}
	}
	return out
}

var summaryLine = regexp.MustCompile(`^(\d+ issues?:|\* \S+: \d+)$`)

func (r *Recorder) candidates(fx fixture, base, variant conformance.Observation) [][]string {
	bu, vu := byUnit(base), byUnit(variant)
	var diff []string
	for _, u := range fx.names() {
		if !slices.Equal(bu[u], vu[u]) {
			diff = append(diff, u)
		}
	}
	slices.SortStableFunc(diff, func(a, b string) int { return fx.size(a) - fx.size(b) })
	var out [][]string
	for i, u := range diff {
		if i == 12 {
			break
		}
		out = append(out, []string{u})
	}
	if len(diff) > 1 {
		out = append(out, diff)
	}
	return append(out, fx.names())
}

func withFindings(fx fixture, base conformance.Observation) [][]string {
	bu := byUnit(base)
	var units []string
	for _, u := range fx.names() {
		if len(bu[u]) > 0 {
			units = append(units, u)
		}
	}
	slices.SortStableFunc(units, func(a, b string) int { return fx.size(a) - fx.size(b) })
	var out [][]string
	for _, u := range units {
		out = append(out, []string{u})
	}
	return out
}

func (r *Recorder) pair(ctx context.Context, l Linter, pr Probe, fx fixture, units []string) (base, variant conformance.Observation, ambiguous bool, err error) {
	for _, settings := range []map[string]any{pr.Base, pr.Variant} {
		o, err := r.loose(ctx, l, settings, fx, units)
		if err != nil {
			return base, variant, false, err
		}
		if twoOnALine(o) {
			return base, variant, true, nil
		}
	}
	if base, err = r.observe(ctx, l, pr.Base, fx, units); err != nil {
		return base, variant, false, err
	}
	variant, err = r.observe(ctx, l, pr.Variant, fx, units)
	return base, variant, false, err
}

func (r *Recorder) loose(ctx context.Context, l Linter, settings map[string]any, fx fixture, units []string) (conformance.Observation, error) {
	fs := files(l, settings, fx, units)
	fs[1].Data = append(fs[1].Data, []byte("  uniq-by-line: false\n")...)
	return r.run(ctx, fs)
}

func twoOnALine(o conformance.Observation) bool {
	seen := map[string]bool{}
	for _, line := range o.Lines {
		if m := lineHead.FindStringSubmatch(line); m != nil {
			if seen[m[1]] {
				return true
			}
			seen[m[1]] = true
		}
	}
	return false
}

var lineHead = regexp.MustCompile(`^([^\s:]+\.go:\d+)(:\d+)?: `)

func pointSummary(l Linter, p Point, status string) string {
	return fmt.Sprintf("%s %s is %s", l.Name, p.ID, status)
}

func archive(l Linter, summary string, settings map[string]any, fx fixture, units []string, o conformance.Observation) *txtar.Archive {
	category := map[string]string{conformance.Clean: conformance.Success, conformance.Findings: conformance.Finding}[o.Class]
	if category == "" {
		category = conformance.Edge
	}
	header := fmt.Sprintf("tool: vxlint\npeers: golangci-lint\ncategory: %s\ntags: read-through option-parity %s\nsummary: %s\n", category, l.Name, summary)
	a := &txtar.Archive{Comment: []byte(header)}
	a.Files = append(a.Files, files(l, settings, fx, units)...)
	var rec strings.Builder
	fmt.Fprintf(&rec, "class: %s\n", o.Class)
	for _, line := range o.Lines {
		rec.WriteString(line + "\n")
	}
	a.Files = append(a.Files, txtar.File{Name: RecordedFile, Data: []byte(rec.String())})
	return a
}

func files(l Linter, settings map[string]any, fx fixture, units []string) []txtar.File {
	out := []txtar.File{
		{Name: "go.mod", Data: []byte("module " + Module + "\n\ngo 1.24\n")},
		{Name: ".golangci.yml", Data: []byte(Config(l, settings))},
	}
	for _, u := range units {
		paths := make([]string, 0, len(fx.units[u]))
		for p := range fx.units[u] {
			paths = append(paths, p)
		}
		slices.Sort(paths)
		for _, p := range paths {
			out = append(out, txtar.File{Name: p, Data: []byte(fx.units[u][p])})
		}
	}
	return out
}

func (r *Recorder) observe(ctx context.Context, l Linter, settings map[string]any, fx fixture, units []string) (conformance.Observation, error) {
	return r.run(ctx, files(l, settings, fx, units))
}

func (r *Recorder) run(ctx context.Context, fs []txtar.File) (conformance.Observation, error) {
	key := fingerprint(&txtar.Archive{Files: fs})
	r.mu.Lock()
	o, ok := r.cache[key]
	r.mu.Unlock()
	if ok {
		return o, nil
	}
	o, err := Golangci(ctx, r.Env, fs)
	if err != nil {
		return o, err
	}
	r.mu.Lock()
	r.cache[key] = o
	r.mu.Unlock()
	return o, nil
}

// Golangci runs golangci-lint as the read-through scenarios of bench/conformance do, on files written to a fresh
// folder, with a fresh cache.
func Golangci(ctx context.Context, base []string, fs []txtar.File) (conformance.Observation, error) {
	dir, err := os.MkdirTemp("", "vxc-optionparity-")
	if err != nil {
		return conformance.Observation{}, err
	}
	defer os.RemoveAll(dir)
	work := filepath.Join(dir, "m")
	if err := Materialise(work, fs); err != nil {
		return conformance.Observation{}, err
	}
	env := append(conformance.Env(base, &conformance.Scenario{}), "GOLANGCI_LINT_CACHE="+filepath.Join(dir, "cache"))
	cmd := exec.CommandContext(ctx, "golangci-lint", "run", "--allow-parallel-runners", "-c", ".golangci.yml", "--max-issues-per-linter=0", "--max-same-issues=0", "--output.text.path=stdout", "./...")
	cmd.Dir, cmd.Env = work, env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	exit := 0
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		exit = ee.ExitCode()
	case err != nil:
		return conformance.Observation{}, err
	}
	o := conformance.Observation{Reason: strings.TrimSpace(stderr.String())}
	for l := range strings.SplitSeq(stdout.String(), "\n") {
		if l = strings.TrimRight(l, "\r"); l != "" {
			o.Lines = append(o.Lines, l)
		}
	}
	switch {
	case exit == 0 && !strings.Contains(o.Reason, "level=error"):
		o.Class = conformance.Clean
	case exit == 1 && !strings.Contains(o.Reason, "level=error"):
		o.Class = conformance.Findings
	default:
		o.Class = conformance.Errored
	}
	return o, nil
}

// Materialise writes the archive files under dir, leaving out the recording.
func Materialise(dir string, fs []txtar.File) error {
	for _, f := range fs {
		if f.Name == RecordedFile {
			continue
		}
		path := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(path, f.Data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func (r *Recorder) dropBroken(ctx context.Context, l Linter, fx fixture) (fixture, error) {
	for {
		o, err := r.observe(ctx, l, nil, fx, fx.names())
		if err != nil {
			return fx, err
		}
		if o.Class == conformance.Errored {
			return fx, fmt.Errorf("golangci-lint failed on the fixtures: %s", o.Reason)
		}
		if !slices.ContainsFunc(o.Lines, func(line string) bool { return strings.HasSuffix(line, "(typecheck)") }) {
			return fx, nil
		}
		for _, line := range o.Lines {
			if m := issueHead.FindStringSubmatch(line); m != nil {
				unit, _, _ := strings.Cut(m[1], "/")
				if _, ok := fx.units[unit]; ok {
					fmt.Fprintf(r.Log, "%s: fixture package %s does not type-check offline, left out\n", l.Name, unit)
					delete(fx.units, unit)
				}
			}
		}
	}
}

func (r *Recorder) fixture(name string, t Table) (fixture, error) {
	fx := fixture{units: map[string]map[string]string{}}
	add := fx.add
	if t.Upstream != "" {
		dir := filepath.Join(r.ModCache, filepath.FromSlash(SchemaModule), "pkg", "golinters", t.Upstream, "testdata")
		ents, err := os.ReadDir(dir)
		if err != nil && !os.IsNotExist(err) {
			return fx, err
		}
		for _, e := range ents {
			n := e.Name()
			if e.IsDir() || filepath.Ext(n) != ".go" || strings.Contains(n, "_cgo") || !strings.Contains(n, t.Match) {
				continue
			}
			b, err := os.ReadFile(filepath.Clean(filepath.Join(dir, n)))
			if err != nil {
				return fx, err
			}
			add("up-"+strings.TrimSuffix(n, ".go"), n, string(b))
		}
	}
	for _, rel := range t.Repo {
		root, err := os.OpenRoot(filepath.Join(r.Root, filepath.FromSlash(rel)))
		if err != nil {
			return fx, err
		}
		err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".go" {
				return err
			}
			b, err := root.ReadFile(path)
			if err != nil {
				return err
			}
			add("repo-"+strings.ReplaceAll(filepath.ToSlash(filepath.Dir(path)), "/", "-"), filepath.Base(path), string(b))
			return nil
		})
		if err := errors.Join(err, root.Close()); err != nil {
			return fx, err
		}
	}
	return fx, fx.addArchive(filepath.Join(r.Dir, "testdata", "extra", name+".txtar"))
}
