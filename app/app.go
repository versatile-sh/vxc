// Package app wires the gvlint and gvbench command lines to the engine, the probes and the benchmark runner.
package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"

	"github.com/versatile-sh/go-versatile/core/adrref"
	"github.com/versatile-sh/go-versatile/core/clockseam"
	"github.com/versatile-sh/go-versatile/core/denyimport"
	"github.com/versatile-sh/go-versatile/core/doccomment"
	"github.com/versatile-sh/go-versatile/core/envroot"
	"github.com/versatile-sh/go-versatile/core/forbidcall"
	"github.com/versatile-sh/go-versatile/core/layout"
	"github.com/versatile-sh/go-versatile/core/noinit"
	"github.com/versatile-sh/go-versatile/port"
	"github.com/versatile-sh/go-versatile/service"
	"github.com/versatile-sh/go-versatile/source"
)

// ErrFindings is returned when a lint run reports at least one finding, so main exits with status 1.
var ErrFindings = errors.New("findings reported")

var schedules = map[string]service.Schedule{
	"pool":    service.Pool,
	"batch":   service.PackageBatch,
	"shards":  service.StaticShards,
	"perfile": service.GoroutinePerFile,
}

// Rules returns every syntax rule gvlint runs, in a fixed order.
func Rules() []port.SyntaxRule {
	return []port.SyntaxRule{doccomment.Rule{}, adrref.Rule{}, clockseam.Rule{}, envroot.Rule{}, layout.Rule{}, noinit.Rule{}, forbidcall.Rule{}, denyimport.Rule{}}
}

// Lint runs gvlint with the given arguments; out receives findings, errOut receives diagnostics.
func Lint(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("gvlint", flag.ContinueOnError)
	fs.SetOutput(errOut)
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "parallel workers")
	schedule := fs.String("schedule", "pool", "pool, batch, shards or perfile")
	count := fs.Bool("count", false, "print only the totals")
	tags := fs.String("tags", "", "comma-separated build tags; replaces the -tags of GOFLAGS")
	names := fs.String("rules", "", "comma-separated rule names to run (default all)")
	fs.Usage = func() {
		fmt.Fprintln(errOut, "usage: gvlint [flags] [dir]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("expected at most one directory, got %d arguments", fs.NArg())
	}
	sched, ok := schedules[*schedule]
	if !ok {
		return fmt.Errorf("unknown schedule %q", *schedule)
	}
	rules, err := selectRules(*names)
	if err != nil {
		return err
	}
	root := dirArg(fs)
	modRoot, mod, err := source.Locate(root)
	if err != nil {
		return err
	}
	files, err := source.Files(root)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no Go files found under %s", root)
	}
	load := source.NewBuild(splitList(*tags)).Load
	res := service.Lint(files, service.Options{Rules: rules, Load: load, Workers: *workers, Schedule: sched, Module: service.Module{Root: modRoot, Path: mod}})
	for _, e := range res.Errors {
		fmt.Fprintln(errOut, e)
	}
	if !*count {
		for _, f := range res.Findings {
			fmt.Fprintln(out, f)
		}
	}
	fmt.Fprintf(errOut, "files=%d excluded=%d bytes=%d findings=%d errors=%d\n", res.Files, res.Excluded, res.Bytes, len(res.Findings), len(res.Errors))
	if len(res.Errors) > 0 {
		return fmt.Errorf("%d files failed to load or parse", len(res.Errors))
	}
	if len(res.Findings) > 0 {
		return ErrFindings
	}
	return nil
}

func selectRules(spec string) ([]port.SyntaxRule, error) {
	all := Rules()
	names := splitList(spec)
	if len(names) == 0 {
		return all, nil
	}
	var out []port.SyntaxRule
	for _, r := range all {
		if slices.Contains(names, r.Name()) {
			out = append(out, r)
		}
	}
	for _, n := range names {
		if !slices.ContainsFunc(all, func(r port.SyntaxRule) bool { return r.Name() == n }) {
			return nil, fmt.Errorf("unknown rule %q; known rules: %s", n, ruleNames(all))
		}
	}
	return out, nil
}

func ruleNames(rules []port.SyntaxRule) string {
	names := make([]string, len(rules))
	for i, r := range rules {
		names[i] = r.Name()
	}
	return strings.Join(names, ", ")
}

func splitList(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func dirArg(fs *flag.FlagSet) string {
	if fs.NArg() > 0 {
		return fs.Arg(0)
	}
	return "."
}
