package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/engine"

	"github.com/kisielk/errcheck/errcheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/versatile-sh/vxc/bench/probe"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/service"
)

func probeCmd(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(benchUsage)
	}
	fs := flag.NewFlagSet("vxbench probe", flag.ContinueOnError)
	pattern := fs.String("pattern", "./...", "package pattern for the typed probes")
	limit := fs.Int("limit", 200, "packages rechecked by the daemon probe")
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "workers for the schedule, typed and scan probes")
	test := fs.Bool("test", true, "include test variants in the typed probes")
	depBodies := fs.Bool("dep-bodies", false, "type-check dependency function bodies in the typed probes")
	loaderOnly := fs.Bool("loader-fields", false, "golist: ask go list for the loader fields only")
	depFacts := fs.Bool("dep-facts", true, "analyze: run fact analyzers on dependencies")
	which := fs.String("analyzers", "errcheck,printf", "analyzers of the analyze probe")
	gcPercent := fs.Int("gcpercent", 400, "GC target percent for the lint probe, the value vxlint sets")
	cacheDir := fs.String("cache", "", "load: directory of the kit/load cache of package directories; empty for none")
	tokenizer := fs.String("engine", string(probe.ScanCustom), "tokenizer for the scan probe: custom or std")
	parseEngine := fs.String("parser", string(probe.ParseVxc), "parser for the parser probe: vxc, vxc-all, vxc-goast, shallow, goparser or none")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	dir := dirArg(fs)
	typedOpts := probe.TypedOptions{Test: *test, DepBodies: *depBodies, Workers: *workers}
	switch args[0] {
	case "phases":
		for _, ph := range []probe.Phase{probe.List, probe.TypesRoots, probe.TypesAll} {
			l, err := probe.Load(time.Now, dir, *pattern, ph)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "%s roots=%d packages=%d elapsed=%v\n", l.Phase, l.Roots, l.Packages, l.Elapsed)
		}
	case "schedules":
		files, err := golang.Files(dir)
		if err != nil {
			return err
		}
		for _, name := range []string{"pool", "batch", "shards", "perfile"} {
			start := time.Now()
			res := service.Lint(files, service.Options{Rules: rules.Unconfigured(), Load: golang.Load, Workers: *workers, Schedule: engine.Schedules[name]})
			fmt.Fprintf(out, "%s files=%d findings=%d elapsed=%v\n", name, res.Files, len(res.Findings), time.Since(start))
		}
	case "parse", "lint":
		files, err := golang.Files(dir)
		if err != nil {
			return err
		}
		opts := service.Options{Load: golang.Load, Workers: *workers}
		label := "goparser"
		if args[0] == "lint" {
			label = "vxlint"
			mod, err := golang.ModulePath(dir)
			if err != nil {
				return err
			}
			debug.SetGCPercent(*gcPercent)
			opts.Rules, opts.Module = rules.Unconfigured(), golang.Module{Root: dir, Path: mod}
		}
		gcBefore := probe.ReadGC()
		start := time.Now()
		res := service.Lint(files, opts)
		elapsed := time.Since(start)
		gc := probe.ReadGC().Sub(gcBefore)
		fmt.Fprintf(out, "%s files=%d excluded=%d bytes=%d parse_errors=%d elapsed=%v workers=%d gc_cpu_s=%.4f busy_cpu_s=%.4f gc_share=%.4f alloc_bytes=%d gc_cycles=%d\n", label, res.Files, res.Excluded, res.Bytes, len(res.Errors), elapsed, *workers, gc.GCCPUSeconds, gc.BusyCPUSeconds, gc.Share(), gc.AllocBytes, gc.Cycles)
	case "scan":
		files, err := probe.GoFiles(dir)
		if err != nil {
			return err
		}
		r, err := probe.Scan(time.Now, files, probe.ScanEngine(*tokenizer), *workers)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "scan engine=%s files=%d bytes=%d tokens=%d elapsed=%v workers=%d mb_s=%.1f tokens_s=%.0f ns_token=%.2f mallocs=%d gc_cpu_s=%.4f busy_cpu_s=%.4f gc_share=%.4f alloc_bytes=%d gc_cycles=%d\n", r.Engine, r.Files, r.Bytes, r.Tokens, r.Elapsed, *workers, r.MBPerSec(), r.TokensPerSec(), r.NsPerToken(), r.Mallocs, r.GC.GCCPUSeconds, r.GC.BusyCPUSeconds, r.GC.Share(), r.GC.AllocBytes, r.GC.Cycles)
	case "parser":
		files, err := probe.GoFiles(dir)
		if err != nil {
			return err
		}
		srcs, _, err := probe.ReadSources(files)
		if err != nil {
			return err
		}
		r, err := probe.Parse(time.Now, srcs, probe.ParseEngine(*parseEngine), *workers)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "parser engine=%s files=%d bytes=%d failed=%d elapsed=%v workers=%d mb_s=%.1f mallocs=%d allocs_per_file=%.1f alloc_bytes=%d gc_cpu_s=%.4f busy_cpu_s=%.4f gc_share=%.4f gc_cycles=%d peak_rss_mib=%d\n", r.Engine, r.Files, r.Bytes, r.Errors, r.Elapsed, *workers, r.MBPerSec(), r.Mallocs, r.AllocsPerFile(), r.GC.AllocBytes, r.GC.GCCPUSeconds, r.GC.BusyCPUSeconds, r.GC.Share(), r.GC.Cycles, r.PeakRSSKiB/1024)
	case "daemon":
		r, err := probe.Daemon(time.Now, dir, *pattern, *limit)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "load=%v rechecked=%d p50=%v p90=%v max=%v unchecked_error_calls=%d\n", r.Load, r.Rechecked, r.P50, r.P90, r.Max, r.UncheckedFn)
	case "golist":
		l, err := probe.GoList(ctx, time.Now, dir, *pattern, probe.ListOptions{Test: *test, LoaderOnly: *loaderOnly})
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "golist packages=%d roots=%d bytes=%d elapsed=%v test=%v loader_fields=%v\n", len(l.Packages), l.Roots, l.Bytes, l.Elapsed, *test, *loaderOnly)
	case "load":
		l, err := probe.KitLoad(ctx, time.Now, dir, *pattern, probe.KitLoadOptions{Test: *test, Workers: *workers, CacheDir: *cacheDir})
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "load packages=%d roots=%d errors=%d env=%v elapsed=%v test=%v workers=%d cache=%v\n", l.Packages, l.Roots, l.Errors, l.Env, l.Elapsed, *test, *workers, *cacheDir != "")
	case "typed":
		t, err := probe.TypeCheck(ctx, time.Now, dir, *pattern, typedOpts)
		if err != nil {
			return err
		}
		printTyped(out, "typed", t, *depBodies)
	case "analyze":
		as, err := analyzersOf(*which)
		if err != nil {
			return err
		}
		a, err := probe.Analyze(ctx, time.Now, dir, *pattern, withSkip(typedOpts, !*depFacts), as)
		if err != nil {
			return err
		}
		for _, f := range a.Findings {
			fmt.Fprintf(out, "%s [%s]\n", f, f.Analyzer)
		}
		printTyped(out, "analyze", a.Typed, *depBodies)
		fmt.Fprintf(out, "analyze findings=%d skipped_pkgs=%d panics=%d facts=%d analyzers=%s\n", len(a.Findings), a.Skipped, a.Panics, a.Facts, *which)
		if a.Panics > 0 {
			fmt.Fprintf(out, "analyze first_panic=%s\n", a.Panic)
		}
	default:
		return fmt.Errorf("unknown probe %q", args[0])
	}
	return nil
}

