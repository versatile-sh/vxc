// Package app wires the command line to the engine, the probes and the benchmark runner.
package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"

	"github.com/versatile-sh/go-versatile-lint/core/doccomment"
	"github.com/versatile-sh/go-versatile-lint/port"
	"github.com/versatile-sh/go-versatile-lint/service"
	"github.com/versatile-sh/go-versatile-lint/source"
)

// ErrFindings is returned when a lint run reports at least one finding, so main exits with status 1.
var ErrFindings = errors.New("findings reported")

const usage = `usage:
  gvl lint [-workers n] [-schedule pool|batch|shards|perfile] [-count] [dir]
  gvl probe phases|schedules|parse|daemon [-pattern ./...] [-limit n] [dir]
  gvl bench [-out dir] suite.json`

// Run executes one gvl command; out receives results, errOut receives diagnostics.
func Run(args []string, out, errOut io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "lint":
		return lint(args[1:], out, errOut)
	case "probe":
		return probeCmd(args[1:], out)
	case "bench":
		return bench(args[1:], out, errOut)
	}
	return fmt.Errorf("unknown command %q\n%s", args[0], usage)
}

var schedules = map[string]service.Schedule{
	"pool":    service.Pool,
	"batch":   service.PackageBatch,
	"shards":  service.StaticShards,
	"perfile": service.GoroutinePerFile,
}

func rules() []port.SyntaxRule {
	return []port.SyntaxRule{doccomment.Rule{}}
}

func lint(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("lint", flag.ContinueOnError)
	fs.SetOutput(errOut)
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "parallel workers")
	schedule := fs.String("schedule", "pool", "pool, batch, shards or perfile")
	count := fs.Bool("count", false, "print only the totals")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sched, ok := schedules[*schedule]
	if !ok {
		return fmt.Errorf("unknown schedule %q", *schedule)
	}
	root := dirArg(fs)
	files, err := source.Files(root)
	if err != nil {
		return err
	}
	mod, err := source.ModulePath(root)
	if err != nil {
		return err
	}
	res := service.Lint(files, service.Options{Rules: rules(), Load: source.Load, Workers: *workers, Schedule: sched, Module: service.Module{Root: root, Path: mod}})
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

func dirArg(fs *flag.FlagSet) string {
	if fs.NArg() > 0 {
		return fs.Arg(0)
	}
	return "."
}
