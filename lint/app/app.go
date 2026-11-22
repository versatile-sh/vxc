// Package app wires the vxlint command line to the engine, the rules and the output formats.
package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/engine"
	"github.com/versatile-sh/vxc/kit/output"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/migrate"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/service"
)

// ErrFindings is returned when a lint run reports at least one error-severity finding, so main exits with status 1.
var ErrFindings = errors.New("findings reported")

// Lint runs vxlint, or vxlint migrate when the first argument says so, with the given arguments; out receives findings, errOut receives diagnostics.
func Lint(args []string, out, errOut io.Writer) error {
	if len(args) > 0 && args[0] == "migrate" {
		return migrate.Run(args[1:], out, errOut)
	}
	fs := flag.NewFlagSet("vxlint", flag.ContinueOnError)
	fs.SetOutput(errOut)
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "parallel workers")
	schedule := fs.String("schedule", "pool", "pool, batch, shards or perfile")
	count := fs.Bool("count", false, "print only the totals")
	tags := fs.String("tags", "", "comma-separated build tags; replaces the -tags of GOFLAGS")
	names := fs.String("rules", "", "comma-separated rule names to run; beats the config file (default: the enabled rules)")
	format := fs.String("format", "text", strings.Join(output.Formats, ", "))
	configPath := fs.String("config", "", "path of the "+rules.FileName+" to use (default: the nearest one up to the module root)")
	fullParse := fs.Bool("full-parse", false, "parse every file in full, so a syntax error inside a function body is reported")
	noConfig := fs.Bool("no-config", false, "ignore any "+rules.FileName)
	fs.Usage = func() {
		fmt.Fprintln(errOut, "usage: vxlint [flags] [dir]")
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
	sched, ok := engine.Schedules[*schedule]
	if !ok {
		return fmt.Errorf("unknown schedule %q", *schedule)
	}
	if !slices.Contains(output.Formats, *format) {
		return fmt.Errorf("unknown format %q; known formats: %s", *format, strings.Join(output.Formats, ", "))
	}
	root := dirArg(fs)
	if _, err := os.Stat(root); err != nil {
		return err
	}
	modRoot, mod, err := golang.Locate(root)
	if err != nil {
		return err
	}
	cfg, err := loadConfig(*configPath, *noConfig, root, modRoot, errOut)
	if err != nil {
		return err
	}
	chosen, cfg, err := selectRules(*names, cfg)
	if err != nil {
		return err
	}
	files, err := golang.Files(root)
	if err != nil {
		return err
	}
	files = dropExcluded(files, cfg)
	if len(files) == 0 {
		return fmt.Errorf("no Go files found under %s", root)
	}
	load := golang.NewBuild(splitList(*tags)).Load
	filter, filterBodies := newFilter(cfg, chosen)
	res := service.Lint(files, service.Options{Rules: chosen, Load: load, Workers: *workers, Schedule: sched, Module: golang.Module{Root: modRoot, Path: mod}, Filter: filter, FilterBodies: filterBodies, Shallow: !*fullParse && (cfg == nil || !cfg.FullParse)})
	for _, e := range res.Errors {
		fmt.Fprintln(errOut, e)
	}
	if !*count {
		if err := output.Write(out, *format, res.Findings); err != nil {
			return err
		}
	}
	if len(res.Errors) == 0 && res.Excluded == res.Files {
		return fmt.Errorf("no Go files to lint under %s: all %d are excluded by build constraints (see -tags)", root, res.Files)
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

func ruleNames(all []port.SyntaxRule) string {
	names := make([]string, len(all))
	for i, r := range all {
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