func printTyped(out io.Writer, name string, t probe.Typed, depBodies bool) {
	fmt.Fprintf(out, "%s packages=%d roots=%d files=%d type_errors_root=%d type_errors_dep=%d list=%v check=%v total=%v parse_cpu=%v check_cpu=%v peak_rss_mib=%d dep_bodies=%v\n",
		name, t.Packages, t.Roots, t.Files, t.RootErrors, t.DepErrors, t.List, t.Check, t.List+t.Check, t.ParseCPU, t.CheckCPU, t.PeakRSSKiB/1024, depBodies)
	if t.SampleError != "" {
		fmt.Fprintf(out, "%s first_type_error=%s\n", name, t.SampleError)
	}
}

func analyzersOf(list string) ([]*analysis.Analyzer, error) {
	var out []*analysis.Analyzer
	for _, n := range strings.Split(list, ",") {
		switch n {
		case "errcheck":
			out = append(out, errcheck.Analyzer)
		case "printf":
			out = append(out, printf.Analyzer)
		default:
			return nil, fmt.Errorf("unknown analyzer %q", n)
		}
	}
	return out, nil
}

func withSkip(o probe.TypedOptions, skip bool) probe.TypedOptions {
	o.SkipDepFacts = skip
	return o
}

func dirArg(fs *flag.FlagSet) string {
	if fs.NArg() > 0 {
		return fs.Arg(0)
	}
	return "."
}
