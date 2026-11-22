// Package app wires the vxtest command line: the change set from git, the package graph from kit/load,
// the selection, and go test on the selected packages.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/gitdiff"
	"github.com/versatile-sh/vxc/test/selection"
)

type globs []string

func (g *globs) String() string { return strings.Join(*g, ",") }

func (g *globs) Set(v string) error {
	*g = append(*g, v)
	return nil
}

type options struct {
	base, since, format, outside, cache string
	all, dry, explain                   bool
	ignore                              globs
	patterns, goFlags                   []string
}

// Plan is what a dry run prints with -format json: the revision compared with, the fallback warning and the selection.
type Plan struct {
	Base    string           `json:"base,omitempty"`
	Rev     string           `json:"rev,omitempty"`
	Warning string           `json:"warning,omitempty"`
	Result  selection.Result `json:"result"`

	universe []*load.Package
}

// Test runs vxtest in dir with args and returns the exit code: go test's, or 2 for a usage or setup error.
func Test(ctx context.Context, dir string, args []string, stdout, stderr io.Writer) int {
	o, err := parse(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "vxtest:", err)
		return 2
	}
	if o.all {
		if o.cache != "" {
			if _, universe, err := loadPackages(ctx, dir, o); err == nil {
				return cachedTest(ctx, dir, o, universe, universe, stdout, stderr)
			}
		}
		return goTest(ctx, dir, o.goFlags, o.patterns, stdout, stderr)
	}
	plan, err := choose(ctx, dir, o)
	if err != nil {
		fmt.Fprintln(stderr, "vxtest:", err)
		return 2
	}
	if plan.Warning != "" {
		fmt.Fprintln(stderr, "vxtest: warning:", plan.Warning)
	}
	summary(stderr, plan, o.explain)
	if o.dry {
		return dryRun(stdout, plan, o)
	}
	switch {
	case plan.Result.All && o.cache != "" && plan.universe != nil:
		return cachedTest(ctx, dir, o, plan.universe, plan.universe, stdout, stderr)
	case plan.Result.All:
		return goTest(ctx, dir, o.goFlags, o.patterns, stdout, stderr)
	case len(plan.Result.Selected) == 0:
		return 0
	}
	if o.cache != "" {
		var chosen []*load.Package
		for _, s := range plan.Result.Selected {
			if i := slices.IndexFunc(plan.universe, func(p *load.Package) bool { return p.ImportPath == s.Package }); i >= 0 {
				chosen = append(chosen, plan.universe[i])
			}
		}
		return cachedTest(ctx, dir, o, chosen, plan.universe, stdout, stderr)
	}
	pkgs := make([]string, len(plan.Result.Selected))
	for i, s := range plan.Result.Selected {
		pkgs[i] = s.Package
	}
	return goTest(ctx, dir, o.goFlags, pkgs, stdout, stderr)
}

func parse(args []string, stderr io.Writer) (options, error) {
	var o options
	own := args
	if i := slices.Index(args, "--"); i >= 0 {
		own, o.goFlags = args[:i], args[i+1:]
	}
	fs := flag.NewFlagSet("vxtest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&o.base, "base", "origin/main", "compare with the merge base of this ref and HEAD")
	fs.StringVar(&o.since, "since", "", "compare with this revision directly instead of a merge base")
	fs.BoolVar(&o.all, "all", false, "run every package, no selection")
	fs.BoolVar(&o.dry, "dry-run", false, "print the selection and do not run go test")
	fs.StringVar(&o.format, "format", "text", "dry-run output: text or json")
	fs.BoolVar(&o.explain, "explain", false, "print why each package was selected")
	fs.StringVar(&o.outside, "outside", "none", "a changed file outside every package and read by no test selects: none, or all to be conservative")
	fs.StringVar(&o.cache, "cache", os.Getenv("VXTEST_CACHE"), "directory of the content-addressed result cache, shareable across machines (default $VXTEST_CACHE; empty: go test's own cache)")
	fs.Var(&o.ignore, "ignore", "glob of changed files that select nothing, relative to the repository root; repeatable, dir/** for a tree")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: vxtest [flags] [packages] [-- go test flags]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(own); err != nil {
		return o, err
	}
	o.patterns = fs.Args()
	if len(o.patterns) == 0 {
		o.patterns = []string{"./..."}
	}
	switch {
	case o.format != "text" && o.format != "json":
		return o, fmt.Errorf("unknown format %q: text or json", o.format)
	case o.outside != "all" && o.outside != "none":
		return o, fmt.Errorf("unknown -outside %q: all or none", o.outside)
	}
	return o, nil
}

func choose(ctx context.Context, dir string, o options) (Plan, error) {
	merge := o.since == ""
	plan := Plan{Base: o.base}
	if !merge {
		plan.Base = o.since
	}
	diff, err := gitdiff.Since(ctx, dir, plan.Base, merge)
	if err != nil {
		return fallback(plan, err)
	}
	plan.Rev = diff.Rev
	res, universe, err := loadPackages(ctx, dir, o)
	if errors.Is(err, errGoEnv) {
		return Plan{}, err
	}
	if err != nil {
		return fallback(plan, err)
	}
	plan.universe = universe
	in := selection.Input{Root: real(diff.Root), Packages: res.Packages, Universe: universe, Changes: diff.Changes, Ignore: o.ignore, OutsideAll: o.outside == "all", Bumps: bumps(ctx, diff)}
	in.TestInputs = testInputs(in.Universe)
	moved := map[string][]string{}
	for k, v := range in.Bumps {
		moved[filepath.Join(in.Root, strings.TrimPrefix(k, diff.Root))] = v
	}
	in.Bumps = moved
	for i, c := range in.Changes {
		in.Changes[i].Path = filepath.Join(in.Root, strings.TrimPrefix(c.Path, diff.Root))
	}
	plan.Result = selection.Select(in)
	return plan, nil
}

var errGoEnv = errors.New("go env")

func loadPackages(ctx context.Context, dir string, o options) (*load.Result, []*load.Package, error) {
	cfg, err := goEnv(ctx, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errGoEnv, err)
	}
	cfg.Tests = true
	if tags, ok := tagsFlag(o.goFlags); ok {
		cfg.Tags = tags
	}
	if slices.ContainsFunc(o.goFlags, func(f string) bool { return f == "-race" || f == "--race" || f == "-race=true" }) {
		cfg.Tags = append(cfg.Tags, "race")
	}
	res, err := load.Load(cfg, o.patterns...)
	if err != nil {
		return nil, nil, fmt.Errorf("load: %w", err)
	}
	var universe []*load.Package
	for _, p := range res.Roots {
		if p.ForTest == "" && !strings.HasSuffix(p.ImportPath, ".test") {
			universe = append(universe, p)
		}
	}
	return res, universe, nil
}

