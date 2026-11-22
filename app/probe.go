package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/versatile-sh/go-versatile/probe"
	"github.com/versatile-sh/go-versatile/service"
	"github.com/versatile-sh/go-versatile/source"
)

func probeCmd(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(benchUsage)
	}
	fs := flag.NewFlagSet("gvbench probe", flag.ContinueOnError)
	pattern := fs.String("pattern", "./...", "package pattern for the typed probes")
	limit := fs.Int("limit", 200, "packages rechecked by the daemon probe")
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "workers for the schedule and scan probes")
	gcPercent := fs.Int("gcpercent", 400, "GC target percent for the lint probe, the value gvlint sets")
	engine := fs.String("engine", string(probe.ScanCustom), "tokenizer for the scan probe: custom or std")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	dir := dirArg(fs)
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
		files, err := source.Files(dir)
		if err != nil {
			return err
		}
		for _, name := range []string{"pool", "batch", "shards", "perfile"} {
			start := time.Now()
			res := service.Lint(files, service.Options{Rules: Rules(), Load: source.Load, Workers: *workers, Schedule: schedules[name]})
			fmt.Fprintf(out, "%s files=%d findings=%d elapsed=%v\n", name, res.Files, len(res.Findings), time.Since(start))
		}
	case "parse", "lint":
		files, err := source.Files(dir)
		if err != nil {
			return err
		}
		opts := service.Options{Load: source.Load, Workers: *workers}
		label := "goparser"
		if args[0] == "lint" {
			label = "gvlint"
			mod, err := source.ModulePath(dir)
			if err != nil {
				return err
			}
			debug.SetGCPercent(*gcPercent)
			opts.Rules, opts.Module = Rules(), service.Module{Root: dir, Path: mod}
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
		r, err := probe.Scan(time.Now, files, probe.ScanEngine(*engine), *workers)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "scan engine=%s files=%d bytes=%d tokens=%d elapsed=%v workers=%d mb_s=%.1f tokens_s=%.0f ns_token=%.2f mallocs=%d gc_cpu_s=%.4f busy_cpu_s=%.4f gc_share=%.4f alloc_bytes=%d gc_cycles=%d\n", r.Engine, r.Files, r.Bytes, r.Tokens, r.Elapsed, *workers, r.MBPerSec(), r.TokensPerSec(), r.NsPerToken(), r.Mallocs, r.GC.GCCPUSeconds, r.GC.BusyCPUSeconds, r.GC.Share(), r.GC.AllocBytes, r.GC.Cycles)
	case "daemon":
		r, err := probe.Daemon(time.Now, dir, *pattern, *limit)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "load=%v rechecked=%d p50=%v p90=%v max=%v unchecked_error_calls=%d\n", r.Load, r.Rechecked, r.P50, r.P90, r.Max, r.UncheckedFn)
	default:
		return fmt.Errorf("unknown probe %q", args[0])
	}
	return nil
}
