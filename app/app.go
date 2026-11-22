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

	"github.com/versatile-sh/go-versatile/config"
	"github.com/versatile-sh/go-versatile/port"
	"github.com/versatile-sh/go-versatile/render"
	"github.com/versatile-sh/go-versatile/service"
	"github.com/versatile-sh/go-versatile/source"
)

// ErrFindings is returned when a lint run reports at least one error-severity finding, so main exits with status 1.
var ErrFindings = errors.New("findings reported")

var schedules = map[string]service.Schedule{
	"pool":    service.Pool,
	"batch":   service.PackageBatch,
	"shards":  service.StaticShards,
	"perfile": service.GoroutinePerFile,
}

// Rules returns every syntax rule gvlint runs with the default options, in a fixed order.
func Rules() []port.SyntaxRule {
	rules, _ := config.Build(config.Options{})
	return rules
}

// Lint runs gvlint with the given arguments; out receives findings, errOut receives diagnostics.
func Lint(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("gvlint", flag.ContinueOnError)
	fs.SetOutput(errOut)
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "parallel workers")
	schedule := fs.String("schedule", "pool", "pool, batch, shards or perfile")
	count := fs.Bool("count", false, "print only the totals")
	tags := fs.String("tags", "", "comma-separated build tags; replaces the -tags of GOFLAGS")
	names := fs.String("rules", "", "comma-separated rule names to run; beats the config file (default: the enabled rules)")
	format := fs.String("format", "text", strings.Join(render.Formats, ", "))
	configPath := fs.String("config", "", "path of the "+config.FileName+" to use (default: the nearest one up to the module root)")
	fullParse := fs.Bool("full-parse", false, "parse every file in full, so a syntax error inside a function body is reported")
	noConfig := fs.Bool("no-config", false, "ignore any "+config.FileName)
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
	if !slices.Contains(render.Formats, *format) {
		return fmt.Errorf("unknown format %q; known formats: %s", *format, strings.Join(render.Formats, ", "))
	}
	root := dirArg(fs)
	modRoot, mod, err := source.Locate(root)
	if err != nil {
		return err
	}
	cfg, err := loadConfig(*configPath, *noConfig, root, modRoot)
	if err != nil {
		return err
	}
	rules, cfg, err := selectRules(*names, cfg)
	if err != nil {
		return err
	}
	files, err := source.Files(root)
	if err != nil {
		return err
	}
	files = dropExcluded(files, cfg)
	if len(files) == 0 {
		return fmt.Errorf("no Go files found under %s", root)
	}
	load := source.NewBuild(splitList(*tags)).Load
	res := service.Lint(files, service.Options{Rules: rules, Load: load, Workers: *workers, Schedule: sched, Module: service.Module{Root: modRoot, Path: mod}, Filter: newFilter(cfg, rules), FilterBodies: mentionsNolint, Shallow: !*fullParse && (cfg == nil || !cfg.FullParse)})
	for _, e := range res.Errors {
		fmt.Fprintln(errOut, e)
	}
	if !*count {
		if err := render.Write(out, *format, res.Findings); err != nil {
			return err
		}
	}
	failing := countErrors(res.Findings)
	fmt.Fprintf(errOut, "files=%d excluded=%d bytes=%d findings=%d errors=%d warnings=%d\n", res.Files, res.Excluded, res.Bytes, len(res.Findings), len(res.Errors), len(res.Findings)-failing)
	if len(res.Errors) > 0 {
		return fmt.Errorf("%d files failed to load or parse", len(res.Errors))
	}
	if failing > 0 {
		return ErrFindings
	}
	return nil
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