func fallback(plan Plan, cause error) (Plan, error) {
	plan.Warning = cause.Error() + "; running every package"
	plan.Result = selection.Result{All: true, Why: []selection.Trigger{{Class: "fallback", File: plan.Warning}}, Selected: []selection.Selected{}, Files: []selection.Trigger{}}
	return plan, nil
}

func real(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

func goEnv(ctx context.Context, dir string) (load.Config, error) {
	cmd := exec.CommandContext(ctx, "go", "env", "-json")
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		return load.Config{}, fmt.Errorf("go env: %w", err)
	}
	env := map[string]string{}
	if err := json.Unmarshal(raw, &env); err != nil {
		return load.Config{}, fmt.Errorf("go env: %w", err)
	}
	return load.FromGoEnv(env, real(dir)), nil
}

func tagsFlag(flags []string) ([]string, bool) {
	var tags []string
	found := false
	for i, f := range flags {
		if f == "-args" || f == "--args" {
			break
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if name != "tags" || !strings.HasPrefix(f, "-") {
			continue
		}
		if !hasVal && i+1 < len(flags) {
			val = flags[i+1]
		}
		tags = strings.FieldsFunc(val, func(r rune) bool { return r == ',' || r == ' ' })
		found = true
	}
	return tags, found
}

func summary(w io.Writer, plan Plan, explain bool) {
	r := plan.Result
	against := plan.Base
	if plan.Rev != "" {
		against += " (" + short(plan.Rev) + ")"
	}
	if r.All {
		why := make([]string, 0, len(r.Why))
		for _, t := range r.Why {
			why = append(why, string(t.Class)+" "+t.File)
		}
		fmt.Fprintf(w, "vxtest: every package against %s, %d changed files: %s\n", against, len(r.Files), strings.Join(firstN(why, 5), ", "))
		return
	}
	counts := map[selection.Class]int{}
	for _, s := range r.Selected {
		counts[s.Trigger.Class]++
	}
	classes := make([]string, 0, len(counts))
	for c, n := range counts {
		classes = append(classes, fmt.Sprintf("%s %d", c, n))
	}
	slices.Sort(classes)
	fmt.Fprintf(w, "vxtest: %d of %d packages selected against %s, %d changed files", len(r.Selected), r.Total, against, len(r.Files))
	if len(classes) > 0 {
		fmt.Fprintf(w, "; by trigger: %s", strings.Join(classes, ", "))
	}
	fmt.Fprintln(w)
	if explain {
		for _, s := range r.Selected {
			fmt.Fprintf(w, "  %s  %s %s", s.Package, s.Trigger.Class, s.Trigger.File)
			if s.Trigger.Package != "" && s.Trigger.Package != s.Package {
				fmt.Fprintf(w, " via %s", s.Trigger.Package)
			}
			fmt.Fprintln(w)
		}
	}
}

func firstN(s []string, n int) []string {
	if len(s) <= n {
		return s
	}
	return append(s[:n:n], fmt.Sprintf("and %d more", len(s)-n))
}

func short(rev string) string {
	if len(rev) > 12 {
		return rev[:12]
	}
	return rev
}

func dryRun(w io.Writer, plan Plan, o options) int {
	if o.format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", " ")
		if err := enc.Encode(plan); err != nil {
			return 2
		}
		return 0
	}
	if plan.Result.All {
		for _, p := range o.patterns {
			fmt.Fprintln(w, p)
		}
		return 0
	}
	for _, s := range plan.Result.Selected {
		fmt.Fprintln(w, s.Package)
	}
	return 0
}

func goTest(ctx context.Context, dir string, flags, pkgs []string, stdout, stderr io.Writer) int {
	before, after := flags, []string(nil)
	if i := slices.IndexFunc(flags, func(f string) bool { return f == "-args" || f == "--args" }); i >= 0 {
		before, after = flags[:i], flags[i:]
	}
	args := append(append(append([]string{"test"}, before...), pkgs...), after...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = dir, os.Stdin, stdout, stderr
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit):
		return exit.ExitCode()
	default:
		fmt.Fprintln(stderr, "vxtest:", err)
		return 2
	}
}
